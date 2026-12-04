// Package settings keeps what a person has chosen for BRUV itself, apart
// from any vault: the server's preferences, how it sends notifications,
// the profile, and one device's own UI preferences. Each is a JSON file in
// the data folder, in the shape and place BRUV 1.0 used, so an older data
// folder loads as it is.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"strings"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// file is one settings file holding a T. Keys in the file that T doesn't
// have are kept across a save: they belong to a feature this build
// lacks, or to another build.
type file[T any] struct {
	mu       sync.Mutex
	path     string
	defaults func() T
	// seed, when set, is a file to read T's keys from while this one
	// doesn't exist yet.
	seed string
	// first, when set, fills in a value that has no file yet.
	first func(*T)
	// tidy, when set, repairs what a hand-edited file can get wrong.
	tidy func(*T)
}

// get reads the file: the defaults, with whatever the file sets over them.
func (f *file[T]) get() (T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, _, _, err := f.read()
	return value, err
}

// getOrCreate is get, except that a file that doesn't exist yet is
// written. A failed write is not an error: the value is derived again
// next time.
func (f *file[T]) getOrCreate() (T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, others, exists, err := f.read()
	if err != nil || exists {
		return value, err
	}
	_ = f.write(value, others)
	return value, nil
}

// update reads the file, applies change and saves the result. An error
// from change leaves the file as it was.
func (f *file[T]) update(change func(*T) error) (T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, others, _, err := f.read()
	if err != nil {
		return value, err
	}
	next := value
	if err := change(&next); err != nil {
		return value, err
	}
	if f.tidy != nil {
		f.tidy(&next)
	}
	if err := f.write(next, others); err != nil {
		return value, err
	}
	return next, nil
}

// read returns the value, every key the file holds, and whether the file
// exists. A file that can't be read or parsed is an error, never
// defaults: saving over it would lose what it held.
func (f *file[T]) read() (T, map[string]json.RawMessage, bool, error) {
	value := f.defaults()
	raw, err := os.ReadFile(f.path)
	exists := err == nil
	if errors.Is(err, fs.ErrNotExist) {
		if f.seed != "" {
			// Only the value comes from the seed; its other keys stay there.
			if seeded, seedErr := os.ReadFile(f.seed); seedErr == nil {
				candidate := f.defaults()
				if json.Unmarshal(seeded, &candidate) == nil {
					value = candidate
				}
			}
		}
		if f.first != nil {
			f.first(&value)
		}
		if f.tidy != nil {
			f.tidy(&value)
		}
		return value, map[string]json.RawMessage{}, false, nil
	}
	if err != nil {
		return value, nil, false, err
	}
	keys := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &keys); err != nil {
		return f.defaults(), nil, exists, fmt.Errorf("%s isn't valid JSON: %w", f.path, err)
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return f.defaults(), nil, exists, fmt.Errorf("%s doesn't hold what BRUV expects: %w", f.path, err)
	}
	if f.tidy != nil {
		f.tidy(&value)
	}
	return value, keys, exists, nil
}

func (f *file[T]) write(value T, others map[string]json.RawMessage) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	var own map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &own); err != nil {
		return err
	}
	// T's keys come only from the value: one that is now empty and
	// omitted must not keep what the file had.
	for _, key := range jsonKeys(reflect.TypeFor[T]()) {
		delete(others, key)
	}
	maps.Copy(others, own)
	out, err := json.MarshalIndent(others, "", "  ")
	if err != nil {
		return err
	}
	// These files hold secrets (an SMTP password, importer tokens).
	return fsutil.WriteFileAtomic(f.path, append(out, '\n'), 0o600)
}

// jsonKeys is the JSON names of a flat struct's fields.
func jsonKeys(t reflect.Type) []string {
	keys := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	return keys
}

// jsonString decodes raw into s if it is a JSON string.
func jsonString(raw json.RawMessage, s *string) bool {
	return json.Unmarshal(raw, s) == nil
}

// set writes an edit's field onto the value it changes; nil leaves it.
func set[V any](field *V, value *V) {
	if value != nil {
		*field = *value
	}
}
