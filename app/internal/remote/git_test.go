package remote

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// gitServer is a server over a vault whose one project has a workspace.
type gitServer struct {
	api       *app.RepoAPI
	project   string
	folder    string // the workspace's folder
	remoteURL string // what git clones
}

func newGitServer(t *testing.T) *gitServer {
	t.Helper()
	if !workspace.GitAvailable() {
		t.Skip("git is not installed")
	}
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	info, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"})
	if err != nil {
		t.Fatal(err)
	}
	api, err := svc.Repo(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	brand, _ := api.CreateBrand("Brand")
	stream, _ := api.CreateStream(brand.ID, "Stream")
	project, err := api.CreateProject(stream.ID, "Project")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.md"), []byte("from the server"), 0o644); err != nil {
		t.Fatal(err)
	}
	ws, err := api.CreateWorkspace(context.Background(), project.ID, folder)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewHandler(svc, Options{Auth: StaticToken("secret")}))
	t.Cleanup(srv.Close)
	return &gitServer{api: api, project: project.ID, folder: folder, remoteURL: srv.URL + "/repos/" + info.ID + "/workspaces/" + ws.ID + "/git"}
}

// publish publishes the workspace and waits until it is ready.
func (s *gitServer) publish(t *testing.T) {
	t.Helper()
	on := true
	if _, err := s.api.UpdateWorkspace(s.project, app.WorkspaceEdit{Published: &on}); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		state, err := s.api.GetWorkspace(s.project)
		if err != nil {
			t.Fatal(err)
		}
		switch state.Workspace.GitServe {
		case core.GitServeReady:
			return
		case core.GitServeError:
			t.Fatalf("publishing failed: %s", state.Workspace.GitServeError)
		}
	}
	t.Fatal("publishing never finished")
}

// get asks the transport for its refs, as git's first request does.
func (s *gitServer) get(t *testing.T, path, authorization string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, s.remoteURL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// gitAs runs git as a device holding token, the way BRUV's own clone
// does: the token in a header, no prompts, no stored credentials.
func gitAs(t *testing.T, token, dir string, args ...string) (string, error) {
	t.Helper()
	full := []string{
		"-c", "http.extraHeader=Authorization: Bearer " + token,
		"-c", "credential.helper=", "-c", "user.name=Laptop", "-c", "user.email=laptop@localhost", "-c", "commit.gpgsign=false",
	}
	cmd := exec.Command("git", append(full, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func TestAPublishedWorkspaceIsClonedAndPushedToOverTheConnection(t *testing.T) {
	s := newGitServer(t)
	s.publish(t)
	work := t.TempDir()

	if out, err := gitAs(t, "secret", work, "clone", s.remoteURL, "copy"); err != nil {
		t.Fatalf("clone: %v: %s", err, out)
	}
	copyDir := filepath.Join(work, "copy")
	if raw, err := os.ReadFile(filepath.Join(copyDir, "a.md")); err != nil || string(raw) != "from the server" {
		t.Fatalf("cloned a.md = %q, %v", raw, err)
	}

	// An edit on the laptop, pushed, lands in the server's folder.
	if err := os.WriteFile(filepath.Join(copyDir, "b.md"), []byte("from the laptop"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "From the laptop"}, {"push", "-q"}} {
		if out, err := gitAs(t, "secret", copyDir, args...); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if raw, err := os.ReadFile(filepath.Join(s.folder, "b.md")); err != nil || string(raw) != "from the laptop" {
		t.Errorf("the pushed file on the server = %q, %v", raw, err)
	}

	// An edit through BRUV is committed there, and a fetch brings it.
	if _, err := s.api.UpdateWorkspaceFile(context.Background(), s.project, "a.md", "edited in BRUV", ""); err != nil {
		t.Fatal(err)
	}
	if out, err := gitAs(t, "secret", copyDir, "pull", "-q", "--ff-only"); err != nil {
		t.Fatalf("pull: %v: %s", err, out)
	}
	if raw, _ := os.ReadFile(filepath.Join(copyDir, "a.md")); string(raw) != "edited in BRUV" {
		t.Errorf("after the pull a.md = %q", raw)
	}
}

func TestTheGitTransportNeedsADeviceAndAPublishedWorkspace(t *testing.T) {
	s := newGitServer(t)
	const refs = "/info/refs?service=git-upload-pack"

	// Not published: not there, even to a paired device.
	if status, _ := s.get(t, refs, "Bearer secret"); status != http.StatusNotFound {
		t.Errorf("an unpublished workspace answered %d, want 404", status)
	}
	s.publish(t)

	if status, body := s.get(t, refs, "Bearer secret"); status != http.StatusOK || !strings.HasPrefix(body, "001e# service=git-upload-pack\n0000") {
		t.Errorf("refs: %d %q", status, body)
	}
	for name, authorization := range map[string]string{"no token": "", "a wrong token": "Bearer wrong", "the token as a password": "Basic OnNlY3JldA=="} {
		if status, _ := s.get(t, refs, authorization); status != http.StatusUnauthorized {
			t.Errorf("%s: %d, want 401", name, status)
		}
	}
	if out, err := gitAs(t, "wrong", t.TempDir(), "clone", s.remoteURL, "copy"); err == nil {
		t.Errorf("a clone with a wrong token worked: %s", out)
	}

	for path, want := range map[string]int{
		"/info/refs":                            http.StatusForbidden, // the dumb protocol
		"/info/refs?service=git-upload-archive": http.StatusForbidden,
		// Nothing else of the repository is routed at all.
		"/HEAD":               http.StatusMethodNotAllowed,
		"/objects/info/packs": http.StatusMethodNotAllowed,
		"/config":             http.StatusMethodNotAllowed,
	} {
		if status, body := s.get(t, path, "Bearer secret"); status != want {
			t.Errorf("GET %s: %d %q, want %d", path, status, body, want)
		}
	}
	resp, err := http.Post(s.remoteURL+"/git-upload-archive", "application/x-git-upload-archive-request", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("POST without a token: %d", resp.StatusCode)
	}
	req, _ := http.NewRequest(http.MethodPost, s.remoteURL+"/git-upload-archive", strings.NewReader(""))
	req.Header.Set("Authorization", "Bearer secret")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("POST to a service that isn't served: %d, want 404", resp.StatusCode)
	}
}
