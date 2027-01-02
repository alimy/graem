package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	AppName    = "Graem"
	AppDisplay = "Græm"
	Version    = "0.1.0"
)

type Config struct {
	APIID                 int            `json:"api_id"`
	APIHash               string         `json:"api_hash"`
	Theme                 string         `json:"theme"`
	ChatBackground        string         `json:"chat_background"`
	UIScale               float64        `json:"ui_scale"`
	MessageFontScale      float64        `json:"message_font_scale"`
	MessageDensity        string         `json:"message_density"`
	AudioSpeed            float64        `json:"audio_speed"`
	VideoSpeed            float64        `json:"video_speed"`
	Volume                float64        `json:"volume"`
	CallVolume            float64        `json:"call_volume"`
	CallRingtone          bool           `json:"call_ringtone"`
	CallRingtoneFile      string         `json:"call_ringtone_file,omitempty"`
	CallNoiseSuppression  bool           `json:"call_noise_suppression"`
	RecentEmojis          []string       `json:"recent_emojis,omitempty"`
	RecentReactions       []string       `json:"recent_reactions,omitempty"`
	CloudThemeID          int64          `json:"cloud_theme_id"`
	CloudThemeTitle       string         `json:"cloud_theme_title"`
	CloudThemeMode        string         `json:"cloud_theme_mode"`
	CloudAccent           int            `json:"cloud_accent"`
	Accent                string         `json:"accent"`
	CloudMessageColors    []int          `json:"cloud_message_colors"`
	CloudVariants         []CloudVariant `json:"cloud_variants"`
	CloudWallpaperFile    string         `json:"cloud_wallpaper_file"`
	LocalWallpaperFile    string         `json:"local_wallpaper_file"`
	Language              string         `json:"language"`
	TranslateLanguage     string         `json:"translate_language"`
	Notifications         bool           `json:"notifications"`
	NotificationSound     bool           `json:"notification_sound"`
	NotificationPreviews  bool           `json:"notification_previews"`
	NotificationSoundFile string         `json:"notification_sound_file,omitempty"`
	SendOnEnter           bool           `json:"send_on_enter"`
	AutoLockSeconds       int            `json:"auto_lock_seconds"`
	StoryDraftPath        string         `json:"story_draft_path"`
	StoryDraftCaption     string         `json:"story_draft_caption"`
	ReduceAnimations      bool           `json:"reduce_animations"`
	HighContrast          bool           `json:"high_contrast"`
	PowerSaving           bool           `json:"power_saving"`
	AutoDownloadPrivate   bool           `json:"auto_download_private"`
	AutoDownloadGroups    bool           `json:"auto_download_groups"`
	AutoDownloadChannels  bool           `json:"auto_download_channels"`
	AutoDownloadPhotos    bool           `json:"auto_download_photos"`
	AutoDownloadVideos    bool           `json:"auto_download_videos"`
	AutoDownloadFiles     bool           `json:"auto_download_files"`
	AutoDownloadAudio     bool           `json:"auto_download_audio"`
	AutoDownloadMaxMB     int            `json:"auto_download_max_mb"`
	AutoDownloadMetered   bool           `json:"auto_download_metered"`
	RecentSearches        []string       `json:"recent_searches"`
	ProxyMode             string         `json:"proxy_mode"`
	ProxyPACURL           string         `json:"proxy_pac_url"`
	ProxyMTProtoHost      string         `json:"proxy_mtproto_host"`
	ProxyMTProtoPort      int            `json:"proxy_mtproto_port"`
	ProxyMTProtoSecret    string         `json:"proxy_mtproto_secret"`
	ProxyScheme           string         `json:"proxy_scheme"`
	ProxyHost             string         `json:"proxy_host"`
	ProxyPort             int            `json:"proxy_port"`
	ProxyUsername         string         `json:"proxy_username"`
	ProxyPassword         string         `json:"proxy_password"`
	LogLevel              string         `json:"log_level"`

	apiIDFromEnv   bool
	apiHashFromEnv bool
}

type CloudVariant struct {
	Base          string `json:"base"`
	Mode          string `json:"mode"`
	Accent        int    `json:"accent"`
	MessageColors []int  `json:"message_colors"`
}

type Paths struct {
	ConfigDir    string
	DataDir      string
	CacheDir     string
	ConfigFile   string
	SessionFile  string
	UpdatesFile  string
	AccountFile  string
	AccountsFile string
	LogDir       string
	LogFile      string
	MediaDir     string
}

func Default() Config {
	return Config{
		Theme:                "system",
		ChatBackground:       "default",
		UIScale:              1,
		MessageFontScale:     1,
		MessageDensity:       "normal",
		AudioSpeed:           1,
		VideoSpeed:           1,
		Volume:               1,
		CallVolume:           1,
		CallRingtone:         true,
		CallNoiseSuppression: true,
		Language:             "",
		Notifications:        true,
		NotificationSound:    true,
		NotificationPreviews: true,
		SendOnEnter:          true,
		AutoDownloadPrivate:  true,
		AutoDownloadGroups:   true,
		AutoDownloadChannels: true,
		AutoDownloadPhotos:   true,
		AutoDownloadMaxMB:    10,
		ProxyMode:            "system",
		ProxyScheme:          "socks5",
		LogLevel:             "info",
	}
}

func Load() (*Config, Paths, error) {
	paths, err := ResolvePaths()
	if err != nil {
		return nil, paths, err
	}
	if err := os.MkdirAll(paths.ConfigDir, 0o700); err != nil {
		return nil, paths, fmt.Errorf("create config dir: %w", err)
	}
	if err := os.MkdirAll(paths.DataDir, 0o700); err != nil {
		return nil, paths, fmt.Errorf("create data dir: %w", err)
	}
	if err := os.MkdirAll(paths.LogDir, 0o700); err != nil {
		return nil, paths, fmt.Errorf("create log dir: %w", err)
	}
	if err := os.MkdirAll(paths.MediaDir, 0o700); err != nil {
		return nil, paths, fmt.Errorf("create media dir: %w", err)
	}

	cfg := Default()
	data, err := os.ReadFile(paths.ConfigFile)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, paths, fmt.Errorf("parse %s: %w", paths.ConfigFile, err)
		}
	case errors.Is(err, os.ErrNotExist):
	default:
		return nil, paths, fmt.Errorf("read %s: %w", paths.ConfigFile, err)
	}
	applyEnv(&cfg)
	cfg.normalize()
	return &cfg, paths, nil
}

func ResolvePaths() (Paths, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve config dir: %w", err)
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve cache dir: %w", err)
	}

	base := filepath.Join(configDir, "graem")
	dataDir := envOr("GRAEM_DATA_DIR", base)
	cache := envOr("GRAEM_CACHE_DIR", filepath.Join(cacheDir, "graem"))

	paths := Paths{
		ConfigDir:    base,
		DataDir:      dataDir,
		CacheDir:     cache,
		ConfigFile:   filepath.Join(base, "config.json"),
		SessionFile:  envOr("GRAEM_SESSION", filepath.Join(dataDir, "session.json")),
		UpdatesFile:  filepath.Join(dataDir, "updates.json"),
		AccountFile:  filepath.Join(dataDir, "account.json"),
		AccountsFile: filepath.Join(dataDir, "accounts.json"),
		LogDir:       filepath.Join(dataDir, "logs"),
		MediaDir:     filepath.Join(cache, "media"),
	}
	paths.LogFile = filepath.Join(paths.LogDir, "graem.log")
	return paths, nil
}

func (c *Config) normalize() {
	switch c.AutoLockSeconds {
	case 0, 60, 300, 900, 3600:
	default:
		c.AutoLockSeconds = 0
	}
	switch c.Theme {
	case "light", "dark", "system":
	default:
		c.Theme = "system"
	}
	switch c.ChatBackground {
	case "default", "blue", "warm", "gray":
	default:
		c.ChatBackground = "default"
	}
	if c.UIScale < 0.8 || c.UIScale > 1.5 {
		c.UIScale = 1
	}
	switch c.MessageFontScale {
	case 0.85, 1, 1.15, 1.3:
	default:
		c.MessageFontScale = 1
	}
	switch c.CloudThemeMode {
	case "light", "dark", "":
	default:
		c.CloudThemeMode = ""
	}
	switch c.MessageDensity {
	case "compact", "normal", "relaxed":
	default:
		c.MessageDensity = "normal"
	}
	if c.Volume < 0 || c.Volume > 1 {
		c.Volume = 1
	}
	if c.CallVolume < 0 || c.CallVolume > 1 {
		c.CallVolume = 1
	}
	switch c.AudioSpeed {
	case 0.5, 1, 1.5, 2:
	default:
		c.AudioSpeed = 1
	}
	switch c.VideoSpeed {
	case 0.5, 1, 1.5, 2:
	default:
		c.VideoSpeed = 1
	}
	switch c.Language {
	case "en", "zh", "":
	default:
		c.Language = ""
	}
	c.TranslateLanguage = strings.ToLower(strings.TrimSpace(c.TranslateLanguage))
	if c.TranslateLanguage != "" {
		valid := true
		for _, r := range c.TranslateLanguage {
			if (r < 'a' || r > 'z') && r != '-' {
				valid = false
				break
			}
		}
		if !valid || len(c.TranslateLanguage) > 8 {
			c.TranslateLanguage = ""
		}
	}
	if c.AutoDownloadMaxMB < 0 {
		c.AutoDownloadMaxMB = 10
	}
	seenSearches := make(map[string]bool, len(c.RecentSearches))
	searches := make([]string, 0, min(len(c.RecentSearches), 10))
	for _, query := range c.RecentSearches {
		query = strings.TrimSpace(query)
		key := strings.ToLower(query)
		if query == "" || seenSearches[key] {
			continue
		}
		seenSearches[key] = true
		searches = append(searches, query)
		if len(searches) >= 10 {
			break
		}
	}
	c.RecentSearches = searches
	switch c.ProxyMode {
	case "system", "disabled", "manual", "pac", "mtproxy":
	default:
		c.ProxyMode = "system"
	}
	c.ProxyPACURL = strings.TrimSpace(c.ProxyPACURL)
	c.ProxyMTProtoHost = strings.TrimSpace(c.ProxyMTProtoHost)
	c.ProxyMTProtoSecret = strings.TrimSpace(c.ProxyMTProtoSecret)
	if c.ProxyMTProtoPort < 0 || c.ProxyMTProtoPort > 65535 {
		c.ProxyMTProtoPort = 0
	}
	switch strings.ToLower(strings.TrimSpace(c.ProxyScheme)) {
	case "socks", "socks5", "socks5h":
		c.ProxyScheme = "socks5"
	case "http", "https":
		c.ProxyScheme = strings.ToLower(strings.TrimSpace(c.ProxyScheme))
	default:
		c.ProxyScheme = "socks5"
	}
	c.ProxyHost = strings.TrimSpace(c.ProxyHost)
	if c.ProxyHost == "" {
		c.ProxyPort = 0
	} else if c.ProxyPort <= 0 || c.ProxyPort > 65535 {
		switch c.ProxyScheme {
		case "socks5":
			c.ProxyPort = 1080
		default:
			c.ProxyPort = 80
		}
	}
	switch strings.ToLower(c.LogLevel) {
	case "debug", "info", "warn", "error":
		c.LogLevel = strings.ToLower(c.LogLevel)
	default:
		c.LogLevel = "info"
	}
	c.APIHash = strings.TrimSpace(c.APIHash)
	if c.APIID < 0 {
		c.APIID = 0
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
}

func (c Config) Configured() bool {
	return c.APIID > 0 && c.APIHash != ""
}

func (c *Config) Save(paths Paths) error {
	c.normalize()
	out := *c
	if c.apiIDFromEnv || c.apiHashFromEnv {
		var old Config
		if data, err := os.ReadFile(paths.ConfigFile); err == nil {
			_ = json.Unmarshal(data, &old)
		}
		if c.apiIDFromEnv {
			out.APIID = old.APIID
		}
		if c.apiHashFromEnv {
			out.APIHash = old.APIHash
		}
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(paths.ConfigFile), 0o700); err != nil {
		return err
	}
	tmp := paths.ConfigFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmp, paths.ConfigFile); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}

func applyEnv(c *Config) {
	if v := strings.TrimSpace(os.Getenv("GRAEM_API_ID")); v != "" {
		if id, err := strconv.Atoi(v); err == nil && id > 0 {
			c.APIID = id
			c.apiIDFromEnv = true
		}
	}
	if v := strings.TrimSpace(os.Getenv("GRAEM_API_HASH")); v != "" {
		c.APIHash = v
		c.apiHashFromEnv = true
	}
	if v := strings.TrimSpace(os.Getenv("GRAEM_LOG_LEVEL")); v != "" {
		c.LogLevel = v
	}
	if v := strings.TrimSpace(os.Getenv("GRAEM_PROXY_MODE")); v != "" {
		c.ProxyMode = v
	}
	if v := strings.TrimSpace(os.Getenv("GRAEM_PROXY_PAC_URL")); v != "" {
		c.ProxyPACURL = v
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
