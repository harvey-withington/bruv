package remote

import (
	"encoding/json"
	"mime"
	"net"
	"net/http"
	"strings"
)

func init() {
	// Not every OS knows these, and nosniff means a wrong type is a file
	// the browser refuses.
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
	_ = mime.AddExtensionType(".svg", "image/svg+xml")
}

// manifestPath is where the page links its web app manifest.
const manifestPath = "/manifest.webmanifest"

// The colour the installed app's window opens in before the page paints:
// the dark theme's background.
const manifestColour = "#18181b"

type webManifest struct {
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description"`
	ID              string         `json:"id"`
	StartURL        string         `json:"start_url"`
	Scope           string         `json:"scope"`
	Display         string         `json:"display"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Lang            string         `json:"lang"`
	Dir             string         `json:"dir"`
	Icons           []manifestIcon `json:"icons"`
	ShareTarget     shareTarget    `json:"share_target"`
}

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

type shareTarget struct {
	Action string            `json:"action"`
	Method string            `json:"method"`
	Params map[string]string `json:"params"`
}

// manifestHandler serves the web app manifest, named for the machine the
// request was sent to, so a phone paired with two servers tells their
// icons apart: "BRUV - laptop", "BRUV laptop" under the icon.
//
// Sharing to the installed app (Android) opens /share?title=&text=&url=,
// which is the page like any other path; the page reads the query. It is
// a GET: declaring POST without files makes Chrome drop the app from the
// share sheet.
func manifestHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, short := "BRUV", "BRUV"
		if machine := machineName(requestHost(r)); machine != "" {
			name, short = "BRUV - "+machine, "BRUV "+machine
		}
		w.Header().Set("Content-Type", "application/manifest+json")
		// It differs by host, so nothing between may keep one host's
		// copy for another.
		w.Header().Set("Cache-Control", "no-cache")
		_ = json.NewEncoder(w).Encode(webManifest{
			Name:            name,
			ShortName:       short,
			Description:     "Your most organised best bud.",
			ID:              "/",
			StartURL:        "/",
			Scope:           "/",
			Display:         "standalone",
			ThemeColor:      manifestColour,
			BackgroundColor: manifestColour,
			Lang:            "en",
			Dir:             "ltr",
			Icons: []manifestIcon{
				{Src: "/icon.svg", Sizes: "any", Type: "image/svg+xml", Purpose: "any"},
				// Chrome installs an app only with a PNG icon of at least 144 px.
				{Src: "/icon-192.png", Sizes: "192x192", Type: "image/png"},
				{Src: "/icon-512.png", Sizes: "512x512", Type: "image/png"},
			},
			ShareTarget: shareTarget{Action: "/share", Method: http.MethodGet, Params: map[string]string{"title": "title", "text": "text", "url": "url"}},
		})
	})
}

// requestHost is the name the client used for the server: what a proxy
// in front says it was, if one says. It only ever names an icon.
func requestHost(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		return forwarded
	}
	return r.Host
}

// machineName is the machine's name from a host: the first label of a
// DNS name (laptop.tail1234.ts.net is "laptop"), or nothing for an IP
// address or localhost, which name no machine in particular.
func machineName(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if host == "" || net.ParseIP(host) != nil || strings.EqualFold(host, "localhost") {
		return ""
	}
	label, _, _ := strings.Cut(host, ".")
	return label
}
