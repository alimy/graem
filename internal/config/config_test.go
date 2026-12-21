package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeAndConfigured(t *testing.T) {
	cfg := Config{
		Theme: "sepia", Language: "xx", LogLevel: "LOUD", ProxyMode: "nope", APIID: 1, APIHash: " hash ",
		RecentSearches: []string{" one ", "Two", "one", "", "three"},
	}
	cfg.normalize()
	if cfg.Theme != "system" || cfg.Language != "" || cfg.LogLevel != "info" || cfg.ProxyMode != "system" {
		t.Fatalf("normalized = %+v", cfg)
	}
	if len(cfg.RecentSearches) != 3 || cfg.RecentSearches[0] != "one" || cfg.RecentSearches[1] != "Two" {
		t.Fatalf("recent searches = %v", cfg.RecentSearches)
	}
	if cfg.APIHash != "hash" || !cfg.Configured() {
		t.Fatalf("api = %d %q", cfg.APIID, cfg.APIHash)
	}
	cfg.APIID = 0
	if cfg.Configured() {
		t.Fatal("configured without api id")
	}
}

func TestSaveAndResolvePaths(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		ConfigDir:  dir,
		DataDir:    dir,
		CacheDir:   dir,
		ConfigFile: filepath.Join(dir, "config.json"),
		LogDir:     filepath.Join(dir, "logs"),
		MediaDir:   filepath.Join(dir, "media"),
	}
	cfg := Default()
	cfg.APIID = 42
	cfg.APIHash = "secret"
	if err := cfg.Save(paths); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
	data, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	var got Config
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.APIID != 42 || got.APIHash != "secret" {
		t.Fatalf("saved = %+v", got)
	}
}

func TestEnvOverride(t *testing.T) {
	t.Setenv("GRAEM_API_ID", "12345")
	t.Setenv("GRAEM_API_HASH", "hash")
	t.Setenv("GRAEM_LOG_LEVEL", "debug")
	cfg := Default()
	applyEnv(&cfg)
	if cfg.APIID != 12345 || cfg.APIHash != "hash" || cfg.LogLevel != "debug" {
		t.Fatalf("env = %+v", cfg)
	}
}

func TestEnvSecretsNotPersisted(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{ConfigDir: dir, DataDir: dir, CacheDir: dir, ConfigFile: filepath.Join(dir, "config.json")}
	old := Default()
	old.APIID = 7
	old.APIHash = "file-hash"
	if err := old.Save(paths); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GRAEM_API_ID", "99")
	t.Setenv("GRAEM_API_HASH", "env-hash")
	cfg := Default()
	data, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	applyEnv(&cfg)
	if err := cfg.Save(paths); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	var saved Config
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.APIID != 7 || saved.APIHash != "file-hash" {
		t.Fatalf("saved env secrets: %+v", saved)
	}
}

func TestManualProxyNormalize(t *testing.T) {
	cfg := Config{ProxyMode: "manual", ProxyScheme: "SOCKS", ProxyHost: " 127.0.0.1 ", ProxyPort: 0}
	cfg.normalize()
	if cfg.ProxyMode != "manual" || cfg.ProxyScheme != "socks5" || cfg.ProxyHost != "127.0.0.1" || cfg.ProxyPort != 1080 {
		t.Fatalf("socks = %+v", cfg)
	}
	cfg.ProxyScheme = "HTTP"
	cfg.ProxyPort = 0
	cfg.normalize()
	if cfg.ProxyScheme != "http" || cfg.ProxyPort != 80 {
		t.Fatalf("http = %+v", cfg)
	}
	cfg.ProxyHost = ""
	cfg.ProxyPort = 8080
	cfg.normalize()
	if cfg.ProxyPort != 0 {
		t.Fatalf("port without host = %+v", cfg)
	}
}

func TestPACProxyNormalize(t *testing.T) {
	cfg := Config{ProxyMode: "pac", ProxyPACURL: "  https://example.com/proxy.pac  "}
	cfg.normalize()
	if cfg.ProxyMode != "pac" || cfg.ProxyPACURL != "https://example.com/proxy.pac" {
		t.Fatalf("PAC config = %+v", cfg)
	}
}

func TestMTProxyNormalize(t *testing.T) {
	cfg := Config{
		ProxyMode: "mtproxy", ProxyMTProtoHost: "  proxy.example ",
		ProxyMTProtoPort: 443, ProxyMTProtoSecret: "  dd0123 ",
	}
	cfg.normalize()
	if cfg.ProxyMode != "mtproxy" || cfg.ProxyMTProtoHost != "proxy.example" || cfg.ProxyMTProtoPort != 443 || cfg.ProxyMTProtoSecret != "dd0123" {
		t.Fatalf("MTProxy config = %+v", cfg)
	}
}

func TestTranslateLanguageNormalize(t *testing.T) {
	cfg := Config{TranslateLanguage: " RU "}
	cfg.normalize()
	if cfg.TranslateLanguage != "ru" {
		t.Fatalf("translate language = %q", cfg.TranslateLanguage)
	}
	cfg.TranslateLanguage = "bad!"
	cfg.normalize()
	if cfg.TranslateLanguage != "" {
		t.Fatalf("invalid translate language = %q", cfg.TranslateLanguage)
	}
}
