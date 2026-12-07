package envcfg

import (
	"os"
	"testing"
)

// unset removes env vars for the duration of the test and restores them.
func unset(t *testing.T, keys ...string) {
	t.Helper()

	for _, key := range keys {
		old, had := os.LookupEnv(key)
		_ = os.Unsetenv(key)
		t.Cleanup(func() {
			if had {
				_ = os.Setenv(key, old)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
}

func TestHTTPAddr(t *testing.T) {
	t.Run("APP_HTTP set is returned as-is (no trimming)", func(t *testing.T) {
		t.Setenv("APP_HTTP", "127.0.0.1:9001")
		assertHTTPAddr(t, "127.0.0.1:9001")
	})

	t.Run("APP_HTTP value used verbatim even if it looks malformed", func(t *testing.T) {
		t.Setenv("APP_HTTP", " :9005 ")
		assertHTTPAddr(t, " :9005 ")
	})

	t.Run("PORT fallback when APP_HTTP is unset", func(t *testing.T) {
		unset(t, "APP_HTTP")
		t.Setenv("PORT", "9002")
		assertHTTPAddr(t, ":9002")
	})

	t.Run("APP_HTTP wins over PORT when both are set", func(t *testing.T) {
		t.Setenv("APP_HTTP", "127.0.0.1:9003")
		t.Setenv("PORT", "9002")
		assertHTTPAddr(t, "127.0.0.1:9003")
	})

	t.Run("empty APP_HTTP counts as unset (PORT fallback still applies)", func(t *testing.T) {
		t.Setenv("APP_HTTP", "")
		t.Setenv("PORT", "9002")
		assertHTTPAddr(t, ":9002")
	})

	t.Run("empty APP_HTTP and empty PORT", func(t *testing.T) {
		t.Setenv("APP_HTTP", "")
		t.Setenv("PORT", "")
		assertHTTPAddr(t, "")
	})

	t.Run("both unset", func(t *testing.T) {
		unset(t, "APP_HTTP", "PORT")
		assertHTTPAddr(t, "")
	})
}

func TestHTTPAddrWithDefault(t *testing.T) {
	t.Run("APP_HTTP set reports itself as source", func(t *testing.T) {
		t.Setenv("APP_HTTP", "0.0.0.0:8090")
		assertHTTPAddrWithDefault(t, "0.0.0.0:8090", "APP_HTTP")
	})

	t.Run("PORT fallback reports PORT as source", func(t *testing.T) {
		unset(t, "APP_HTTP")
		t.Setenv("PORT", "9002")
		assertHTTPAddrWithDefault(t, ":9002", "PORT")
	})

	t.Run("APP_HTTP wins over PORT when both are set", func(t *testing.T) {
		t.Setenv("APP_HTTP", "127.0.0.1:9003")
		t.Setenv("PORT", "9002")
		assertHTTPAddrWithDefault(t, "127.0.0.1:9003", "APP_HTTP")
	})

	t.Run("empty APP_HTTP and empty PORT fall through to the default", func(t *testing.T) {
		t.Setenv("APP_HTTP", "")
		t.Setenv("PORT", "")
		assertHTTPAddrWithDefault(t, DefaultHTTPAddr, "default")
	})

	t.Run("both unset fall through to the default", func(t *testing.T) {
		unset(t, "APP_HTTP", "PORT")
		assertHTTPAddrWithDefault(t, DefaultHTTPAddr, "default")
	})
}

func TestDataDir(t *testing.T) {
	t.Run("APP_DIR set is returned as-is", func(t *testing.T) {
		t.Setenv("APP_DIR", "/tmp/app-data")
		assertDataDir(t, "/tmp/app-data")
	})

	t.Run("empty APP_DIR counts as unset", func(t *testing.T) {
		t.Setenv("APP_DIR", "")
		assertDataDir(t, "")
	})

	t.Run("APP_DIR unset", func(t *testing.T) {
		unset(t, "APP_DIR")
		assertDataDir(t, "")
	})
}

func TestBothUnset(t *testing.T) {
	unset(t, "APP_DIR", "APP_HTTP", "PORT")

	assertDataDir(t, "")
	assertHTTPAddr(t, "")
}

func assertHTTPAddr(t *testing.T, want string) {
	t.Helper()

	if got := HTTPAddr(); got != want {
		t.Fatalf("HTTPAddr() = %q, want %q", got, want)
	}
}

func assertDataDir(t *testing.T, want string) {
	t.Helper()

	if got := DataDir(); got != want {
		t.Fatalf("DataDir() = %q, want %q", got, want)
	}
}

func assertHTTPAddrWithDefault(t *testing.T, wantAddr string, wantSource string) {
	t.Helper()

	addr, source := HTTPAddrWithDefault()
	if addr != wantAddr || source != wantSource {
		t.Fatalf("HTTPAddrWithDefault() = (%q, %q), want (%q, %q)", addr, source, wantAddr, wantSource)
	}
}
