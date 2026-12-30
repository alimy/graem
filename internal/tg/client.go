package tg

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/telegram/updates"
	updhook "github.com/gotd/td/telegram/updates/hook"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"go.uber.org/zap"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/logging"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/system"
)

type Client struct {
	cfg     *config.Config
	paths   config.Paths
	log     *logging.Logger
	handler Handler
	proxy   *system.Proxy
	mtproxy *MTProxy
	storage session.Storage

	telegram   *telegram.Client
	api        *tg.Client
	dispatcher *tg.UpdateDispatcher
	gaps       *updates.Manager
	calls      *callRuntime

	authCmds chan authCommand
	qrEvents chan qrEvent
	logoutCh chan struct{}

	qrMu     sync.Mutex
	qrCancel context.CancelFunc

	stateMu   sync.Mutex
	phone     string
	phoneHash string
	tos       tg.HelpTermsOfService
	selfUser  *tg.User

	searchMu     sync.Mutex
	globalSearch searchState
	chatSearch   searchState

	peerMu sync.RWMutex
	peers  map[model.PeerKey]*model.Peer
	self   *model.Peer

	ready      atomic.Bool
	lastTyping atomic.Int64
}

func New(cfg *config.Config, paths config.Paths, log *logging.Logger, handler Handler, proxy *system.Proxy, storage session.Storage, mtproxy *MTProxy) *Client {
	return &Client{
		cfg:      cfg,
		paths:    paths,
		log:      log,
		handler:  handler,
		proxy:    proxy,
		mtproxy:  mtproxy,
		storage:  storage,
		authCmds: make(chan authCommand, 8),
		qrEvents: make(chan qrEvent, 8),
		logoutCh: make(chan struct{}, 1),
		peers:    map[model.PeerKey]*model.Peer{},
	}
}

func (c *Client) sessionStorage() session.Storage {
	if c.storage != nil {
		return c.storage
	}
	return &session.FileStorage{Path: c.paths.SessionFile}
}

func (c *Client) Start(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(c.paths.SessionFile), 0o700); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(c.paths.UpdatesFile), 0o700); err != nil {
		return fmt.Errorf("create updates dir: %w", err)
	}

	dispatcher := tg.NewUpdateDispatcher()
	c.dispatcher = &dispatcher

	store := updates.NewFileStorage(c.paths.UpdatesFile)
	gaps := updates.New(updates.Config{
		Handler:          dispatcher,
		Storage:          store,
		AccessHasher:     store,
		UserAccessHasher: store,
		BeforeRun:        updates.BeforeRunPass,
		Logger:           c.log.Gotd("gotd.updates"),
	})
	c.gaps = gaps

	resolver := dcs.Plain(dcs.PlainOptions{Dial: c.proxy.DialContext})
	options := telegram.Options{
		Resolver:       resolver,
		SessionStorage: c.sessionStorage(),
		UpdateHandler:  gaps,
		Middlewares: []telegram.Middleware{
			updhook.UpdateHook(gaps.Handle),
			updhook.AffectedHook(gaps),
		},
		Device: telegram.DeviceConfig{
			DeviceModel:    "Graem",
			SystemVersion:  runtime.GOOS,
			AppVersion:     config.Version,
			SystemLangCode: "en",
			LangCode:       "en",
		},
		Logger: c.log.Gotd("gotd"),
	}
	if c.mtproxy != nil {
		resolver, err := dcs.MTProxy(c.mtproxy.Addr, c.mtproxy.Secret, dcs.MTProxyOptions{})
		if err != nil {
			return fmt.Errorf("create MTProto proxy resolver: %w", err)
		}
		options.Resolver = resolver
		options.DCList = dcs.Prod()
	}
	client := telegram.NewClient(c.cfg.APIID, c.cfg.APIHash, options)
	c.telegram = client
	c.api = client.API()
	c.registerUpdates(&dispatcher)
	c.setupCalls(&dispatcher)

	fields := []zap.Field{
		zapInt("api_id", c.cfg.APIID),
		zapString("session", c.paths.SessionFile),
	}
	if c.proxy != nil {
		fields = append(fields, zapString("proxy", c.proxy.Display()), zapString("proxy_source", c.proxy.Source))
	}
	if c.mtproxy != nil {
		fields = append(fields, zapString("mtproxy", c.mtproxy.Addr))
	}
	c.log.Zap.Info("starting Telegram client", fields...)
	return client.Run(ctx, c.run)
}

func (c *Client) run(ctx context.Context) error {
	for {
		status, err := c.telegram.Auth().Status(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			c.handler.OnError(err)
			return err
		}
		c.log.Zap.Debug("auth status", zapBool("authorized", status.Authorized))
		if status.Authorized {
			if err := c.session(ctx, status.User); err != nil {
				if errors.Is(err, errLoggedOut) {
					continue
				}
				return err
			}
			return nil
		}
		if user := c.authorizedUser(); user != nil {
			if err := c.session(ctx, user); err != nil {
				if errors.Is(err, errLoggedOut) {
					continue
				}
				return err
			}
			return nil
		}
		if err := c.authLoop(ctx); err != nil {
			if errors.Is(err, errLoggedOut) {
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
	}
}

func (c *Client) session(ctx context.Context, user *tg.User) error {
	sessionCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if user == nil {
		self, err := c.telegram.Self(ctx)
		if err != nil {
			return err
		}
		user = self
	}
	c.ready.Store(true)
	self := peerFromUser(user)
	if self != nil {
		c.peerMu.Lock()
		c.self = self
		c.peers[self.Key] = self
		c.peerMu.Unlock()
		c.handler.OnPeers([]*model.Peer{self})
		c.handler.OnReady(self)
	}

	go func() {
		if err := c.gaps.Run(sessionCtx, c.api, user.ID, updates.AuthOptions{}); err != nil && sessionCtx.Err() == nil {
			c.log.Zap.Warn("updates manager stopped", zapErr(err))
			c.handler.OnError(err)
		}
	}()
	go c.loadDialogs(sessionCtx)
	go c.loadContacts(sessionCtx)
	go c.loadFolders(sessionCtx)

	select {
	case <-ctx.Done():
		c.ready.Store(false)
		return ctx.Err()
	case <-c.logoutCh:
		c.ready.Store(false)
		cancel()
		c.gaps.Reset()
		c.telegram.LogOut(ctx)
		_ = os.Remove(c.paths.UpdatesFile)
		c.clearSession()
		c.handler.OnLoggedOut()
		return errLoggedOut
	}
}

func (c *Client) authorizedUser() *tg.User {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return c.selfUser
}

func (c *Client) clearSession() {
	c.peerMu.Lock()
	c.peers = map[model.PeerKey]*model.Peer{}
	c.self = nil
	c.peerMu.Unlock()
	c.stateMu.Lock()
	c.phone = ""
	c.phoneHash = ""
	c.selfUser = nil
	c.stateMu.Unlock()
}

func (c *Client) authLoop(ctx context.Context) error {
	c.log.Zap.Info("showing sign-in")
	c.setState(AuthState{Step: StepWelcome})
	for {
		select {
		case <-ctx.Done():
			c.cancelQR()
			return ctx.Err()
		case cmd := <-c.authCmds:
			c.log.Zap.Debug("auth command", zapString("kind", cmd.kind.String()))
			authorized, err := c.handleAuthCommand(ctx, cmd)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				c.log.Zap.Warn("auth command failed", zapString("kind", cmd.kind.String()), zapErr(err))
				continue
			}
			if authorized {
				return nil
			}
		case event := <-c.qrEvents:
			c.log.Zap.Debug("QR event", zapBool("result", event.kind == qrResultEvent))
			authorized, err := c.handleQREvent(ctx, event)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				c.log.Zap.Warn("QR login failed", zapErr(err))
				continue
			}
			if authorized {
				return nil
			}
		}
	}
}

func (c *Client) handleAuthCommand(ctx context.Context, cmd authCommand) (bool, error) {
	switch cmd.kind {
	case cmdStartQR:
		c.startQR(ctx)
		return false, nil
	case cmdUsePhone:
		c.cancelQR()
		c.setState(AuthState{Step: StepPhone, Phone: c.currentPhone()})
		return false, nil
	case cmdSendCode:
		phone := strings.TrimSpace(cmd.phone)
		sent, err := c.telegram.Auth().SendCode(ctx, phone, auth.SendCodeOptions{})
		if err != nil {
			c.setState(AuthState{Step: StepPhone, Error: friendlyError(err)})
			return false, err
		}
		state := AuthState{Step: StepCode, Phone: phone}
		if code, ok := sent.(*tg.AuthSentCode); ok {
			state.CodeType, state.CodeLength, state.EmailPattern = sentCodeInfo(code.Type)
			if timeout, ok := code.GetTimeout(); ok {
				state.ResendIn = timeout
			}
			c.stateMu.Lock()
			c.phone = phone
			c.phoneHash = code.PhoneCodeHash
			c.stateMu.Unlock()
		}
		c.cancelQR()
		c.setState(state)
		return false, nil
	case cmdSubmitCode:
		phone, hash := c.phoneAndHash()
		authorization, err := c.telegram.Auth().SignIn(ctx, phone, strings.TrimSpace(cmd.code), hash)
		if err != nil {
			if errors.Is(err, auth.ErrPasswordAuthNeeded) {
				c.setState(AuthState{Step: StepPassword, Phone: phone})
				return false, nil
			}
			var signup *auth.SignUpRequired
			if errors.As(err, &signup) {
				c.stateMu.Lock()
				c.tos = signup.TermsOfService
				c.stateMu.Unlock()
				c.setState(AuthState{Step: StepSignUp, Phone: phone})
				return false, nil
			}
			c.setState(AuthState{Step: StepCode, Phone: phone, Error: friendlyError(err)})
			return false, err
		}
		c.rememberAuthorization(authorization)
		return true, nil
	case cmdResendCode:
		phone, hash := c.phoneAndHash()
		if phone == "" || hash == "" {
			c.setState(AuthState{Step: StepCode, Phone: phone, Error: friendlyError(errString("no code to resend"))})
			return false, nil
		}
		sent, err := c.telegram.Auth().ResendCode(ctx, phone, hash)
		if err != nil {
			c.setState(AuthState{Step: StepCode, Phone: phone, Error: friendlyError(err)})
			return false, err
		}
		state := AuthState{Step: StepCode, Phone: phone}
		if code, ok := sent.(*tg.AuthSentCode); ok {
			state.CodeType, state.CodeLength, state.EmailPattern = sentCodeInfo(code.Type)
			if timeout, ok := code.GetTimeout(); ok {
				state.ResendIn = timeout
			}
			c.stateMu.Lock()
			c.phoneHash = code.PhoneCodeHash
			c.stateMu.Unlock()
		}
		c.setState(state)
		return false, nil
	case cmdSubmitPassword:
		authorization, err := c.telegram.Auth().Password(ctx, cmd.password)
		if err != nil {
			phone := c.currentPhone()
			c.setState(AuthState{Step: StepPassword, Phone: phone, Error: friendlyError(err)})
			return false, err
		}
		c.rememberAuthorization(authorization)
		return true, nil
	case cmdSignUp:
		first := strings.TrimSpace(cmd.first)
		last := strings.TrimSpace(cmd.last)
		if first == "" {
			c.setState(AuthState{Step: StepSignUp, Phone: c.currentPhone(), Error: "First name is required"})
			return false, errors.New("first name is required")
		}
		phone, hash := c.phoneAndHash()
		c.stateMu.Lock()
		tos := c.tos
		c.stateMu.Unlock()
		if err := c.telegram.Auth().AcceptTOS(ctx, tos.ID); err != nil {
			c.setState(AuthState{Step: StepSignUp, Phone: phone, Error: friendlyError(err)})
			return false, err
		}
		authorization, err := c.telegram.Auth().SignUp(ctx, auth.SignUp{
			PhoneNumber:   phone,
			PhoneCodeHash: hash,
			FirstName:     first,
			LastName:      last,
		})
		if err != nil {
			c.setState(AuthState{Step: StepSignUp, Phone: phone, Error: friendlyError(err)})
			return false, err
		}
		c.rememberAuthorization(authorization)
		return true, nil
	default:
		return false, nil
	}
}

func (c *Client) rememberAuthorization(auth *tg.AuthAuthorization) {
	if auth == nil {
		return
	}
	if user, ok := auth.User.AsNotEmpty(); ok {
		c.stateMu.Lock()
		c.selfUser = user
		c.stateMu.Unlock()
	}
}

func (c *Client) handleQREvent(ctx context.Context, event qrEvent) (bool, error) {
	switch event.kind {
	case qrTokenEvent:
		c.handler.OnQRToken(event.token)
		return false, event.err
	case qrResultEvent:
		if event.err == nil && event.auth != nil {
			c.rememberAuthorization(event.auth)
			return true, nil
		}
		if tgerr.Is(event.err, "SESSION_PASSWORD_NEEDED") {
			c.stateMu.Lock()
			c.stateMu.Unlock()
			c.setState(AuthState{Step: StepPassword, Phone: c.currentPhone(), PasswordAfterQR: true})
			return false, nil
		}
		step := StepQR
		if c.currentPhone() != "" {
			step = StepPhone
		}
		c.setState(AuthState{Step: step, Phone: c.currentPhone(), Error: friendlyError(event.err)})
		return false, event.err
	default:
		return false, nil
	}
}

func (c *Client) startQR(ctx context.Context) {
	c.cancelQR()
	qrCtx, cancel := context.WithCancel(ctx)
	c.qrMu.Lock()
	c.qrCancel = cancel
	c.qrMu.Unlock()

	c.log.Zap.Info("starting QR login")
	c.setState(AuthState{Step: StepQR})
	loggedIn := qrlogin.OnLoginToken(c.dispatcher)
	go func() {
		authorization, err := c.telegram.QR().Auth(qrCtx, loggedIn, func(_ context.Context, token qrlogin.Token) error {
			img, imgErr := QRImage(token)
			select {
			case c.qrEvents <- qrEvent{
				kind: qrTokenEvent,
				token: QRToken{
					Image:   img,
					Expires: token.Expires(),
					URL:     token.URL(),
				},
				err: imgErr,
			}:
			case <-qrCtx.Done():
				return qrCtx.Err()
			}
			return nil
		})
		c.qrMu.Lock()
		c.qrMu.Unlock()
		select {
		case c.qrEvents <- qrEvent{kind: qrResultEvent, auth: authorization, err: err}:
		case <-qrCtx.Done():
		}
	}()
}

func (c *Client) cancelQR() {
	c.qrMu.Lock()
	defer c.qrMu.Unlock()
	if c.qrCancel != nil {
		c.qrCancel()
		c.qrCancel = nil
	}
}

func (c *Client) setState(state AuthState) {
	c.handler.OnAuth(state)
}

func (c *Client) currentPhone() string {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return c.phone
}

func (c *Client) phoneAndHash() (string, string) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return c.phone, c.phoneHash
}

func (c *Client) enqueueAuth(cmd authCommand) error {
	select {
	case c.authCmds <- cmd:
		return nil
	default:
		return errors.New("auth is busy")
	}
}

func (c *Client) StartQR() {
	_ = c.enqueueAuth(authCommand{kind: cmdStartQR})
}

func (c *Client) UsePhone() {
	_ = c.enqueueAuth(authCommand{kind: cmdUsePhone})
}

func (c *Client) SendCode(phone string) {
	if err := c.enqueueAuth(authCommand{kind: cmdSendCode, phone: phone}); err != nil {
		c.handler.OnError(err)
	}
}

func (c *Client) SubmitCode(code string) {
	if err := c.enqueueAuth(authCommand{kind: cmdSubmitCode, code: code}); err != nil {
		c.handler.OnError(err)
	}
}

func (c *Client) SubmitPassword(password string) {
	if err := c.enqueueAuth(authCommand{kind: cmdSubmitPassword, password: password}); err != nil {
		c.handler.OnError(err)
	}
}

func (c *Client) ResendCode() {
	if err := c.enqueueAuth(authCommand{kind: cmdResendCode}); err != nil {
		c.handler.OnError(err)
	}
}

func (c *Client) SubmitSignUp(first, last string) {
	if err := c.enqueueAuth(authCommand{kind: cmdSignUp, first: first, last: last}); err != nil {
		c.handler.OnError(err)
	}
}

func (c *Client) Logout() {
	select {
	case c.logoutCh <- struct{}{}:
	default:
	}
}

func (c *Client) IsReady() bool { return c.ready.Load() }

func (c *Client) Self() *model.Peer {
	c.peerMu.RLock()
	defer c.peerMu.RUnlock()
	return c.self
}

func (c *Client) Peer(key model.PeerKey) *model.Peer {
	return c.cachedPeer(key)
}

func (c *Client) rememberPeers(peers []*model.Peer) {
	for _, p := range peers {
		c.rememberPeer(p)
	}
}

func (c *Client) setTypingSent() {
	c.lastTyping.Store(time.Now().UnixNano())
}

func (c *Client) typingDue() bool {
	last := time.Unix(0, c.lastTyping.Load())
	return time.Since(last) > 4*time.Second
}

func randomID() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UnixNano()
	}
	id := int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	if id == 0 {
		id = time.Now().UnixNano()
	}
	return id
}

func FriendlyError(err error) string {
	return friendlyError(err)
}

func friendlyError(err error) string {
	if err == nil {
		return ""
	}
	if wait, ok := tgerr.AsFloodWait(err); ok {
		return fmt.Sprintf("Too many attempts. Try again in %d seconds.", int(wait.Seconds())+1)
	}
	if e, ok := tgerr.As(err); ok {
		switch {
		case strings.Contains(e.Type, "PHONE_CODE_INVALID"):
			return "The code is invalid."
		case strings.Contains(e.Type, "PHONE_CODE_EXPIRED"):
			return "The code has expired."
		case strings.Contains(e.Type, "PHONE_NUMBER_INVALID"):
			return "The phone number is invalid."
		case strings.Contains(e.Type, "PHONE_NUMBER_BANNED"):
			return "This phone number is banned."
		case strings.Contains(e.Type, "USERNAME_OCCUPIED"):
			return "That username is already taken."
		case strings.Contains(e.Type, "USERNAME_INVALID"):
			return "That username is invalid."
		case strings.Contains(e.Type, "PASSWORD_HASH_INVALID"):
			return "The password is invalid."
		case strings.Contains(e.Type, "SLOWMODE_WAIT"):
			return "Slow mode is enabled: please wait before sending another message."
		case strings.Contains(e.Type, "SESSION_PASSWORD_NEEDED"):
			return "Two-step verification is required."
		case strings.Contains(e.Type, "API_ID_INVALID"), strings.Contains(e.Type, "API_ID_PUBLISHED_FLOOD"):
			return "The API credentials are invalid."
		case strings.Contains(e.Type, "AUTH_KEY_UNREGISTERED"):
			return "The session is no longer valid."
		default:
			return e.Type
		}
	}
	return err.Error()
}

func sentCodeInfo(code tg.AuthSentCodeTypeClass) (kind string, length int, email string) {
	switch value := code.(type) {
	case *tg.AuthSentCodeTypeApp:
		return "app", value.Length, ""
	case *tg.AuthSentCodeTypeSMS:
		return "sms", value.Length, ""
	case *tg.AuthSentCodeTypeCall:
		return "call", value.Length, ""
	case *tg.AuthSentCodeTypeFlashCall:
		return "flashcall", 0, ""
	case *tg.AuthSentCodeTypeEmailCode:
		return "email", value.Length, value.EmailPattern
	case *tg.AuthSentCodeTypeFragmentSMS:
		return "fragment", value.Length, ""
	case *tg.AuthSentCodeTypeSetUpEmailRequired:
		return "emailrequired", 0, ""
	default:
		return "other", 0, ""
	}
}
