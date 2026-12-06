//go:build windows

package daemon

import (
	"testing"

	"golang.org/x/sys/windows"
)

// A real service's descriptor, only read, takes the ACE and still parses:
// what an install would write is something Windows accepts.
func TestGrantControlOnARealServicesDescriptor(t *testing.T) {
	sd, err := windows.GetNamedSecurityInfo("EventLog", windows.SE_SERVICE, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Skipf("can't read a service's descriptor here: %v", err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sddl, err := grantControl(sd.String(), user.User.Sid.String())
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatalf("%s doesn't parse: %v", sddl, err)
	}
	dacl, _, err := parsed.DACL()
	if err != nil || dacl == nil {
		t.Fatalf("no DACL in %s: %v", sddl, err)
	}
	if again, _ := grantControl(parsed.String(), user.User.Sid.String()); again != parsed.String() {
		t.Errorf("Windows' own spelling of the ACE wasn't recognised:\n%s\n%s", parsed.String(), again)
	}
}
