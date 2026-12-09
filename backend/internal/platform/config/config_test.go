package config

import "testing"

func TestResolveDatabaseURL(t *testing.T) {
	t.Run("required", func(t *testing.T) {
		t.Setenv("POSTGRES_URL", "")

		if _, err := resolveDatabaseURL(); err == nil {
			t.Fatal("expected error for missing POSTGRES_URL")
		}
	})

	t.Run("accepts postgres scheme", func(t *testing.T) {
		const dsn = "postgres://user:pass@db.example.com:5432/app?sslmode=require"
		t.Setenv("POSTGRES_URL", dsn)

		got, err := resolveDatabaseURL()
		if err != nil {
			t.Fatalf("resolveDatabaseURL: %v", err)
		}
		if got != dsn {
			t.Fatalf("url = %q, want %q", got, dsn)
		}
	})

	t.Run("accepts postgresql scheme", func(t *testing.T) {
		const dsn = "postgresql://user:pass@db.example.com:5432/app"
		t.Setenv("POSTGRES_URL", dsn)

		got, err := resolveDatabaseURL()
		if err != nil {
			t.Fatalf("resolveDatabaseURL: %v", err)
		}
		if got != dsn {
			t.Fatalf("url = %q, want %q", got, dsn)
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		const dsn = "postgres://user:pass@db.example.com:5432/app"
		t.Setenv("POSTGRES_URL", "  "+dsn+"  ")

		got, err := resolveDatabaseURL()
		if err != nil {
			t.Fatalf("resolveDatabaseURL: %v", err)
		}
		if got != dsn {
			t.Fatalf("url = %q, want %q", got, dsn)
		}
	})

	t.Run("rejects unsupported scheme", func(t *testing.T) {
		t.Setenv("POSTGRES_URL", "http://localhost:5432/app")

		if _, err := resolveDatabaseURL(); err == nil {
			t.Fatal("expected error for unsupported scheme")
		}
	})

	t.Run("rejects missing host", func(t *testing.T) {
		t.Setenv("POSTGRES_URL", "postgres:///app")

		if _, err := resolveDatabaseURL(); err == nil {
			t.Fatal("expected error for missing host")
		}
	})
}

func TestResolveRedisURL(t *testing.T) {
	t.Run("disabled when empty", func(t *testing.T) {
		t.Setenv("REDIS_URL", "")

		got, err := resolveRedisURL()
		if err != nil {
			t.Fatalf("resolveRedisURL: %v", err)
		}
		if got != "" {
			t.Fatalf("url = %q, want empty", got)
		}
	})

	t.Run("accepts redis scheme", func(t *testing.T) {
		const dsn = "redis://:secret@cache.example.com:6379/0"
		t.Setenv("REDIS_URL", dsn)

		got, err := resolveRedisURL()
		if err != nil {
			t.Fatalf("resolveRedisURL: %v", err)
		}
		if got != dsn {
			t.Fatalf("url = %q, want %q", got, dsn)
		}
	})

	t.Run("accepts rediss scheme", func(t *testing.T) {
		const dsn = "rediss://:secret@cache.example.com:6380/1"
		t.Setenv("REDIS_URL", dsn)

		got, err := resolveRedisURL()
		if err != nil {
			t.Fatalf("resolveRedisURL: %v", err)
		}
		if got != dsn {
			t.Fatalf("url = %q, want %q", got, dsn)
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		const dsn = "rediss://:secret@cache.example.com:6380/1"
		t.Setenv("REDIS_URL", "\t"+dsn+"\n")

		got, err := resolveRedisURL()
		if err != nil {
			t.Fatalf("resolveRedisURL: %v", err)
		}
		if got != dsn {
			t.Fatalf("url = %q, want %q", got, dsn)
		}
	})

	t.Run("rejects unsupported scheme", func(t *testing.T) {
		t.Setenv("REDIS_URL", "http://cache:6379/0")

		if _, err := resolveRedisURL(); err == nil {
			t.Fatal("expected error for unsupported scheme")
		}
	})

	t.Run("rejects missing host", func(t *testing.T) {
		t.Setenv("REDIS_URL", "redis:///0")

		if _, err := resolveRedisURL(); err == nil {
			t.Fatal("expected error for missing host")
		}
	})
}

func TestGetEnvInt32Strict(t *testing.T) {
	t.Run("default when empty", func(t *testing.T) {
		t.Setenv("TEST_INT", "")

		got, err := getEnvInt32Strict("TEST_INT", 10)
		if err != nil {
			t.Fatalf("getEnvInt32Strict: %v", err)
		}
		if got != 10 {
			t.Fatalf("value = %d, want 10", got)
		}
	})

	t.Run("override", func(t *testing.T) {
		t.Setenv("TEST_INT", " 7 ")

		got, err := getEnvInt32Strict("TEST_INT", 10)
		if err != nil {
			t.Fatalf("getEnvInt32Strict: %v", err)
		}
		if got != 7 {
			t.Fatalf("value = %d, want 7", got)
		}
	})

	t.Run("rejects zero", func(t *testing.T) {
		t.Setenv("TEST_INT", "0")

		if _, err := getEnvInt32Strict("TEST_INT", 10); err == nil {
			t.Fatal("expected error for zero")
		}
	})

	t.Run("rejects negative", func(t *testing.T) {
		t.Setenv("TEST_INT", "-1")

		if _, err := getEnvInt32Strict("TEST_INT", 10); err == nil {
			t.Fatal("expected error for negative value")
		}
	})

	t.Run("rejects non-numeric", func(t *testing.T) {
		t.Setenv("TEST_INT", "many")

		if _, err := getEnvInt32Strict("TEST_INT", 10); err == nil {
			t.Fatal("expected error for non-numeric value")
		}
	})

	t.Run("accepts int32 max", func(t *testing.T) {
		t.Setenv("TEST_INT", "2147483647")

		got, err := getEnvInt32Strict("TEST_INT", 10)
		if err != nil {
			t.Fatalf("getEnvInt32Strict: %v", err)
		}
		if got != 2147483647 {
			t.Fatalf("value = %d, want 2147483647", got)
		}
	})

	t.Run("rejects value above int32", func(t *testing.T) {
		t.Setenv("TEST_INT", "2147483648")

		if _, err := getEnvInt32Strict("TEST_INT", 10); err == nil {
			t.Fatal("expected error for value above int32")
		}
	})
}

func TestLoadPostgresMaxConns(t *testing.T) {
	t.Run("reads POSTGRES_MAX_CONNS", func(t *testing.T) {
		t.Setenv("POSTGRES_URL", "postgres://user:pass@localhost:5432/app")
		t.Setenv("REDIS_URL", "")
		t.Setenv("POSTGRES_MAX_CONNS", "7")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.PostgresMaxConns != 7 {
			t.Fatalf("PostgresMaxConns = %d, want 7", cfg.PostgresMaxConns)
		}
	})

	t.Run("defaults to 10", func(t *testing.T) {
		t.Setenv("POSTGRES_URL", "postgres://user:pass@localhost:5432/app")
		t.Setenv("REDIS_URL", "")
		t.Setenv("POSTGRES_MAX_CONNS", "")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.PostgresMaxConns != 10 {
			t.Fatalf("PostgresMaxConns = %d, want 10", cfg.PostgresMaxConns)
		}
	})

	t.Run("rejects invalid value", func(t *testing.T) {
		t.Setenv("POSTGRES_URL", "postgres://user:pass@localhost:5432/app")
		t.Setenv("REDIS_URL", "")
		t.Setenv("POSTGRES_MAX_CONNS", "0")

		if _, err := Load(); err == nil {
			t.Fatal("expected error for POSTGRES_MAX_CONNS=0")
		}
	})
}
