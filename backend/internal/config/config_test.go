package config

import "testing"

func TestLoadDefaultsAndValidation(t *testing.T) {
	t.Setenv("APP_PORT", "8080")
	t.Setenv("CACHE_TTL_SECONDS", "300")
	t.Setenv("RATE_LIMIT_NEW_LOCATIONS_PER_HOUR", "5")
	t.Setenv("RATE_LIMIT_SEARCHES_PER_HOUR", "120")
	t.Setenv("LLM_PROVIDER", "omniroute")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1,10.0.0.0/8")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected config to load, got %v", err)
	}
	if cfg.OmniRouteBaseURL != "" {
		t.Errorf("expected empty default OmniRoute URL, got %q", cfg.OmniRouteBaseURL)
	}
	if cfg.TrustedProxies != "127.0.0.1,10.0.0.0/8" {
		t.Errorf("unexpected trusted proxies: %q", cfg.TrustedProxies)
	}
}

func TestLoadInvalidConfig(t *testing.T) {
	cases := map[string]func(t *testing.T){
		"invalid LLM provider": func(t *testing.T) { t.Setenv("LLM_PROVIDER", "bogus") },
		"invalid log level":    func(t *testing.T) { t.Setenv("LOG_LEVEL", "trace") },
		"invalid log format":   func(t *testing.T) { t.Setenv("LOG_FORMAT", "xml") },
		"invalid trusted proxy": func(t *testing.T) {
			t.Setenv("TRUSTED_PROXIES", "not-an-ip")
		},
		"empty CORS origins": func(t *testing.T) { t.Setenv("CORS_ALLOWED_ORIGINS", " , ") },
	}

	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("APP_PORT", "8080")
			t.Setenv("CACHE_TTL_SECONDS", "300")
			t.Setenv("RATE_LIMIT_NEW_LOCATIONS_PER_HOUR", "5")
			t.Setenv("RATE_LIMIT_SEARCHES_PER_HOUR", "120")
			t.Setenv("LLM_PROVIDER", "omniroute")
			t.Setenv("LOG_LEVEL", "info")
			t.Setenv("LOG_FORMAT", "json")
			t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
			t.Setenv("TRUSTED_PROXIES", "127.0.0.1")
			setup(t)
			if _, err := Load(); err == nil {
				t.Fatalf("expected validation error")
			}
		})
	}
}

func TestDefaultCORSAllowsBothLoopbackOrigins(t *testing.T) {
	t.Setenv("APP_PORT", "8080")
	t.Setenv("CACHE_TTL_SECONDS", "300")
	t.Setenv("RATE_LIMIT_NEW_LOCATIONS_PER_HOUR", "5")
	t.Setenv("RATE_LIMIT_SEARCHES_PER_HOUR", "120")
	t.Setenv("LLM_PROVIDER", "omniroute")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected config to load, got %v", err)
	}
	if cfg.CORSAllowedOrigins != "http://localhost:3000,http://127.0.0.1:3000" {
		t.Errorf("unexpected default CORS origins: %q", cfg.CORSAllowedOrigins)
	}
}
