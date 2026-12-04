package llm

import (
	"log/slog"
	"net/url"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// account is a provider account as llm_accounts.json holds it. APIKey is
// set only when the key couldn't be given to the keychain; it never
// leaves this package.
type account struct {
	ID       string       `json:"id"`
	Label    string       `json:"label"`
	Provider ProviderKind `json:"provider"`
	// Model is the account's one model, from before there was a registry;
	// read when the registry is first built, and kept for an older build.
	Model   string `json:"model,omitempty"`
	APIKey  string `json:"api_key,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
	// IsDefault marked the account to use before routing chose; exactly
	// one account carries it, as older builds expect.
	IsDefault bool `json:"is_default"`
}

// KeyStorage says where an account's API key is kept.
type KeyStorage string

const (
	KeyNone       KeyStorage = ""         // the account has no key
	KeyInKeychain KeyStorage = "keychain" // the OS keychain
	KeyInFile     KeyStorage = "file"     // llm_accounts.json: this machine has no usable keychain
)

// LLMAccount is a provider account as a client sees it. The API key is
// never among it: HasKey says there is one, KeyHint is its last few
// characters, to tell one key from another.
type LLMAccount struct {
	ID       string       `json:"id"`
	Label    string       `json:"label"`
	Provider ProviderKind `json:"provider"`
	// BaseURL is the address when it isn't the provider's usual one.
	BaseURL    string     `json:"base_url"`
	HasKey     bool       `json:"has_key"`
	KeyHint    string     `json:"key_hint"`
	KeyStorage KeyStorage `json:"key_storage"`
}

// LLMAccountDraft is a provider account to add.
type LLMAccountDraft struct {
	// Label names the account; empty, it is named after its provider.
	Label    string       `json:"label,omitempty"`
	Provider ProviderKind `json:"provider"`
	BaseURL  string       `json:"base_url,omitempty"`
	APIKey   string       `json:"api_key,omitempty"`
}

// LLMAccountEdit changes a provider account. Nil fields are left alone.
// An APIKey of "" forgets the key. Changing the address without sending
// a key also forgets the key: a key is only ever sent where the person
// who typed it meant it to go.
type LLMAccountEdit struct {
	Label   *string `json:"label,omitempty"`
	BaseURL *string `json:"base_url,omitempty"`
	APIKey  *string `json:"api_key,omitempty"`
}

// Accounts lists the provider accounts, in order of preference.
func (s *Service) Accounts() ([]LLMAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records()
	if err != nil {
		return nil, err
	}
	out := make([]LLMAccount, 0, len(records))
	for _, record := range records {
		out = append(out, s.view(record))
	}
	return out, nil
}

// CreateAccount adds a provider account, last in the order.
func (s *Service) CreateAccount(draft LLMAccountDraft) (LLMAccount, error) {
	if !ValidProvider(draft.Provider) {
		return LLMAccount{}, core.Errorf(core.ErrInvalid, "%q is not a provider BRUV knows", draft.Provider)
	}
	baseURL, err := cleanBaseURL(draft.Provider, draft.BaseURL)
	if err != nil {
		return LLMAccount{}, err
	}
	record := account{ID: newID(), Label: cleanLabel(draft.Label), Provider: draft.Provider, BaseURL: baseURL}
	if record.Label == "" {
		record.Label = providerLabel(draft.Provider)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records()
	if err != nil {
		return LLMAccount{}, err
	}
	if key := strings.TrimSpace(draft.APIKey); key != "" {
		s.storeKey(&record, key)
	}
	if err := s.writeRecords(append(records, record)); err != nil {
		s.forgetKey(record.ID)
		return LLMAccount{}, err
	}
	return s.view(record), nil
}

// UpdateAccount changes a provider account.
func (s *Service) UpdateAccount(id string, edit LLMAccountEdit) (LLMAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records()
	if err != nil {
		return LLMAccount{}, err
	}
	i := slices.IndexFunc(records, func(a account) bool { return a.ID == id })
	if i < 0 {
		return LLMAccount{}, noAccount(id)
	}
	record := &records[i]

	if edit.Label != nil {
		if record.Label = cleanLabel(*edit.Label); record.Label == "" {
			return LLMAccount{}, core.Errorf(core.ErrInvalid, "a provider needs a name")
		}
	}
	forget := false
	if edit.BaseURL != nil {
		baseURL, err := cleanBaseURL(record.Provider, *edit.BaseURL)
		if err != nil {
			return LLMAccount{}, err
		}
		forget = baseURL != record.BaseURL && edit.APIKey == nil
		record.BaseURL = baseURL
	}
	switch {
	case edit.APIKey != nil && strings.TrimSpace(*edit.APIKey) != "":
		s.storeKey(record, strings.TrimSpace(*edit.APIKey))
	case edit.APIKey != nil || forget:
		record.APIKey = ""
		s.forgetKey(record.ID)
	}
	if err := s.writeRecords(records); err != nil {
		return LLMAccount{}, err
	}
	return s.view(*record), nil
}

// DeleteAccount removes a provider account, its key, and the models set
// up on it. A task or rule that named one of those models keeps naming
// it: the turn it would have served says the model is gone.
func (s *Service) DeleteAccount(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(records, func(a account) bool { return a.ID == id })
	if i < 0 {
		return noAccount(id)
	}
	if err := s.writeRecords(slices.Delete(records, i, i+1)); err != nil {
		return err
	}
	s.forgetKey(id)

	var routing LLMRouting
	if exists, err := readJSON(s.routingPath, &routing); err != nil || !exists {
		return err
	}
	kept := slices.DeleteFunc(slices.Clone(routing.Models), func(m LLMModel) bool { return m.AccountID == id })
	if len(kept) == len(routing.Models) {
		return nil
	}
	routing.Models = kept
	routing.normalize()
	return writeJSON(s.routingPath, routing)
}

// ReorderAccounts sets the order of preference: when nothing else
// chooses, the first account's models are tried first.
func (s *Service) ReorderAccounts(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records()
	if err != nil {
		return err
	}
	if len(ids) != len(records) {
		return core.Errorf(core.ErrInvalid, "the new order names %d providers; there are %d", len(ids), len(records))
	}
	ordered := make([]account, 0, len(records))
	for _, id := range ids {
		i := slices.IndexFunc(records, func(a account) bool { return a.ID == id })
		if i < 0 || slices.ContainsFunc(ordered, func(a account) bool { return a.ID == id }) {
			return core.Errorf(core.ErrInvalid, "the new order names %q, which isn't there (or names it twice)", id)
		}
		ordered = append(ordered, records[i])
	}
	return s.writeRecords(ordered)
}

func noAccount(id string) error {
	return core.Errorf(core.ErrNotFound, "no provider with id %q", id)
}

// records reads the accounts file. Two things an older data folder needs
// happen on the way: a folder from before accounts gets one made from
// its single provider, and keys left in the file move to the keychain
// when there is one. The caller holds mu.
func (s *Service) records() ([]account, error) {
	records := []account{}
	exists, err := readJSON(s.accountsPath, &records)
	if err != nil {
		return nil, err
	}
	if records == nil {
		records = []account{}
	}
	if !exists {
		return s.recordsFromLegacy()
	}
	if s.keysMoved || !s.secrets.Available() {
		return records, nil
	}
	s.keysMoved = true
	moved := false
	for i := range records {
		if key := records[i].APIKey; key != "" {
			s.storeKey(&records[i], key)
			moved = moved || records[i].APIKey == ""
		}
	}
	if moved {
		if err := s.writeRecords(records); err != nil {
			return nil, err
		}
	}
	return records, nil
}

// recordsFromLegacy makes the first account out of the provider an old
// llm_config.json names, and takes the provider (and its key) out of
// that file. With no such provider there are no accounts, and nothing is
// written.
func (s *Service) recordsFromLegacy() ([]account, error) {
	legacy, err := s.legacy()
	if err != nil || !ValidProvider(legacy.Provider) {
		return []account{}, err
	}
	record := account{
		ID:        newID(),
		Label:     providerLabel(legacy.Provider),
		Provider:  legacy.Provider,
		Model:     legacy.Model,
		BaseURL:   strings.TrimRight(strings.TrimSpace(legacy.BaseURL), "/"),
		IsDefault: true,
	}
	if legacy.APIKey != "" {
		s.storeKey(&record, legacy.APIKey)
	}
	records := []account{record}
	if err := s.writeRecords(records); err != nil {
		return nil, err
	}
	if err := deleteKeys(s.configPath, "provider", "model", "api_key", "base_url"); err != nil {
		slog.Warn("couldn't take the old provider out of llm_config.json", "err", err)
	}
	return records, nil
}

// writeRecords saves the accounts, with exactly one marked default.
func (s *Service) writeRecords(records []account) error {
	marked := false
	for i := range records {
		records[i].IsDefault = records[i].IsDefault && !marked
		marked = marked || records[i].IsDefault
	}
	if !marked && len(records) > 0 {
		records[0].IsDefault = true
	}
	return writeJSON(s.accountsPath, records)
}

// storeKey keeps an account's API key: in the keychain when it will take
// it, and otherwise in the record, so that the account still works.
func (s *Service) storeKey(record *account, key string) {
	if err := s.secrets.Set(secretName(record.ID), key); err != nil {
		record.APIKey = key
		return
	}
	record.APIKey = ""
}

func (s *Service) forgetKey(accountID string) {
	if err := s.secrets.Delete(secretName(accountID)); err != nil {
		slog.Warn("couldn't delete an API key from the keychain", "account", accountID, "err", err)
	}
}

// key is an account's API key and where it was found. The file wins: a
// key is only there when the keychain refused it.
func (s *Service) key(record account) (string, KeyStorage) {
	if record.APIKey != "" {
		return record.APIKey, KeyInFile
	}
	if record.ID == "" {
		return "", KeyNone
	}
	key, err := s.secrets.Get(secretName(record.ID))
	if err != nil {
		slog.Warn("couldn't read an API key from the keychain", "account", record.ID, "err", err)
	}
	if key == "" {
		return "", KeyNone
	}
	return key, KeyInKeychain
}

func (s *Service) view(record account) LLMAccount {
	key, storage := s.key(record)
	return LLMAccount{
		ID:         record.ID,
		Label:      record.Label,
		Provider:   record.Provider,
		BaseURL:    record.BaseURL,
		HasKey:     key != "",
		KeyHint:    keyHint(key),
		KeyStorage: storage,
	}
}

// keyHint is the end of a key long enough that its end gives little of
// it away.
func keyHint(key string) string {
	const shown, shortest = 4, 16
	if len(key) < shortest {
		return ""
	}
	return key[len(key)-shown:]
}

func cleanLabel(label string) string {
	return strings.Join(strings.Fields(label), " ")
}

// cleanBaseURL is an account's address as it is stored: empty for the
// provider's usual one, otherwise an http or https address without a
// trailing slash.
func cleanBaseURL(kind ProviderKind, raw string) (string, error) {
	address := strings.TrimRight(strings.TrimSpace(raw), "/")
	if address == "" {
		if defaultBaseURL(kind) == "" {
			return "", core.Errorf(core.ErrInvalid, "an %s provider needs an address", providerLabel(kind))
		}
		return "", nil
	}
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", core.Errorf(core.ErrInvalid, "a provider's address starts with http:// or https://")
	}
	return address, nil
}
