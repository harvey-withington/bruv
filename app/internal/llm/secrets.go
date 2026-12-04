package llm

import (
	"errors"
	"log/slog"
	"sync"

	"github.com/zalando/go-keyring"
)

// SecretStore keeps API keys out of the data folder's files.
type SecretStore interface {
	// Available reports whether secrets can be kept here at all. When
	// they can't, keys stay in llm_accounts.json, readable only by the
	// user: a machine without a keychain must not lose its keys.
	Available() bool
	// Get is the secret with this name; "" when there is none.
	Get(name string) (string, error)
	Set(name, secret string) error
	// Delete forgets a secret; one that isn't there is not an error.
	Delete(name string) error
}

// The names BRUV 1.0 used, so the keys it stored are found.
const (
	keychainService   = "BRUV"
	secretNamePrefix  = "llm-account-"
	keychainProbeName = "__probe__"
)

// secretName is the name an account's API key is kept under.
func secretName(accountID string) string { return secretNamePrefix + accountID }

// OSKeychain is the operating system's keychain: Windows Credential
// Manager, macOS Keychain, or the Secret Service on Linux.
func OSKeychain() SecretStore { return &osKeychain{} }

type osKeychain struct {
	probe sync.Once
	works bool
}

// Available writes, reads and deletes a harmless entry, once: a keychain
// can be compiled in and still have no daemon behind it. It is asked
// once per run, and only once at a time: two probes racing each other
// would have one delete the entry the other is reading.
func (k *osKeychain) Available() bool {
	k.probe.Do(func() {
		if err := keyring.Set(keychainService, keychainProbeName, "probe"); err != nil {
			slog.Warn("the OS keychain can't be written; API keys stay in the data folder", "err", err)
			return
		}
		if _, err := keyring.Get(keychainService, keychainProbeName); err != nil {
			slog.Warn("the OS keychain can't be read; API keys stay in the data folder", "err", err)
			return
		}
		_ = keyring.Delete(keychainService, keychainProbeName)
		k.works = true
	})
	return k.works
}

var errNoKeychain = errors.New("the OS keychain isn't available")

func (k *osKeychain) Get(name string) (string, error) {
	if !k.Available() {
		return "", nil
	}
	secret, err := keyring.Get(keychainService, name)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	return secret, err
}

func (k *osKeychain) Set(name, secret string) error {
	if !k.Available() {
		return errNoKeychain
	}
	return keyring.Set(keychainService, name, secret)
}

func (k *osKeychain) Delete(name string) error {
	if !k.Available() {
		return nil
	}
	if err := keyring.Delete(keychainService, name); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}

// NoSecrets is a machine without a keychain: keys stay in the accounts
// file.
func NoSecrets() SecretStore { return noSecrets{} }

type noSecrets struct{}

func (noSecrets) Available() bool            { return false }
func (noSecrets) Get(string) (string, error) { return "", nil }
func (noSecrets) Set(string, string) error   { return errNoKeychain }
func (noSecrets) Delete(string) error        { return nil }

// MemorySecrets is a keychain that lasts as long as the process: what
// tests use in place of the real one.
type MemorySecrets struct {
	mu      sync.Mutex
	secrets map[string]string
	// Broken makes every Set fail, as a locked keychain does.
	Broken bool
}

func NewMemorySecrets() *MemorySecrets { return &MemorySecrets{secrets: map[string]string{}} }

func (m *MemorySecrets) Available() bool { return true }

func (m *MemorySecrets) Get(name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.secrets[name], nil
}

func (m *MemorySecrets) Set(name, secret string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Broken {
		return errors.New("the keychain is locked")
	}
	m.secrets[name] = secret
	return nil
}

func (m *MemorySecrets) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.secrets, name)
	return nil
}

// Names lists what is stored, for a test to look at.
func (m *MemorySecrets) Names() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	names := make([]string, 0, len(m.secrets))
	for name := range m.secrets {
		names = append(names, name)
	}
	return names
}
