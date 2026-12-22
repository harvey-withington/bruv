package oauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/url"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/devices"
)

// Client is an MCP client that registered itself (RFC 7591). Every one is
// public: it has no secret, and PKCE is what proves the code is its own.
//
// Nothing about a client is stored. Its id is what it registered with,
// signed with the server's key, so a registration survives restarts and
// a client can't be made up or changed.
type Client struct {
	Name      string   `json:"n"`
	Redirects []string `json:"r"`
}

const (
	maxRedirects = 5
	maxRedirect  = 512
)

// ErrBadClient is a client id this server didn't sign.
var ErrBadClient = &Error{Code: "invalid_client", Description: "that client isn't registered with this server"}

// register checks what a client registers with and signs it into its id.
func (s *Server) register(name string, redirects []string) (string, Client, error) {
	name = devices.CleanName(name)
	if name == "" {
		name = "MCP client"
	}
	if len(redirects) == 0 || len(redirects) > maxRedirects {
		return "", Client{}, &Error{Code: "invalid_redirect_uri", Description: "give between 1 and 5 redirect_uris"}
	}
	for _, r := range redirects {
		if !redirectAllowed(r) {
			return "", Client{}, &Error{Code: "invalid_redirect_uri", Description: "a redirect_uri must be https, http on this computer (loopback), or an app's own scheme"}
		}
	}
	client := Client{Name: name, Redirects: slices.Clone(redirects)}
	raw, err := json.Marshal(client)
	if err != nil {
		return "", Client{}, err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	return payload + "." + s.sign(payload), client, nil
}

// client reads a client id back, refusing one this server didn't sign.
func (s *Server) client(id string) (Client, error) {
	payload, sig, ok := strings.Cut(id, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(payload))) {
		return Client{}, ErrBadClient
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	var client Client
	if err != nil || json.Unmarshal(raw, &client) != nil {
		return Client{}, ErrBadClient
	}
	return client, nil
}

func (s *Server) sign(payload string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte("client:" + payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// redirectFor is the registered redirect a request goes back to: the one
// it names, or the client's only one when it names none. A loopback one
// matches on any port, as RFC 8252 asks: a CLI listens wherever it can.
func (c Client) redirectFor(given string) (string, bool) {
	if given == "" {
		if len(c.Redirects) == 1 {
			return c.Redirects[0], true
		}
		return "", false
	}
	for _, r := range c.Redirects {
		if r == given || sameLoopback(r, given) {
			return given, true
		}
	}
	return "", false
}

// blockedSchemes can't be a redirect: they run or show something in the
// browser instead of handing the code to an app.
var blockedSchemes = []string{"javascript", "data", "file", "vbscript", "blob", "about", "ftp", "ws", "wss"}

// redirectAllowed is a redirect a client may register: https; http to a
// loopback address (a CLI listening on this computer); or an app's own
// scheme (RFC 8252 7.1).
func redirectAllowed(raw string) bool {
	if len(raw) > maxRedirect {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Fragment != "" || u.User != nil || u.Scheme == "" {
		return false
	}
	switch scheme := strings.ToLower(u.Scheme); {
	case scheme == "https":
		return u.Host != ""
	case scheme == "http":
		return isLoopback(u.Hostname())
	default:
		return !slices.Contains(blockedSchemes, scheme)
	}
}

func sameLoopback(registered, given string) bool {
	a, errA := url.Parse(registered)
	b, errB := url.Parse(given)
	if errA != nil || errB != nil || a.Scheme != "http" || b.Scheme != "http" || !isLoopback(a.Hostname()) {
		return false
	}
	return a.Hostname() == b.Hostname() && a.EscapedPath() == b.EscapedPath() && a.RawQuery == b.RawQuery
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
