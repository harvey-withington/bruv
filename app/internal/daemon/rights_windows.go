//go:build windows

package daemon

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func init() {
	sameSID = func(written, sid string) bool {
		a, err := windows.StringToSid(written) // takes SDDL's aliases too
		if err != nil {
			return false
		}
		b, err := windows.StringToSid(sid)
		return err == nil && a.Equals(b)
	}
}

// grantServiceControl lets the account running this install, and each
// account named (DOMAIN\user, or a SID), start, stop and restart the
// installed service without being an administrator. It returns the
// accounts as Windows names them.
func grantServiceControl(accounts []string) ([]string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("reading who is installing: %w", err)
	}
	sids := []*windows.SID{user.User.Sid}
	for _, account := range accounts {
		sid, err := windows.StringToSid(account)
		if err != nil {
			if sid, _, _, err = windows.LookupSID("", account); err != nil {
				return nil, fmt.Errorf("there is no account %q: %w", account, err)
			}
		}
		sids = append(sids, sid)
	}

	current, err := windows.GetNamedSecurityInfo(Name, windows.SE_SERVICE, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return nil, fmt.Errorf("reading who may control the service: %w", err)
	}
	before := current.String()
	sddl := before
	names := make([]string, 0, len(sids))
	for _, sid := range sids {
		if sddl, err = grantControl(sddl, sid.String()); err != nil {
			return nil, err
		}
		names = append(names, accountName(sid))
	}
	if sddl == before {
		return names, nil
	}
	updated, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, err
	}
	dacl, _, err := updated.DACL()
	if err != nil {
		return nil, err
	}
	if err := windows.SetNamedSecurityInfo(Name, windows.SE_SERVICE, windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		return nil, fmt.Errorf("letting accounts control the service: %w", err)
	}
	return names, nil
}

// accountName is DOMAIN\user for a SID, or the SID when it has no name.
func accountName(sid *windows.SID) string {
	account, domain, _, err := sid.LookupAccount("")
	if err != nil {
		return sid.String()
	}
	if domain == "" {
		return account
	}
	return domain + `\` + account
}
