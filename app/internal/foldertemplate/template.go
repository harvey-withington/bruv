// Package foldertemplate makes folders from templates. It is a port of
// the Folder Templates C# utility (MIT) and keeps its on-disk format: a
// template is an ordinary folder holding a `.ft/template.json`, which is
// never copied to the output. It imports nothing else from BRUV.
//
// What templates written by the C# app rely on:
//   - JSON keys are read whatever their case and written camelCase.
//   - A parameter with ReplaceInFileNames renames every file and folder
//     (the template's own folder too) by its Match pattern; the default
//     pattern is the literal `{name}`.
//   - Only files with the extra extension `.ft$` have their content
//     changed: `{{$param}}` (any case) is replaced for parameters with
//     ReplaceInFiles, unknown tokens stay, and the `.ft$` is dropped.
//     Every other file is copied byte for byte.
//   - A parameter with no value takes its DefaultValue, else "".
//   - A parameter with no Prompt is internal: never shown in a form.
package foldertemplate

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// ConfigDir is the folder that makes a folder a template. It is never
	// copied to the output.
	ConfigDir = ".ft"
	// ConfigFile is the descriptor inside ConfigDir.
	ConfigFile = "template.json"
	// ContentExt marks a file whose content has its tokens replaced; the
	// output's name drops it.
	ContentExt = ".ft$"
)

// ErrNotATemplate is Load's answer for a folder with no descriptor.
var ErrNotATemplate = errors.New("folder contains no " + ConfigDir + "/" + ConfigFile)

// Parameter is one thing a template asks for. The pointers tell absent
// from empty, so Save writes back what the C# app wrote.
type Parameter struct {
	Name               string  `json:"name"`
	Type               string  `json:"type"`
	Prompt             *string `json:"prompt"`
	Placeholder        *string `json:"placeholder"`
	DefaultValue       *string `json:"defaultValue"`
	Match              *string `json:"match"`
	ReplaceInFileNames bool    `json:"replaceInFileNames"`
	ReplaceInFiles     bool    `json:"replaceInFiles"`
}

// Internal reports whether the parameter is kept out of forms.
func (p Parameter) Internal() bool { return p.Prompt == nil || *p.Prompt == "" }

// Template is a template's descriptor and the folder it came from.
type Template struct {
	Name              string      `json:"name"`
	Description       string      `json:"description"`
	DefaultTargetPath string      `json:"defaultTargetPath"`
	Parameters        []Parameter `json:"parameters"`

	dir string
}

// Dir is the template's folder: the one holding ConfigDir.
func (t *Template) Dir() string { return t.dir }

// Load reads the template in dir.
func Load(dir string) (*Template, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(abs, ConfigDir, ConfigFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s: %w", dir, ErrNotATemplate)
	}
	if err != nil {
		return nil, err
	}
	t := &Template{dir: abs}
	if err := json.Unmarshal(raw, t); err != nil {
		return nil, fmt.Errorf("parse %s: %w", ConfigFile, err)
	}
	return t, nil
}

// Save writes t's descriptor into dir, making dir a template if it was
// not one already.
func Save(t *Template, dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(abs, ConfigDir), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(abs, ConfigDir, ConfigFile), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	t.dir = abs
	return nil
}
