package foldertemplate

import (
	"os"
	"path/filepath"
)

// Result is what Generate made.
type Result struct {
	// RootPath is the generated folder.
	RootPath string
	// FilesWritten counts the files made, folders not included.
	FilesWritten int
	// Warnings name what was left out (symlinks).
	Warnings []string
}

// Generate makes the template's folder under targetParent, which is
// created if missing. values are the answers by parameter name, whatever
// its case; extra is the caller's context (see resolveBindings). The
// generated folder must not exist yet, and targetParent must not be
// inside the template.
func Generate(t *Template, targetParent string, values, extra map[string]string, opts *Options) (*Result, error) {
	o := opts.withDefaults()
	if err := guardTarget(t.dir, targetParent); err != nil {
		return nil, err
	}
	bindings, err := resolveBindings(t, values, extra, o)
	if err != nil {
		return nil, err
	}
	p, err := buildPlan(t, bindings)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(targetParent, 0o755); err != nil {
		return nil, err
	}
	rootPath := filepath.Join(targetParent, p.rootName)
	if _, err := os.Lstat(rootPath); err == nil {
		return nil, refuse("%q already exists in the target folder", p.rootName)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.Mkdir(rootPath, 0o755); err != nil {
		return nil, err
	}

	res := &Result{RootPath: rootPath, Warnings: p.warnings}
	for _, e := range p.entries {
		dst := filepath.Join(rootPath, filepath.FromSlash(e.outputRel))
		if e.isDir {
			if err := os.Mkdir(dst, 0o755); err != nil {
				return nil, err
			}
			continue
		}
		var replace []binding
		if e.process {
			// Not nil even with nothing to replace: nil means a plain copy.
			replace = append([]binding{}, bindings...)
		}
		if err := writeFile(filepath.Join(t.dir, filepath.FromSlash(e.sourceRel)), dst, replace, o.ContentSizeLimit); err != nil {
			return nil, err
		}
		res.FilesWritten++
	}
	return res, nil
}
