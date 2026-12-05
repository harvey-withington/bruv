package mcpclient

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApprovalsCoverExactlyTheCommandApproved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp_approvals.json")
	approvals := OpenApprovals(path)
	spec := ServerSpec{Name: "files", Command: "npx", Args: []string{"-y", "server"}, Enabled: true}

	if approvals.For("r1")(spec) {
		t.Fatal("a server nobody approved is approved")
	}
	if err := approvals.Approve("r1", "files", Fingerprint(spec)); err != nil {
		t.Fatal(err)
	}
	if !approvals.For("r1")(spec) {
		t.Error("the approved server is not approved")
	}
	if approvals.For("r2")(spec) {
		t.Error("an approval in one vault covers another")
	}
	changed := spec
	changed.Args = []string{"-y", "other-server"}
	if approvals.For("r1")(changed) {
		t.Error("an approval covers a command that changed since")
	}
	// Another instance reads what the first wrote.
	if !OpenApprovals(path).For("r1")(spec) {
		t.Error("the approval was not kept")
	}

	if err := approvals.Revoke("r1", "files"); err != nil {
		t.Fatal(err)
	}
	if approvals.For("r1")(spec) {
		t.Error("a revoked approval still stands")
	}
	if err := approvals.Revoke("r1", "never-there"); err != nil {
		t.Errorf("revoking nothing: %v", err)
	}
}

func TestApprovalsThatCannotBeReadApproveNothingAndAreNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp_approvals.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	approvals := OpenApprovals(path)
	spec := ServerSpec{Name: "files", Command: "npx"}
	if approvals.For("r1")(spec) {
		t.Error("an unreadable file approved a server")
	}
	if err := approvals.Approve("r1", "files", Fingerprint(spec)); err == nil {
		t.Error("an unreadable file was written over")
	}
	if data, _ := os.ReadFile(path); string(data) != "{not json" {
		t.Errorf("the file is now %q", data)
	}
}

func TestApprovalsReadTheFileVersionOneWrote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp_approvals.json")
	spec := ServerSpec{Name: "files", Command: "npx"}
	old := `{"version":1,"migrated_at":"2026-10-01T00:00:00Z","repos":{"r1":{"files":"` + Fingerprint(spec) + `"}}}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if !OpenApprovals(path).For("r1")(spec) {
		t.Error("an approval given in 1.0 does not stand")
	}
}
