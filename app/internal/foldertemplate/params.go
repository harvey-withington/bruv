package foldertemplate

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

// Options tune generation; nil is the defaults.
type Options struct {
	// MatchTimeout bounds one evaluation of a Match pattern (.NET syntax,
	// which backtracks). Default 2s.
	MatchTimeout time.Duration
	// ContentSizeLimit is the largest `.ft$` file processed. Default 10 MB.
	ContentSizeLimit int64
}

func (o *Options) withDefaults() Options {
	out := Options{MatchTimeout: 2 * time.Second, ContentSizeLimit: 10 << 20}
	if o != nil {
		if o.MatchTimeout > 0 {
			out.MatchTimeout = o.MatchTimeout
		}
		if o.ContentSizeLimit > 0 {
			out.ContentSizeLimit = o.ContentSizeLimit
		}
	}
	return out
}

// effectiveMatch is the pattern a parameter renames by: its own, or the
// literal `{name}`.
func effectiveMatch(p Parameter) string {
	if p.Match != nil && *p.Match != "" {
		return *p.Match
	}
	return `\{` + regexp.QuoteMeta(p.Name) + `\}`
}

// binding is a parameter with the value it resolved to.
type binding struct {
	param Parameter
	value string

	nameRe    *regexp2.Regexp // nil unless ReplaceInFileNames
	contentRe *regexp.Regexp  // nil unless ReplaceInFiles
}

// lookup finds name in m, exactly or else whatever its case.
func lookup(m map[string]string, name string) (string, bool) {
	if v, ok := m[name]; ok {
		return v, true
	}
	for k, v := range m {
		if strings.EqualFold(k, name) {
			return v, true
		}
	}
	return "", false
}

// resolveBindings gives every declared parameter its value, then adds the
// caller's extras (context such as a project's name) as if each were
// declared with the default pattern and both kinds of replacement. A
// declared parameter wins over an extra of the same name.
func resolveBindings(t *Template, values, extra map[string]string, opts Options) ([]binding, error) {
	declared := map[string]bool{}
	var out []binding
	for _, p := range t.Parameters {
		declared[strings.ToLower(p.Name)] = true
		v, ok := lookup(values, p.Name)
		if !ok && p.DefaultValue != nil {
			v = *p.DefaultValue
		}
		b, err := newBinding(p, v, opts)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	for name, v := range extra {
		if declared[strings.ToLower(name)] {
			continue
		}
		// Extras' patterns are literals that can't overlap, so the order
		// the map gives them in changes nothing.
		b, err := newBinding(Parameter{Name: name, Type: "text", ReplaceInFileNames: true, ReplaceInFiles: true}, v, opts)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

func newBinding(p Parameter, value string, opts Options) (binding, error) {
	b := binding{param: p, value: value}
	if p.ReplaceInFileNames {
		re, err := regexp2.Compile(effectiveMatch(p), regexp2.None)
		if err != nil {
			return b, &ValidationError{Param: p.Name, Err: fmt.Errorf("invalid match pattern: %w", err)}
		}
		re.MatchTimeout = opts.MatchTimeout
		b.nameRe = re
	}
	if p.ReplaceInFiles {
		b.contentRe = regexp.MustCompile(`(?i)\{\{\$` + regexp.QuoteMeta(p.Name) + `\}\}`)
	}
	return b, nil
}

// applyToName runs every renaming parameter over one name, in order.
func applyToName(name string, bindings []binding) (string, error) {
	for _, b := range bindings {
		if b.nameRe == nil {
			continue
		}
		// The value is a .NET replacement pattern, as in the C# app: a
		// renaming rule may use "$1" for what its Match captured.
		replaced, err := b.nameRe.Replace(name, b.value, -1, -1)
		if err != nil {
			return "", &ValidationError{Param: b.param.Name, Err: fmt.Errorf("match timed out or failed on %q: %w", name, err)}
		}
		name = replaced
	}
	return name, nil
}

// applyToContent replaces the `{{$param}}` tokens in one line.
func applyToContent(line string, bindings []binding) string {
	for _, b := range bindings {
		if b.contentRe != nil {
			line = b.contentRe.ReplaceAllLiteralString(line, b.value)
		}
	}
	return line
}

// ValidationError is a fault in how a template was written (a bad Match
// pattern, say), as against a failure to read or write.
type ValidationError struct {
	Param string
	Err   error
}

func (e *ValidationError) Error() string { return fmt.Sprintf("parameter %q: %v", e.Param, e.Err) }

func (e *ValidationError) Unwrap() error { return e.Err }

// Validate checks the descriptor: names unique whatever their case, and
// Match patterns that compile. One error per fault.
//
// A parameter with no name is allowed when it has a Match: the C# app
// uses those as plain renaming rules (dropping a "_Template - " prefix
// from the root folder, say).
func (t *Template) Validate() []error {
	var errs []error
	seen := map[string]bool{}
	for _, p := range t.Parameters {
		if p.Name == "" {
			if p.Match == nil || *p.Match == "" {
				errs = append(errs, &ValidationError{Err: fmt.Errorf("anonymous parameter needs a match pattern")})
				continue
			}
		} else {
			lower := strings.ToLower(p.Name)
			if seen[lower] {
				errs = append(errs, &ValidationError{Param: p.Name, Err: fmt.Errorf("duplicate parameter name")})
			}
			seen[lower] = true
		}
		if _, err := regexp2.Compile(effectiveMatch(p), regexp2.None); err != nil {
			errs = append(errs, &ValidationError{Param: p.Name, Err: fmt.Errorf("invalid match pattern: %w", err)})
		}
	}
	return errs
}
