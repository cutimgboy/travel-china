package bootstrap

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const (
	defaultAPIAddr            = ":8080"
	defaultInternalAddr       = ":8081"
	defaultWorkerInternalAddr = ":8082"
	defaultShutdownTimeout    = 15 * time.Second
	defaultRequestTimeout     = 30 * time.Second
	defaultJobTimeout         = 5 * time.Minute
	defaultEnvironment        = "development"
)

type Config struct {
	APIAddr            string
	InternalAddr       string
	WorkerInternalAddr string
	DatabaseURL        string
	MigrationDir       string
	S3Endpoint         string
	S3Region           string
	S3Bucket           string
	PublicMediaBaseURL string
	TrustedProxyCIDRs  []netip.Prefix
	ShutdownTimeout    time.Duration
	RequestTimeout     time.Duration
	JobTimeout         time.Duration
	Environment        string
}

func LoadConfig(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		APIAddr:            valueOrDefault(lookup, "API_ADDR", defaultAPIAddr),
		InternalAddr:       valueOrDefault(lookup, "INTERNAL_ADDR", defaultInternalAddr),
		WorkerInternalAddr: valueOrDefault(lookup, "WORKER_INTERNAL_ADDR", defaultWorkerInternalAddr),
		DatabaseURL:        value(lookup, "DATABASE_URL"),
		MigrationDir:       value(lookup, "MIGRATION_DIR"),
		S3Endpoint:         value(lookup, "S3_ENDPOINT"),
		S3Region:           value(lookup, "S3_REGION"),
		S3Bucket:           value(lookup, "S3_BUCKET"),
		PublicMediaBaseURL: value(lookup, "PUBLIC_MEDIA_BASE_URL"),
		ShutdownTimeout:    durationOrDefault(lookup, "SHUTDOWN_TIMEOUT", defaultShutdownTimeout),
		RequestTimeout:     durationOrDefault(lookup, "REQUEST_TIMEOUT", defaultRequestTimeout),
		JobTimeout:         durationOrDefault(lookup, "JOB_TIMEOUT", defaultJobTimeout),
		Environment:        valueOrDefault(lookup, "ENVIRONMENT", defaultEnvironment),
	}

	var errs []error
	if raw := value(lookup, "TRUSTED_PROXY_CIDRS"); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			prefix, err := netip.ParsePrefix(strings.TrimSpace(item))
			if err != nil {
				errs = append(errs, fmt.Errorf("TRUSTED_PROXY_CIDRS: %w", err))
				continue
			}
			cfg.TrustedProxyCIDRs = append(cfg.TrustedProxyCIDRs, prefix)
		}
	}
	if err := cfg.Validate(); err != nil {
		errs = append(errs, err)
	}
	return cfg, errors.Join(errs...)
}

func (c Config) Validate() error {
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.MigrationDir == "" {
		errs = append(errs, errors.New("MIGRATION_DIR is required"))
	}
	if c.S3Endpoint == "" {
		errs = append(errs, errors.New("S3_ENDPOINT is required"))
	} else if endpoint, err := url.Parse(c.S3Endpoint); err != nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.User != nil {
		errs = append(errs, errors.New("S3_ENDPOINT must be an http(s) URL without credentials"))
	}
	if c.S3Region == "" {
		errs = append(errs, errors.New("S3_REGION is required"))
	}
	if c.S3Bucket == "" {
		errs = append(errs, errors.New("S3_BUCKET is required"))
	}
	if c.PublicMediaBaseURL == "" {
		errs = append(errs, errors.New("PUBLIC_MEDIA_BASE_URL is required"))
	} else if base, err := url.Parse(c.PublicMediaBaseURL); err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") || base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		errs = append(errs, errors.New("PUBLIC_MEDIA_BASE_URL must be an http(s) URL without credentials, query, or fragment"))
	}
	if c.APIAddr == "" {
		errs = append(errs, errors.New("API_ADDR is required"))
	}
	if c.InternalAddr == "" {
		errs = append(errs, errors.New("INTERNAL_ADDR is required"))
	}
	if c.WorkerInternalAddr == "" {
		errs = append(errs, errors.New("WORKER_INTERNAL_ADDR is required"))
	}
	addresses := []struct {
		name  string
		value string
	}{{"API_ADDR", c.APIAddr}, {"INTERNAL_ADDR", c.InternalAddr}, {"WORKER_INTERNAL_ADDR", c.WorkerInternalAddr}}
	for left := range addresses {
		for right := left + 1; right < len(addresses); right++ {
			if addresses[left].value != "" && addresses[left].value == addresses[right].value {
				errs = append(errs, fmt.Errorf("%s and %s must differ", addresses[left].name, addresses[right].name))
			}
		}
	}
	for field, timeout := range map[string]time.Duration{
		"SHUTDOWN_TIMEOUT": c.ShutdownTimeout,
		"REQUEST_TIMEOUT":  c.RequestTimeout,
		"JOB_TIMEOUT":      c.JobTimeout,
	} {
		if timeout <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", field))
		}
	}
	switch c.Environment {
	case "development", "test", "staging", "production":
	default:
		errs = append(errs, fmt.Errorf("ENVIRONMENT %q is unknown", c.Environment))
	}
	return errors.Join(errs...)
}

func value(lookup func(string) (string, bool), key string) string {
	if value, ok := lookup(key); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

func valueOrDefault(lookup func(string) (string, bool), key, fallback string) string {
	if value := value(lookup, key); value != "" {
		return value
	}
	return fallback
}

func durationOrDefault(lookup func(string) (string, bool), key string, fallback time.Duration) time.Duration {
	value := value(lookup, key)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0
	}
	return duration
}
