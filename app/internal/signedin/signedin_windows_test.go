//go:build windows

package signedin

import (
	"strings"
	"testing"
)

// A test runs in someone's session (or in a service's, on a build
// machine, where there is no one): either way Current answers.
func TestCurrentNamesTheSessionsUser(t *testing.T) {
	account, ok, err := Current()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Skip("no one is signed in to this session")
	}
	if !strings.Contains(account.Name, `\`) || !strings.HasPrefix(account.SID, "S-1-") {
		t.Errorf("Current() = %+v, want DOMAIN\\user and a SID", account)
	}
}
