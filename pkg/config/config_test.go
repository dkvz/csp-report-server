package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("LOG_FILE", "")
	t.Setenv("PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.LogFile != DefaultLogFile {
		t.Errorf("LogFile = %q, want %q", cfg.LogFile, DefaultLogFile)
	}
	if cfg.Port != DefaultPort {
		t.Errorf("Port = %q, want %q", cfg.Port, DefaultPort)
	}
	if got := cfg.Addr(); got != ":6000" {
		t.Errorf("Addr() = %q, want %q", got, ":6000")
	}
}

func TestLoadFromEnvironment(t *testing.T) {
	t.Setenv("LOG_FILE", "/tmp/reports.log")
	t.Setenv("PORT", "8080")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.LogFile != "/tmp/reports.log" {
		t.Errorf("LogFile = %q, want %q", cfg.LogFile, "/tmp/reports.log")
	}
	if got := cfg.Addr(); got != ":8080" {
		t.Errorf("Addr() = %q, want %q", got, ":8080")
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "65536", "-1"} {
		t.Run(port, func(t *testing.T) {
			t.Setenv("PORT", port)
			if _, err := Load(); err == nil {
				t.Errorf("Load() succeeded with PORT=%q", port)
			}
		})
	}
}
