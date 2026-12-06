// Package signedin says who is signed in at this computer's screen: the
// user of the session this process runs in. That is not always the
// account the process runs as: an installer elevated with another
// administrator's password runs as that administrator, while the person
// it installs for is the one signed in.
package signedin

// Account is a user as Windows knows them.
type Account struct {
	// Name is DOMAIN\user.
	Name string
	// SID is the account's security identifier, as text (S-1-5-21-…).
	SID string
}
