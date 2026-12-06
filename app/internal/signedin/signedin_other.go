//go:build !windows

package signedin

// Current has no one to name outside Windows: there, whoever runs a
// command is whoever it is for. ok is always false.
func Current() (account Account, ok bool, err error) {
	return Account{}, false, nil
}
