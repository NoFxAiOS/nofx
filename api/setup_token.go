package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"

	"nofx/logger"
)

// minSetupTokenLength rejects operator-chosen tokens short enough to guess
// through the throttled registration endpoint.
const minSetupTokenLength = 16

// A fresh instance has no owner yet, and "first registration wins" would hand
// it to whoever reaches the port first (public PaaS URL, reverse proxy brought
// up before setup, a port published on all interfaces). First registration
// therefore requires a secret only the operator can read: NOFX_SETUP_TOKEN, or
// a random token printed to the server log at startup.
//
// There is deliberately no loopback exemption: behind the bundled nginx (and
// on single-container deployments) every browser request reaches the API from
// a loopback or private peer, so the peer address says nothing about who is
// on the other end.
func resolveSetupToken(configured string) (token string, generated bool, err error) {
	configured = strings.TrimSpace(configured)
	if configured != "" {
		if len(configured) < minSetupTokenLength {
			return "", false, fmt.Errorf("must be at least %d characters", minSetupTokenLength)
		}
		return configured, false, nil
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", false, fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(raw), true, nil
}

// validSetupToken compares in constant time. An empty expected token never
// matches, so a Server built without one fails closed.
func (s *Server) validSetupToken(candidate string) bool {
	candidate = strings.TrimSpace(candidate)
	if s.setupToken == "" || candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(s.setupToken)) == 1
}

// announceSetupToken tells the operator how to claim an instance that has no
// owner yet. It prints nothing once an account exists.
func (s *Server) announceSetupToken() {
	if s.store == nil {
		return
	}
	count, err := s.store.User().Count()
	if err != nil || count > 0 {
		return
	}
	logger.Warnf("🔐 This instance has no owner account yet. Creating it requires the setup token.")
	if s.setupTokenGenerated {
		logger.Warnf("🔐 Setup token: %s", s.setupToken)
		logger.Warnf("🔐 Enter it on the registration page. It changes on every restart until an account exists; set NOFX_SETUP_TOKEN to choose your own.")
		return
	}
	logger.Warnf("🔐 Use the value of NOFX_SETUP_TOKEN on the registration page.")
}

// warnIfPlaintextExposed flags a native install listening beyond loopback.
// The API speaks plain HTTP, so passwords, session tokens and exchange keys
// are readable on the network path unless a TLS reverse proxy sits in front.
// Containers always bind their internal interface; their exposure is decided
// by the published ports, which this process cannot see.
func warnIfPlaintextExposed(bindHost string) {
	if isLoopbackHost(bindHost) || runningInContainer() {
		return
	}
	logger.Warnf("⚠️  API is listening on %s over plain HTTP. Passwords, session tokens and exchange API keys are sent unencrypted. "+
		"Bind 127.0.0.1 and use an SSH tunnel, or put an HTTPS reverse proxy in front (see docs/getting-started/https.md).", bindHost)
}

func isLoopbackHost(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func runningInContainer() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}
