package notify

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

func TestParseChannels(t *testing.T) {
	for list, want := range map[string]string{
		"":                       "[in-app]",
		"in-app":                 "[in-app]",
		"system":                 "[in-app system]",
		"in-app,system":          "[in-app system]",
		" email , webhook ,":     "[in-app email webhook]",
		"carrier-pigeon,system":  "[in-app system]",
		"system,in-app,in-app":   "[in-app system]",
		"in-app,system,email,":   "[in-app system email]",
		"webhook,email,system":   "[in-app webhook email system]",
		"In-App,SYSTEM":          "[in-app]",
		"in-app,system,webhook ": "[in-app system webhook]",
	} {
		if got := fmt.Sprint(ParseChannels(list)); got != want {
			t.Errorf("ParseChannels(%q) = %s, want %s", list, got, want)
		}
	}
	if got := fmt.Sprint(UnknownChannels("in-app, pigeon ,system,,sms")); got != "[pigeon sms]" {
		t.Errorf("UnknownChannels = %s", got)
	}
	if got := UnknownChannels("in-app,system,email,webhook"); got != nil {
		t.Errorf("UnknownChannels of the four = %v", got)
	}
}

type arrival struct {
	n      Notification
	unread int
}

// harness is a dispatcher with everything it touches recorded.
type harness struct {
	*Dispatcher
	store    *Store
	mu       sync.Mutex
	arrivals []arrival
	toasts   []string
	config   settings.NotifyConfig
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	store, _ := newStore(t)
	h := &harness{store: store}
	h.Dispatcher = NewDispatcher(Options{
		Store: store,
		Config: func() (settings.NotifyConfig, error) {
			h.mu.Lock()
			defer h.mu.Unlock()
			return h.config, nil
		},
		Arrived: func(n Notification, unread int) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.arrivals = append(h.arrivals, arrival{n, unread})
		},
		System: func(title, body string) error {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.toasts = append(h.toasts, title+" | "+body)
			return nil
		},
		Now: func() time.Time { return time.Date(2026, 5, 1, 12, 0, 0, 0, time.FixedZone("x", 3600)) },
	})
	t.Cleanup(h.Close)
	return h
}

func TestSendKeepsTheNotificationAndAnnouncesIt(t *testing.T) {
	h := newHarness(t)
	sent := h.Send(Request{Title: "Due now: Ship", Body: "This card is due now.", Source: "due_date", RepoID: "r1", CardID: "c1", CardTitle: "Ship", Channels: []Channel{ChannelInApp}})
	if len(sent.ID) != 8 || sent.Read {
		t.Errorf("sent = %+v", sent)
	}
	if want := time.Date(2026, 5, 1, 11, 0, 0, 0, time.UTC); !sent.CreatedAt.Equal(want) || sent.CreatedAt.Location() != time.UTC {
		t.Errorf("created_at = %v, want %v in UTC", sent.CreatedAt, want)
	}
	h.Send(Request{Title: "second"})

	list := must(h.store.List())(t)
	if len(list) != 2 || list[1].ID != sent.ID || list[1].RepoID != "r1" || list[1].CardTitle != "Ship" || list[1].Source != "due_date" {
		t.Fatalf("history = %+v", list)
	}
	if len(h.arrivals) != 2 || h.arrivals[0].n.ID != sent.ID || h.arrivals[0].unread != 1 || h.arrivals[1].unread != 2 {
		t.Errorf("arrivals = %+v", h.arrivals)
	}
	h.Wait()
	if len(h.toasts) != 0 {
		t.Errorf("the OS was told though no one asked: %v", h.toasts)
	}
}

func TestSendShowsASystemNotificationWhenAsked(t *testing.T) {
	h := newHarness(t)
	h.Send(Request{Title: "Alarm: Tea", Body: "An alarm on this card has fired.", Channels: ParseChannels("system")})
	h.Wait()
	if len(h.toasts) != 1 || h.toasts[0] != "Alarm: Tea | An alarm on this card has fired." {
		t.Errorf("toasts = %v", h.toasts)
	}
}

// A host with no way to show OS notifications still gets the rest.
func TestSendWithoutASystemHook(t *testing.T) {
	store, _ := newStore(t)
	d := NewDispatcher(Options{Store: store, Config: func() (settings.NotifyConfig, error) { return settings.NotifyConfig{}, nil }})
	defer d.Close()
	d.Send(Request{Title: "x", Channels: ParseChannels("system,email,webhook")})
	d.Wait()
	if list := must(store.List())(t); len(list) != 1 {
		t.Errorf("history = %+v", list)
	}
}

func TestSendPostsToTheWebhook(t *testing.T) {
	type call struct {
		auth, contentType string
		body              map[string]any
	}
	calls := make(chan call, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls <- call{r.Header.Get("Authorization"), r.Header.Get("Content-Type"), body}
	}))
	defer server.Close()

	h := newHarness(t)
	h.config = settings.NotifyConfig{WebhookURL: server.URL, WebhookAuthHeader: "Bearer t0ken"}
	h.Send(Request{Title: "Overdue: Ship", Body: "late", Source: "due_date", RepoID: "r1", CardID: "c1", CardTitle: "Ship", Channels: ParseChannels("webhook")})
	h.Wait()

	select {
	case got := <-calls:
		if got.auth != "Bearer t0ken" || got.contentType != "application/json" {
			t.Errorf("headers = %q, %q", got.auth, got.contentType)
		}
		want := map[string]any{"title": "Overdue: Ship", "body": "late", "source": "due_date", "repo_id": "r1", "card_id": "c1", "card_title": "Ship", "timestamp": "2026-05-01T11:00:00Z"}
		for key, value := range want {
			if got.body[key] != value {
				t.Errorf("payload %s = %v, want %v", key, got.body[key], value)
			}
		}
	default:
		t.Fatal("the webhook was never called")
	}
}

func TestAWebhookThatRefusesIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer server.Close()
	err := sendWebhook(t.Context(), settings.NotifyConfig{WebhookURL: server.URL}, Notification{Title: "x"})
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("err = %v, want one naming the 403", err)
	}
	if err := sendWebhook(t.Context(), settings.NotifyConfig{}, Notification{Title: "x"}); err != nil {
		t.Errorf("no webhook configured: err = %v, want nothing to do", err)
	}
}

// Close doesn't wait out a webhook that never answers.
func TestCloseAbandonsASlowDelivery(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)

	h := newHarness(t)
	h.config = settings.NotifyConfig{WebhookURL: server.URL}
	h.Send(Request{Title: "x", Channels: ParseChannels("webhook")})

	closed := make(chan struct{})
	go func() { h.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close waited for a delivery that will never finish")
	}
	// After Close the history still takes notifications; nothing else does.
	h.Send(Request{Title: "late", Channels: ParseChannels("system")})
	h.Wait()
	if len(h.toasts) != 0 {
		t.Errorf("a delivery started after Close: %v", h.toasts)
	}
	if list := must(h.store.List())(t); len(list) != 2 {
		t.Errorf("history = %d entries, want 2", len(list))
	}
}

// smtpServer is just enough SMTP to take one message, without TLS or
// sign-in.
func smtpServer(t *testing.T) (host string, port int, mail <-chan string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	got := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		in := bufio.NewReader(conn)
		say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
		say("220 test ESMTP")
		var transcript strings.Builder
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				return
			}
			transcript.WriteString(line)
			switch verb := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(verb, "EHLO"):
				say("250 test")
			case strings.HasPrefix(verb, "DATA"):
				say("354 go on")
				for {
					data, err := in.ReadString('\n')
					if err != nil {
						return
					}
					if data == ".\r\n" {
						break
					}
					transcript.WriteString(data)
				}
				say("250 taken")
			case strings.HasPrefix(verb, "QUIT"):
				say("221 bye")
				got <- transcript.String()
				return
			default:
				say("250 ok")
			}
		}
	}()
	addr := listener.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port, got
}

func TestSendEmailsTheNotification(t *testing.T) {
	host, port, mail := smtpServer(t)
	h := newHarness(t)
	h.config = settings.NotifyConfig{SMTPHost: host, SMTPPort: port, SMTPFromAddr: "bruv@example.com", SMTPToAddr: "me@example.com"}
	h.Send(Request{Title: "Due in 1 hour: Ship", Body: "This card is due in 1 hour.", Channels: ParseChannels("email")})
	h.Wait()
	select {
	case got := <-mail:
		for _, want := range []string{
			"MAIL FROM:<bruv@example.com>", "RCPT TO:<me@example.com>",
			"From: bruv@example.com\r\n", "To: me@example.com\r\n", "Subject: Due in 1 hour: Ship\r\n",
			"Content-Type: text/plain; charset=UTF-8\r\n\r\nThis card is due in 1 hour.\r\n",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("the conversation lacks %q:\n%s", want, got)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no mail arrived")
	}
}

func TestEmailNeedsAHostAndARecipient(t *testing.T) {
	for _, cfg := range []settings.NotifyConfig{{}, {SMTPHost: "127.0.0.1", SMTPPort: 1}, {SMTPToAddr: "me@example.com"}} {
		if err := sendEmail(t.Context(), cfg, Notification{Title: "x"}); err != nil {
			t.Errorf("%+v: err = %v, want nothing to do", cfg, err)
		}
	}
	// Configured but unreachable is an error, promptly.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	cfg := settings.NotifyConfig{SMTPHost: "127.0.0.1", SMTPPort: port, SMTPToAddr: "me@example.com"}
	if err := sendEmail(t.Context(), cfg, Notification{Title: "x"}); err == nil || !strings.Contains(err.Error(), strconv.Itoa(port)) {
		t.Errorf("err = %v, want one naming the address", err)
	}
}

// A card's title becomes the subject. It must not be able to add headers
// of its own, and may hold any characters.
func TestEmailSubjectCannotAddHeaders(t *testing.T) {
	n := Notification{Title: "Due now: Ship\r\nBcc: everyone@example.com", Body: "one\ntwo", CreatedAt: time.Date(2026, 5, 1, 11, 0, 0, 0, time.UTC)}
	msg := string(emailMessage("a@example.com\r\nX-Evil: 1", "b@example.com", n))
	head, body, _ := strings.Cut(msg, "\r\n\r\n")
	lines := strings.Split(head, "\r\n")
	if len(lines) != 6 {
		t.Fatalf("headers = %q, want exactly six", lines)
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "Bcc:") || strings.HasPrefix(line, "X-Evil:") {
			t.Errorf("an injected header got through: %q", line)
		}
	}
	if lines[2] != "Subject: Due now: Ship  Bcc: everyone@example.com" {
		t.Errorf("subject line = %q", lines[2])
	}
	if lines[3] != "Date: Fri, 01 May 2026 11:00:00 +0000" {
		t.Errorf("date line = %q", lines[3])
	}
	if body != "one\r\ntwo\r\n" {
		t.Errorf("body = %q", body)
	}

	accented := string(emailMessage("a@example.com", "b@example.com", Notification{Title: "Überfällig: Café"}))
	if !strings.Contains(accented, "Subject: =?utf-8?q?=C3=9Cberf=C3=A4llig:_Caf=C3=A9?=\r\n") {
		t.Errorf("a non-ASCII subject wasn't encoded:\n%s", accented)
	}
}
