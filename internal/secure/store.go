package secure

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/gotd/td/session"
	"golang.org/x/crypto/scrypt"
)

var (
	ErrLocked        = errors.New("session is locked")
	ErrWrongPasscode = errors.New("wrong passcode")
)

var magic = []byte("GRAEMS1\n")

const (
	saltLen         = 16
	nonceLen        = 12
	keyLen          = 32
	wrappedLen      = keyLen + 16
	stableHeaderLen = len("GRAEMS1\n") + saltLen + nonceLen + wrappedLen
	headerLen       = stableHeaderLen + nonceLen
)

type Store struct {
	path   string
	mu     sync.Mutex
	key    []byte
	header []byte
}

func New(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Path() string { return s.path }

func (s *Store) MasterKey() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.key) == 0 {
		return nil
	}
	return append([]byte(nil), s.key...)
}

func (s *Store) Encrypted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	return err == nil && bytes.HasPrefix(data, magic)
}

func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key = nil
	s.header = nil
	_ = os.Remove(s.path)
}

func (s *Store) Unlock(passcode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.key = nil
		return nil
	}
	if err != nil {
		return fmt.Errorf("read session: %w", err)
	}
	if !bytes.HasPrefix(data, magic) {
		s.key = nil
		s.header = nil
		return nil
	}
	key, err := masterKey(data, passcode)
	if err != nil {
		return err
	}
	s.key = key
	s.header = append([]byte(nil), data[:stableHeaderLen]...)
	return nil
}

func (s *Store) LoadSession(context.Context) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, session.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, magic) {
		return data, nil
	}
	if len(s.key) == 0 {
		return nil, ErrLocked
	}
	return decryptData(data, s.key)
}

func (s *Store) StoreSession(_ context.Context, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.key) == 0 {
		return s.write(data)
	}
	if len(s.header) < stableHeaderLen {
		return errors.New("encrypted session header is missing")
	}
	nonce := make([]byte, nonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	ciphertext, err := seal(s.key, nonce, data)
	if err != nil {
		return err
	}
	out := make([]byte, 0, stableHeaderLen+nonceLen+len(ciphertext))
	out = append(out, s.header...)
	out = append(out, nonce...)
	out = append(out, ciphertext...)
	return s.write(out)
}

func (s *Store) SetPasscode(current, next string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("no session to protect")
	}
	if err != nil {
		return fmt.Errorf("read session: %w", err)
	}
	plain := data
	if bytes.HasPrefix(data, magic) {
		key, keyErr := masterKey(data, current)
		if keyErr != nil {
			return keyErr
		}
		plain, err = decryptData(data, key)
		if err != nil {
			return ErrWrongPasscode
		}
	}
	if next == "" {
		s.key = nil
		s.header = nil
		return s.write(plain)
	}
	encrypted, key, err := newEncrypted(plain, next)
	if err != nil {
		return err
	}
	if err := s.write(encrypted); err != nil {
		return err
	}
	s.key = key
	s.header = append([]byte(nil), encrypted[:stableHeaderLen]...)
	return nil
}

func (s *Store) write(data []byte) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".session-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path)
}

func newEncrypted(data []byte, passcode string) ([]byte, []byte, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, err
	}
	key := make([]byte, keyLen)
	if _, err := rand.Read(key); err != nil {
		return nil, nil, err
	}
	kek, err := scrypt.Key([]byte(passcode), salt, 32768, 8, 1, keyLen)
	if err != nil {
		return nil, nil, err
	}
	wrappedNonce := make([]byte, nonceLen)
	if _, err := rand.Read(wrappedNonce); err != nil {
		return nil, nil, err
	}
	wrapped, err := seal(kek, wrappedNonce, key)
	if err != nil {
		return nil, nil, err
	}
	dataNonce := make([]byte, nonceLen)
	if _, err := rand.Read(dataNonce); err != nil {
		return nil, nil, err
	}
	ciphertext, err := seal(key, dataNonce, data)
	if err != nil {
		return nil, nil, err
	}
	out := make([]byte, 0, headerLen+len(ciphertext))
	out = append(out, magic...)
	out = append(out, salt...)
	out = append(out, wrappedNonce...)
	out = append(out, wrapped...)
	out = append(out, dataNonce...)
	out = append(out, ciphertext...)
	return out, key, nil
}

func masterKey(data []byte, passcode string) ([]byte, error) {
	if len(data) < headerLen {
		return nil, ErrWrongPasscode
	}
	offset := len(magic)
	salt := data[offset : offset+saltLen]
	offset += saltLen
	wrappedNonce := data[offset : offset+nonceLen]
	offset += nonceLen
	wrapped := data[offset : offset+wrappedLen]
	kek, err := scrypt.Key([]byte(passcode), salt, 32768, 8, 1, keyLen)
	if err != nil {
		return nil, err
	}
	key, err := open(kek, wrappedNonce, wrapped)
	if err != nil || len(key) != keyLen {
		return nil, ErrWrongPasscode
	}
	return key, nil
}

func decryptData(data, key []byte) ([]byte, error) {
	if len(data) < headerLen {
		return nil, ErrLocked
	}
	offset := len(magic) + saltLen + nonceLen + wrappedLen
	nonce := data[offset : offset+nonceLen]
	offset += nonceLen
	plain, err := open(key, nonce, data[offset:])
	if err != nil {
		return nil, ErrLocked
	}
	return plain, nil
}

func seal(key, nonce, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return aead.Seal(nil, nonce, plain, nil), nil
}

func open(key, nonce, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return aead.Open(nil, nonce, ciphertext, nil)
}
