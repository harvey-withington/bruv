package daemon

import (
	"fmt"
	"regexp"
	"strings"
)

// Who may start and stop the service. Installing needs an administrator,
// but starting, stopping and restarting the service afterwards (from the
// tray, say) should not: the install gives the account that ran it, and
// any other it is told to, the right to control this one service and no
// other. The rights are written into the service's own security
// descriptor, which updating the service in place leaves alone, so they
// last until the service is removed.

// controlRights are the access rights given, as SDDL letters:
//
//	CC  SERVICE_QUERY_CONFIG
//	LC  SERVICE_QUERY_STATUS
//	RP  SERVICE_START
//	WP  SERVICE_STOP
//	LO  SERVICE_INTERROGATE
//	RC  READ_CONTROL
//
// A restart is a stop and a start.
const controlRights = "CCLCRPWPLORC"

// sidPattern is a SID as SDDL writes one in full.
var sidPattern = regexp.MustCompile(`^S-1-\d+(-\d+)+$`)

// grantControl is a service's security descriptor (SDDL) with an ACE
// added to its DACL letting sid control the service. The rest of the
// descriptor is kept as it was; a SID that already has every one of the
// rights gets nothing added.
func grantControl(sddl, sid string) (string, error) {
	if !sidPattern.MatchString(sid) {
		return "", fmt.Errorf("%q isn't a SID", sid)
	}
	start, end, err := daclSpan(sddl)
	if err != nil {
		return "", err
	}
	for _, ace := range aces(sddl[start:end]) {
		if allowsAll(ace, sid, controlRights) {
			return sddl, nil
		}
	}
	return sddl[:end] + "(A;;" + controlRights + ";;;" + sid + ")" + sddl[end:], nil
}

// daclSpan is where the DACL's text is in a descriptor: from just after
// "D:" to the start of the next part ("S:", say) or the end.
func daclSpan(sddl string) (start, end int, err error) {
	start = -1
	depth := 0
	for i := 0; i < len(sddl); i++ {
		switch c := sddl[i]; {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case depth == 0 && i+1 < len(sddl) && sddl[i+1] == ':' && strings.IndexByte("OGDS", c) >= 0:
			if start >= 0 {
				return start, i, nil
			}
			if c == 'D' {
				start = i + 2
			}
			i++
		}
	}
	if start < 0 {
		return 0, 0, fmt.Errorf("the service's security descriptor has no DACL: %q", sddl)
	}
	return start, len(sddl), nil
}

// aces are the ACEs in a DACL's text, without their parentheses.
func aces(dacl string) []string {
	var out []string
	for {
		open := strings.IndexByte(dacl, '(')
		if open < 0 {
			return out
		}
		closing := strings.IndexByte(dacl[open:], ')')
		if closing < 0 {
			return out
		}
		out = append(out, dacl[open+1:open+closing])
		dacl = dacl[open+closing+1:]
	}
}

// sameSID says whether the account an ACE names, as the descriptor
// writes it, is sid. Windows writes some accounts by alias (the built-in
// Administrator, S-1-5-21-…-500, is "LA"), so on Windows it asks Windows;
// elsewhere, and in tests, the spelling has to match.
var sameSID = func(written, sid string) bool { return strings.EqualFold(written, sid) }

// allowsAll says whether an ACE allows sid every right in rights (SDDL
// letters, two to a right).
func allowsAll(ace, sid, rights string) bool {
	fields := strings.Split(ace, ";")
	if len(fields) < 6 || fields[0] != "A" || !sameSID(fields[5], sid) {
		return false
	}
	have := map[string]bool{}
	for i := 0; i+2 <= len(fields[2]); i += 2 {
		have[fields[2][i:i+2]] = true
	}
	for i := 0; i+2 <= len(rights); i += 2 {
		if !have[rights[i:i+2]] {
			return false
		}
	}
	return true
}
