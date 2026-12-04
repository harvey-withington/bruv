package foldertemplate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// planEntry is one thing to write. The whole plan is worked out before
// anything is written, so a dry run is the same code and a bad name
// stops a run before the first byte lands.
type planEntry struct {
	sourceRel string // slash path inside the template
	outputRel string // slash path inside the generated folder, renamed
	isDir     bool
	process   bool // tokens replaced and ContentExt dropped
}

type plan struct {
	rootName string // the generated folder's name
	entries  []planEntry
	warnings []string
}

// Refusal is a run stopped by what it was asked to make (a name already
// taken, a value that is no file name), as against a failure to read or
// write. The person who asked can put it right.
type Refusal struct{ Reason string }

func (r *Refusal) Error() string { return r.Reason }

func refuse(format string, args ...any) error {
	return &Refusal{Reason: fmt.Sprintf(format, args...)}
}

// outputName checks a name a renaming produced: it must still be one
// plain name. A value is whatever was typed into a form, and one holding
// a separator or ".." would otherwise put files outside the target.
func outputName(name, source string) error {
	switch {
	case name == "":
		return refuse("output name for %q resolves to an empty name", source)
	case name == ".", strings.ContainsAny(name, `/\`), !filepath.IsLocal(name):
		return refuse("output name %q for %q is not a plain file name", name, source)
	}
	return nil
}

// buildPlan walks the template: renames each name, drops ContentExt from
// files to process, leaves out ConfigDir and symlinks (never followed),
// and refuses two outputs whose names differ only by case, which would
// merge on a filesystem that ignores it.
func buildPlan(t *Template, bindings []binding) (*plan, error) {
	rootName, err := applyToName(filepath.Base(t.dir), bindings)
	if err != nil {
		return nil, err
	}
	if err := outputName(rootName, filepath.Base(t.dir)); err != nil {
		return nil, err
	}

	p := &plan{rootName: rootName}
	outputs := map[string]string{} // lowercased output path -> as written
	renamed := map[string]string{} // source dir -> its output path

	err = filepath.WalkDir(t.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(t.dir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() && d.Name() == ConfigDir {
			return filepath.SkipDir
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			p.warnings = append(p.warnings, fmt.Sprintf("skipped symlink %q (symlinks are never followed)", filepath.ToSlash(rel)))
			return nil
		}

		name, err := applyToName(d.Name(), bindings)
		if err != nil {
			return err
		}
		process := false
		if !d.IsDir() && strings.HasSuffix(name, ContentExt) {
			name, process = strings.TrimSuffix(name, ContentExt), true
		}
		if err := outputName(name, filepath.ToSlash(rel)); err != nil {
			return err
		}

		out := name
		if parent := filepath.Dir(rel); parent != "." {
			out = renamed[parent] + "/" + name
		}
		lower := strings.ToLower(out)
		if prev, dup := outputs[lower]; dup {
			return refuse("output names collide: %q and %q are the same path where case is ignored", prev, out)
		}
		outputs[lower] = out
		if d.IsDir() {
			renamed[rel] = out
		}
		p.entries = append(p.entries, planEntry{sourceRel: filepath.ToSlash(rel), outputRel: out, isDir: d.IsDir(), process: process})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

// guardTarget refuses to generate into the template itself, which would
// copy the output into the output. Case is ignored: a wrong refusal on a
// case-sensitive disk is safer than a runaway copy.
func guardTarget(templateDir, targetParent string) error {
	src, err := filepath.Abs(templateDir)
	if err != nil {
		return err
	}
	dst, err := filepath.Abs(targetParent)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(strings.ToLower(src), strings.ToLower(dst))
	if err != nil {
		return nil // different volumes: one can't be inside the other
	}
	if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))) {
		return refuse("target %q is inside the template folder %q", targetParent, templateDir)
	}
	return nil
}
