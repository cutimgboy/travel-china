package bootstrap

import (
	"strings"
	"testing"
	"time"
)

func TestLoadConfigRejectsMissingDatabaseURL(t *testing.T) {
	t.Parallel()

	_, err := LoadConfig(lookupFrom(map[string]string{}))
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("LoadConfig() error = %v, want DATABASE_URL error", err)
	}
}

func TestConfigValidateRequiresExplicitS3Settings(t *testing.T) {
	t.Parallel()

	for _, field := range []string{"S3_ENDPOINT", "S3_REGION", "S3_BUCKET"} {
		cfg := completeConfig()
		switch field {
		case "S3_ENDPOINT":
			cfg.S3Endpoint = ""
		case "S3_REGION":
			cfg.S3Region = ""
		case "S3_BUCKET":
			cfg.S3Bucket = ""
		}
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), field) {
			t.Fatalf("Validate() error = %v, want %s error", err, field)
		}
	}
}

func TestConfigValidateRejectsInvalidS3Endpoint(t *testing.T) {
	t.Parallel()
	cfg := completeConfig()
	cfg.S3Endpoint = "object-store-without-scheme"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "S3_ENDPOINT") {
		t.Fatalf("Validate() error = %v, want S3_ENDPOINT URL error", err)
	}
}

func TestConfigValidateRequiresSafePublicMediaBaseURL(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"", "ftp://cdn.example.test/media/", "https://user:pass@cdn.example.test/media/", "https://cdn.example.test/media/?token=secret", "https://cdn.example.test/media/#fragment", "https://cdn.example.test/media/?"} {
		cfg := completeConfig()
		cfg.PublicMediaBaseURL = raw
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "PUBLIC_MEDIA_BASE_URL") {
			t.Fatalf("Validate(%q) error = %v, want PUBLIC_MEDIA_BASE_URL error", raw, err)
		}
	}
}

func TestConfigValidateRejectsIdenticalAddresses(t *testing.T) {
	t.Parallel()

	for _, mutate := range []func(*Config){
		func(cfg *Config) { cfg.InternalAddr = cfg.APIAddr },
		func(cfg *Config) { cfg.WorkerInternalAddr = cfg.APIAddr },
		func(cfg *Config) { cfg.WorkerInternalAddr = cfg.InternalAddr },
	} {
		cfg := completeConfig()
		mutate(&cfg)
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "must differ") {
			t.Fatalf("Validate() error = %v, want distinct-address error", err)
		}
	}
}

func TestLoadConfigRejectsInvalidTrustedProxyCIDR(t *testing.T) {
	t.Parallel()

	env := completeEnvironment()
	env["TRUSTED_PROXY_CIDRS"] = "not-a-cidr"
	_, err := LoadConfig(lookupFrom(env))
	if err == nil || !strings.Contains(err.Error(), "TRUSTED_PROXY_CIDRS") {
		t.Fatalf("LoadConfig() error = %v, want trusted proxy CIDR error", err)
	}
}

func TestConfigValidateRejectsNonPositiveTimeouts(t *testing.T) {
	t.Parallel()

	cfg := completeConfig()
	cfg.RequestTimeout = 0
	cfg.JobTimeout = -time.Second
	cfg.ShutdownTimeout = 0
	err := cfg.Validate()
	for _, field := range []string{"REQUEST_TIMEOUT", "JOB_TIMEOUT", "SHUTDOWN_TIMEOUT"} {
		if !strings.Contains(err.Error(), field) {
			t.Fatalf("Validate() error = %v, want %s error", err, field)
		}
	}
}

func TestLoadConfigRejectsUnknownEnvironment(t *testing.T) {
	t.Parallel()

	env := completeEnvironment()
	env["ENVIRONMENT"] = "mars"
	_, err := LoadConfig(lookupFrom(env))
	if err == nil || !strings.Contains(err.Error(), "ENVIRONMENT") {
		t.Fatalf("LoadConfig() error = %v, want environment error", err)
	}
}

func TestLoadConfigAcceptsCompleteEnvironment(t *testing.T) {
	t.Parallel()

	cfg, err := LoadConfig(lookupFrom(completeEnvironment()))
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.APIAddr != ":8080" || cfg.InternalAddr != ":8081" || cfg.WorkerInternalAddr != ":8082" || cfg.Environment != "test" {
		t.Fatalf("LoadConfig() = %#v, want complete environment", cfg)
	}
	if len(cfg.TrustedProxyCIDRs) != 1 || cfg.RequestTimeout != 2*time.Second {
		t.Fatalf("LoadConfig() = %#v, want parsed CIDR and duration", cfg)
	}
}

func completeConfig() Config {
	return Config{
		APIAddr:            ":8080",
		InternalAddr:       ":8081",
		WorkerInternalAddr: ":8082",
		DatabaseURL:        "postgres://travel:travel@127.0.0.1:5432/travel",
		MigrationDir:       "migrations",
		S3Endpoint:         "http://127.0.0.1:9000",
		S3Region:           "us-east-1",
		S3Bucket:           "private-imports",
		PublicMediaBaseURL: "http://127.0.0.1:18082/media/",
		ShutdownTimeout:    10 * time.Second,
		RequestTimeout:     2 * time.Second,
		JobTimeout:         30 * time.Second,
		Environment:        "test",
	}
}

func completeEnvironment() map[string]string {
	return map[string]string{
		"API_ADDR":              ":8080",
		"INTERNAL_ADDR":         ":8081",
		"WORKER_INTERNAL_ADDR":  ":8082",
		"DATABASE_URL":          "postgres://travel:travel@127.0.0.1:5432/travel",
		"MIGRATION_DIR":         "migrations",
		"S3_ENDPOINT":           "http://127.0.0.1:9000",
		"S3_REGION":             "us-east-1",
		"S3_BUCKET":             "private-imports",
		"PUBLIC_MEDIA_BASE_URL": "http://127.0.0.1:18082/media/",
		"TRUSTED_PROXY_CIDRS":   "127.0.0.0/8",
		"SHUTDOWN_TIMEOUT":      "10s",
		"REQUEST_TIMEOUT":       "2s",
		"JOB_TIMEOUT":           "30s",
		"ENVIRONMENT":           "test",
	}
}

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}
