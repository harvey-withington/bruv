package foldertemplate

// PreviewEntry is one thing a run would make.
type PreviewEntry struct {
	// SourcePath is the slash path inside the template; "" is the
	// template's own folder.
	SourcePath string
	// OutputPath is the slash path under the target, renamed.
	OutputPath string
	IsDir      bool
	// Processed is true for a file whose tokens would be replaced.
	Processed bool
}

// Preview is Generate without the writing: the tree a run would make and
// its warnings, and the same errors (a bad pattern, a timeout, a
// collision) a run would stop on.
func Preview(t *Template, values, extra map[string]string, opts *Options) ([]PreviewEntry, []string, error) {
	bindings, err := resolveBindings(t, values, extra, opts.withDefaults())
	if err != nil {
		return nil, nil, err
	}
	p, err := buildPlan(t, bindings)
	if err != nil {
		return nil, nil, err
	}
	out := make([]PreviewEntry, 0, len(p.entries)+1)
	out = append(out, PreviewEntry{OutputPath: p.rootName, IsDir: true})
	for _, e := range p.entries {
		out = append(out, PreviewEntry{
			SourcePath: e.sourceRel,
			OutputPath: p.rootName + "/" + e.outputRel,
			IsDir:      e.isDir,
			Processed:  e.process,
		})
	}
	return out, p.warnings, nil
}
