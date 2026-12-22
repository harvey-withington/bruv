package remote

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/harvey-withington/bruv/app/internal/devices"
	"github.com/harvey-withington/bruv/app/internal/oauth"
)

// An MCP client signing in to a vault's board tools (internal/oauth,
// decision 0013), as the MCP authorization spec has it:
//
//	GET  /.well-known/oauth-protected-resource/repos/{repo}/mcp  where to sign in (RFC 9728)
//	GET  /.well-known/oauth-authorization-server                 how (RFC 8414)
//	POST /oauth/register     a client registers itself (RFC 7591)
//	GET  /oauth/authorize    the browser starts here, and is sent to the approval page
//	POST /oauth/token        a code or a refresh token becomes tokens
//
// and the approval page's own routes:
//
//	GET  /oauth/requests/{id}         what is asking
//	POST /oauth/requests/{id}/allow   approved by this paired browser (its token)
//	POST /oauth/requests/{id}/deny    turned away
//	POST /oauth/requests/{id}/pair    {code, name}: ask a paired device to approve
//	POST /oauth/requests/{id}/claim   {id, claim}: its answer, or 202 while waiting
//
// Each of these answers {redirect}: where the browser goes next.

const (
	maxRegisterBody = 16 << 10
	maxTokenBody    = 8 << 10
	// approvePage is the frontend's page for a waiting sign-in.
	approvePage = "/#/authorize/"
)

type oauthRoutes struct {
	server *oauth.Server
}

func (o *oauthRoutes) mount(mux *http.ServeMux, open, guard func(http.Handler) http.Handler) {
	mux.Handle("GET /.well-known/oauth-protected-resource/repos/{repo}/mcp", public(http.HandlerFunc(o.resourceMetadata)))
	mux.Handle("GET /.well-known/oauth-authorization-server", public(http.HandlerFunc(o.serverMetadata)))
	mux.Handle("POST /oauth/register", public(http.HandlerFunc(o.register)))
	mux.Handle("GET /oauth/authorize", http.HandlerFunc(o.authorize))
	mux.Handle("POST /oauth/token", public(http.HandlerFunc(o.token)))
	mux.Handle("GET /oauth/requests/{id}", open(http.HandlerFunc(o.request)))
	mux.Handle("POST /oauth/requests/{id}/allow", guard(http.HandlerFunc(o.allow)))
	mux.Handle("POST /oauth/requests/{id}/deny", open(http.HandlerFunc(o.deny)))
	mux.Handle("POST /oauth/requests/{id}/pair", open(http.HandlerFunc(o.pair)))
	mux.Handle("POST /oauth/requests/{id}/claim", open(http.HandlerFunc(o.claim)))
}

// baseURL is this server as the caller reached it: the issuer, and what
// every address in the metadata starts with. A proxy in front (Tailscale
// Serve) says the caller used https.
func baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// resourceMetadataURL is where a vault's board tools say to look when a
// call comes without a token.
func resourceMetadataURL(r *http.Request, repo string) string {
	return baseURL(r) + "/.well-known/oauth-protected-resource/repos/" + url.PathEscape(repo) + "/mcp"
}

func (o *oauthRoutes) resourceMetadata(w http.ResponseWriter, r *http.Request) {
	base := baseURL(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"resource":                 base + "/repos/" + url.PathEscape(r.PathValue("repo")) + "/mcp",
		"authorization_servers":    []string{base},
		"bearer_methods_supported": []string{"header"},
		"resource_name":            "BRUV",
	})
}

func (o *oauthRoutes) serverMetadata(w http.ResponseWriter, r *http.Request) {
	base := baseURL(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                base,
		"authorization_endpoint":                base + "/oauth/authorize",
		"token_endpoint":                        base + "/oauth/token",
		"registration_endpoint":                 base + "/oauth/register",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none"},
	})
}

func (o *oauthRoutes) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClientName   string   `json:"client_name"`
		RedirectURIs []string `json:"redirect_uris"`
	}
	if err := readJSON(w, r, maxRegisterBody, &in); err != nil {
		writeOAuthError(w, &oauth.Error{Code: "invalid_client_metadata", Description: "the registration must be JSON"})
		return
	}
	id, client, err := o.server.Register(in.ClientName, in.RedirectURIs)
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	// Every client is public: whatever it asked for, it authenticates with
	// nothing but PKCE.
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id":                  id,
		"client_id_issued_at":        time.Now().Unix(),
		"client_name":                client.Name,
		"redirect_uris":              client.Redirects,
		"token_endpoint_auth_method": "none",
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
	})
}

func (o *oauthRoutes) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pending, err := o.server.Authorize(oauth.AuthorizeParams{
		ResponseType: q.Get("response_type"), ClientID: q.Get("client_id"), RedirectURI: q.Get("redirect_uri"), State: q.Get("state"),
		Challenge: q.Get("code_challenge"), ChallengeMode: q.Get("code_challenge_method"), Resource: q.Get("resource"),
	})
	var refusal *oauth.Refusal
	var bad *oauth.Error
	switch {
	case errors.As(err, &refusal):
		http.Redirect(w, r, refusal.Redirect, http.StatusFound)
	case errors.As(err, &bad):
		// Not sent back: a redirect that didn't check out can't be trusted.
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "BRUV couldn't start this sign-in: "+bad.Description, http.StatusBadRequest)
	case err != nil:
		http.Error(w, "BRUV couldn't start this sign-in", http.StatusInternalServerError)
	default:
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, approvePage+pending.ID, http.StatusFound)
	}
}

func (o *oauthRoutes) token(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxTokenBody)
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, &oauth.Error{Code: "invalid_request", Description: "the request must be a form"})
		return
	}
	var device devices.Device
	var tokens devices.Tokens
	var err error
	switch f := r.PostForm; f.Get("grant_type") {
	case "authorization_code":
		device, tokens, err = o.server.Exchange(f.Get("code"), f.Get("code_verifier"), f.Get("client_id"), f.Get("redirect_uri"), f.Get("resource"))
	case "refresh_token":
		device, tokens, err = o.server.Refresh(f.Get("refresh_token"))
	default:
		err = &oauth.Error{Code: "unsupported_grant_type", Description: "grant_type must be authorization_code or refresh_token"}
	}
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  tokens.Access,
		"token_type":    "Bearer",
		"expires_in":    int(time.Until(tokens.ExpiresAt).Seconds()),
		"refresh_token": tokens.Refresh,
		"device_id":     device.ID,
	})
}

func (o *oauthRoutes) request(w http.ResponseWriter, r *http.Request) {
	pending, err := o.server.Request(r.PathValue("id"))
	if err != nil {
		writeSignInError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pending)
}

func (o *oauthRoutes) allow(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	o.answer(w)(o.server.Allow(r.PathValue("id"), in.Name))
}

func (o *oauthRoutes) deny(w http.ResponseWriter, r *http.Request) {
	o.answer(w)(o.server.Deny(r.PathValue("id")))
}

func (o *oauthRoutes) pair(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	id, claim, err := o.server.RequestPairing(r.PathValue("id"), clientAddr(r), in.Code, in.Name, sameMachine(r))
	if err != nil {
		writeSignInError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "claim": claim})
}

func (o *oauthRoutes) claim(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		Claim string `json:"claim"`
	}
	if !readPairBody(w, r, &in) {
		return
	}
	o.answer(w)(o.server.ClaimPairing(r.Context(), r.PathValue("id"), in.ID, in.Claim))
}

// answer writes where the browser goes next, or why it can't.
func (o *oauthRoutes) answer(w http.ResponseWriter) func(string, error) {
	return func(redirect string, err error) {
		if err != nil {
			writeSignInError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"redirect": redirect})
	}
}

// writeSignInError answers a failed call from the approval page: a
// sign-in that isn't waiting is 404 (start again), the rest as pairing's.
func writeSignInError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, oauth.ErrNoRequest), errors.Is(err, oauth.ErrNotThisPairing):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writePairError(w, err)
	}
}

// writeOAuthError answers an OAuth client the way RFC 6749 5.2 says.
func writeOAuthError(w http.ResponseWriter, err error) {
	var bad *oauth.Error
	if !errors.As(err, &bad) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error", "error_description": "BRUV couldn't finish the sign-in"})
		return
	}
	status := http.StatusBadRequest
	if bad.Code == "invalid_client" {
		status = http.StatusUnauthorized
	}
	writeJSON(w, status, map[string]string{"error": bad.Code, "error_description": bad.Description})
}

// toolsAuthenticator is an Authenticator that also knows grants: an
// assistant's sign-in for one vault's board tools.
type toolsAuthenticator interface {
	AuthenticateTools(token, vault string) (devices.Device, bool)
}

// toolsAuthenticated guards a vault's board tools: a paired device's
// token, or a grant's for this vault. Without one it says where to sign
// in (RFC 9728 5.1), so an MCP client can start OAuth.
func toolsAuthenticated(auth Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		repo := r.PathValue("repo")
		token, ok := bearer(r)
		var device devices.Device
		if ok {
			if tools, can := auth.(toolsAuthenticator); can {
				device, ok = tools.AuthenticateTools(token, repo)
			} else {
				device, ok = auth.Authenticate(token)
			}
		}
		if !ok {
			challenge := `Bearer resource_metadata="` + resourceMetadataURL(r, repo) + `"`
			if token != "" {
				challenge += `, error="invalid_token"`
			}
			w.Header().Set("WWW-Authenticate", challenge)
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(devices.WithCaller(r.Context(), device)))
	})
}
