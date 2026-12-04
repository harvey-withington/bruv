package llm

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// readJSON reads the file at path into out and reports whether the file
// exists. A file that can't be read or parsed is an error, never an
// empty value: saving over it would lose what it held.
func readJSON(path string, out any) (bool, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return true, fmt.Errorf("%s doesn't hold what BRUV expects: %w", path, err)
	}
	return true, nil
}

// writeJSON saves value at path, readable only by the user: these files
// can hold API keys.
func writeJSON(path string, value any) error {
	out, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, append(out, 10), 0o600)
}

// writeKeys saves value's fields into the JSON object at path, keeping
// every key there that value doesn't have: they belong to a feature this
// build lacks, or to another build.
func writeKeys(path string, value any) error {
	keys := map[string]json.RawMessage{}
	if _, err := readJSON(path, &keys); err != nil {
		return err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(encoded, &keys); err != nil {
		return err
	}
	return writeJSON(path, keys)
}

// deleteKeys removes keys from the JSON object at path, if it is there.
func deleteKeys(path string, names ...string) error {
	keys := map[string]json.RawMessage{}
	exists, err := readJSON(path, &keys)
	if err != nil || !exists {
		return err
	}
	for _, name := range names {
		delete(keys, name)
	}
	return writeJSON(path, keys)
}
