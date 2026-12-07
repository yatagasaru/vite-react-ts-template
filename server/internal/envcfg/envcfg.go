// Package envcfg resolves the APP_* env vars used as CLI flag defaults
// (flag > env > PocketBase default). An empty value counts as unset.
package envcfg

import "os"

// DataDir returns APP_DIR, or "" to let PocketBase use its default.
func DataDir() string {
	return os.Getenv("APP_DIR")
}

// DefaultHTTPAddr is the fallback listen address.
const DefaultHTTPAddr = "127.0.0.1:8090"

// HTTPAddr returns APP_HTTP, else ":"+PORT, else "".
func HTTPAddr() string {
	addr, _ := resolveHTTPAddr()
	return addr
}

// HTTPAddrWithDefault returns the effective address and its source:
// "APP_HTTP", "PORT", or "default".
func HTTPAddrWithDefault() (string, string) {
	if addr, source := resolveHTTPAddr(); addr != "" {
		return addr, source
	}
	return DefaultHTTPAddr, "default"
}

func resolveHTTPAddr() (string, string) {
	if addr := os.Getenv("APP_HTTP"); addr != "" {
		return addr, "APP_HTTP"
	}
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port, "PORT"
	}
	return "", ""
}
