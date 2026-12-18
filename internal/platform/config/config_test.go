package config

import (
	"strings"
	"testing"
)

func TestLoadDemoDataDefaultsToDevelopmentOnly(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentDevelopment)
	t.Setenv("DEMO_DATA_ENABLED", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.DemoDataEnabled {
		t.Fatal("demo data should be enabled by default in development")
	}

	t.Setenv("APP_ENV", EnvironmentTest)
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() outside development error = %v", err)
	}
	if cfg.DemoDataEnabled {
		t.Fatal("demo data should be disabled by default outside development")
	}
}

func TestLoadRejectsDemoDataOutsideDevelopment(t *testing.T) {
	cfg := Config{
		App:             AppConfig{Environment: EnvironmentTest},
		DemoDataEnabled: true,
	}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "DEMO_DATA_ENABLED is only allowed in development") {
		t.Fatalf("Validate() error = %v, want development-only validation error", err)
	}
}

func TestLoadRejectsInvalidDemoDataSetting(t *testing.T) {
	t.Setenv("APP_ENV", EnvironmentDevelopment)
	t.Setenv("DEMO_DATA_ENABLED", "sometimes")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DEMO_DATA_ENABLED must be a boolean") {
		t.Fatalf("Load() error = %v, want invalid boolean error", err)
	}
}
