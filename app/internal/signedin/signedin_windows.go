//go:build windows

package signedin

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// What WTSQuerySessionInformation is asked for (WTS_INFO_CLASS).
const (
	wtsUserName   = 5
	wtsDomainName = 7
)

// currentServer is WTS_CURRENT_SERVER_HANDLE: this computer.
const currentServer = uintptr(0)

var (
	wtsapi               = windows.NewLazySystemDLL("wtsapi32.dll")
	procQuerySessionInfo = wtsapi.NewProc("WTSQuerySessionInformationW")
	procWTSFreeMemory    = wtsapi.NewProc("WTSFreeMemory")
)

// Current is the user signed in to the session this process runs in.
// ok is false where there is none: a service's session, or the updater
// running as SYSTEM.
func Current() (account Account, ok bool, err error) {
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		return Account{}, false, err
	}
	if session == 0 {
		return Account{}, false, nil
	}
	user, err := sessionText(session, wtsUserName)
	if err != nil {
		return Account{}, false, err
	}
	if user == "" {
		return Account{}, false, nil
	}
	domain, err := sessionText(session, wtsDomainName)
	if err != nil {
		return Account{}, false, err
	}
	name := user
	if domain != "" {
		name = domain + `\` + user
	}
	sid, _, _, err := windows.LookupSID("", name)
	if err != nil {
		return Account{}, false, fmt.Errorf("looking up %s: %w", name, err)
	}
	return Account{Name: name, SID: sid.String()}, true, nil
}

// sessionText is one piece of text Windows keeps about a session.
func sessionText(session uint32, class uint32) (string, error) {
	var buffer *uint16
	var size uint32
	ok, _, err := procQuerySessionInfo.Call(currentServer, uintptr(session), uintptr(class), uintptr(unsafe.Pointer(&buffer)), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return "", fmt.Errorf("asking Windows who is signed in: %w", err)
	}
	defer procWTSFreeMemory.Call(uintptr(unsafe.Pointer(buffer)))
	return windows.UTF16PtrToString(buffer), nil
}
