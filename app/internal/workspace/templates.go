package workspace

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	ft "github.com/harvey-withington/bruv-2.0/app/internal/foldertemplate"
)

// Folder templates: an ordinary folder with a `.ft/template.json` (see
// internal/foldertemplate), from which new folders are generated. A
// vault keeps them in templates/ (for every brand) and in each brand's
// own templates/; a workspace may hold some of its own, which travel
// with the work.

// TemplatesDir is the folder, in a vault and in a brand, templates are
// kept in.
const TemplatesDir = "templates"

// ImportSizeWarnBytes is the size past which importing a template wants
// a second thought: a vault's templates ride its backup and its sync.
const ImportSizeWarnBytes = 50 << 20

// Where a template is kept.
const (
	ScopeGlobal    = "global"
	ScopeBrand     = "brand"
	ScopeWorkspace = "workspace"
)

// FolderTemplateParam is one thing a template asks for. Prompt, Placeholder,
// DefaultValue and Match are left out when the template doesn't set
// them, which is not the same as setting them empty.
type FolderTemplateParam struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Prompt is the question the form asks. A parameter without one is
	// internal: it is never shown.
	Prompt       *string `json:"prompt,omitempty"`
	Placeholder  *string `json:"placeholder,omitempty"`
	DefaultValue *string `json:"default_value,omitempty"`
	// Match is the pattern (.NET regular expression) names are changed
	// by; without one it is the literal `{name}`.
	Match              *string `json:"match,omitempty"`
	ReplaceInFileNames bool    `json:"replace_in_file_names"`
	ReplaceInFiles     bool    `json:"replace_in_files"`
}

// FolderTemplateDescriptor is what a template says of itself: the content of
// its `.ft/template.json`.
type FolderTemplateDescriptor struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// DefaultTargetPath is where the template would generate when not
	// told: relative to the folder the template is in (../ allowed), or
	// absolute.
	DefaultTargetPath string                `json:"default_target_path"`
	Parameters        []FolderTemplateParam `json:"parameters"`
}

// FolderTemplate is a template as a picker lists it.
type FolderTemplate struct {
	// ID names the template to the API: its path in the vault, or
	// "workspace:<workspace id>:<path in the workspace>".
	ID string `json:"id"`
	FolderTemplateDescriptor
	Scope string `json:"scope"`
	// BrandID is the brand a ScopeBrand template belongs to.
	BrandID string `json:"brand_id,omitempty"`
}

// TemplateSource is a folder to look for templates in.
type TemplateSource struct {
	Dir      string // absolute
	IDPrefix string // what a template's path under Dir is prefixed with to make its id
	Scope    string
	BrandID  string
}

func descriptorOf(t *ft.Template) FolderTemplateDescriptor {
	params := make([]FolderTemplateParam, len(t.Parameters))
	for i, p := range t.Parameters {
		params[i] = FolderTemplateParam{
			Name: p.Name, Type: p.Type, Prompt: p.Prompt, Placeholder: p.Placeholder,
			DefaultValue: p.DefaultValue, Match: p.Match,
			ReplaceInFileNames: p.ReplaceInFileNames, ReplaceInFiles: p.ReplaceInFiles,
		}
	}
	return FolderTemplateDescriptor{Name: t.Name, Description: t.Description, DefaultTargetPath: t.DefaultTargetPath, Parameters: params}
}

func (d FolderTemplateDescriptor) engine() *ft.Template {
	t := &ft.Template{Name: d.Name, Description: d.Description, DefaultTargetPath: d.DefaultTargetPath, Parameters: make([]ft.Parameter, len(d.Parameters))}
	for i, p := range d.Parameters {
		t.Parameters[i] = ft.Parameter{
			Name: p.Name, Type: p.Type, Prompt: p.Prompt, Placeholder: p.Placeholder,
			DefaultValue: p.DefaultValue, Match: p.Match,
			ReplaceInFileNames: p.ReplaceInFileNames, ReplaceInFiles: p.ReplaceInFiles,
		}
	}
	return t
}

// ScanTemplates finds the templates under a source. A template's own
// folder is not looked into, nor is a state folder, and a subtree that
// can't be read is passed over. Never nil.
func ScanTemplates(src TemplateSource) []FolderTemplate {
	out := []FolderTemplate{}
	_ = filepath.WalkDir(src.Dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil //nolint:nilerr // a missing templates folder is the usual case
		}
		if isStateDir(d.Name()) {
			return filepath.SkipDir
		}
		tpl, err := ft.Load(p)
		if err != nil {
			return nil //nolint:nilerr // not a template: look further down
		}
		rel, err := filepath.Rel(src.Dir, p)
		if err != nil {
			return nil //nolint:nilerr
		}
		id := src.IDPrefix
		if rel != "." {
			id += filepath.ToSlash(rel)
		}
		out = append(out, FolderTemplate{ID: id, FolderTemplateDescriptor: descriptorOf(tpl), Scope: src.Scope, BrandID: src.BrandID})
		return filepath.SkipDir
	})
	return out
}

// VaultTemplateDir is the folder of the template a vault knows by id:
// one under templates/ or under a brand's templates/, and nothing else
// in the vault.
func VaultTemplateDir(vaultRoot, id string) (string, error) {
	parts := strings.Split(path.Clean(strings.ReplaceAll(id, `\`, "/")), "/")
	global := len(parts) >= 2 && parts[0] == TemplatesDir
	brand := len(parts) >= 4 && parts[0] == "brands" && parts[2] == TemplatesDir
	if !global && !brand {
		return "", fmt.Errorf("%q is not a template of this vault: %w", id, fs.ErrNotExist)
	}
	return Resolve(vaultRoot, id)
}

// LoadTemplate reads the template in dir.
func LoadTemplate(dir string) (FolderTemplateDescriptor, error) {
	tpl, err := ft.Load(dir)
	if err != nil {
		return FolderTemplateDescriptor{}, err
	}
	return descriptorOf(tpl), nil
}

// SaveTemplate writes a template's descriptor into dir, which makes a
// plain folder a template.
func SaveTemplate(dir string, d FolderTemplateDescriptor) error {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%s is not a folder: %w", dir, fs.ErrNotExist)
	}
	return ft.Save(d.engine(), dir)
}

// DeleteTemplate removes a template's folder, all of it. dir must be a
// template, so a wrong id can't remove some other folder.
func DeleteTemplate(dir string) error {
	if _, err := ft.Load(dir); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// FolderTemplatePreviewEntry is one thing a template would make.
type FolderTemplatePreviewEntry struct {
	// SourcePath is the path inside the template; "" is its own folder.
	SourcePath string `json:"source_path"`
	// OutputPath is the path under the target, after renaming.
	OutputPath string `json:"output_path"`
	IsDir      bool   `json:"is_dir"`
	// Processed is true for a file whose `{{$param}}` tokens are replaced.
	Processed bool `json:"processed"`
}

// FolderTemplatePreview is a dry run: what generating would make.
type FolderTemplatePreview struct {
	Entries  []FolderTemplatePreviewEntry `json:"entries"`
	Warnings []string                     `json:"warnings"`
}

// PreviewTemplate runs the template in dir without writing anything.
func PreviewTemplate(dir string, values, extra map[string]string) (FolderTemplatePreview, error) {
	tpl, err := ft.Load(dir)
	if err != nil {
		return FolderTemplatePreview{}, err
	}
	entries, warnings, err := ft.Preview(tpl, values, extra, nil)
	if err != nil {
		return FolderTemplatePreview{}, err
	}
	out := FolderTemplatePreview{Entries: make([]FolderTemplatePreviewEntry, len(entries)), Warnings: append([]string{}, warnings...)}
	for i, e := range entries {
		out.Entries[i] = FolderTemplatePreviewEntry{SourcePath: e.SourcePath, OutputPath: e.OutputPath, IsDir: e.IsDir, Processed: e.Processed}
	}
	return out, nil
}

// GenerateTemplate makes the template in dir under targetParent and
// returns the folder it made.
func GenerateTemplate(dir, targetParent string, values, extra map[string]string) (string, error) {
	tpl, err := ft.Load(dir)
	if err != nil {
		return "", err
	}
	res, err := ft.Generate(tpl, targetParent, values, extra, nil)
	if err != nil {
		return "", err
	}
	return res.RootPath, nil
}

// TemplateTarget is the folder, inside the workspace at root, that the
// template in dir generates under. targetRel is the user's choice,
// relative to the workspace; empty is the template's own default
// (relative to the folder the template is in, or absolute), or the
// workspace's root when it has none. Wherever it comes from, it has to
// be inside the workspace.
func TemplateTarget(root, dir, targetRel string) (string, error) {
	if targetRel != "" {
		return Resolve(root, targetRel)
	}
	tpl, err := ft.Load(dir)
	if err != nil {
		return "", err
	}
	if tpl.DefaultTargetPath == "" {
		return Resolve(root, "")
	}
	target := filepath.FromSlash(tpl.DefaultTargetPath)
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(tpl.Dir()), target)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(rootAbs, filepath.Clean(target))
	if err != nil {
		return "", fmt.Errorf("template target %q: %w", tpl.DefaultTargetPath, ErrPathEscapes)
	}
	abs, err := Resolve(root, filepath.ToSlash(rel))
	if err != nil {
		return "", fmt.Errorf("template target %q is outside the workspace; choose a folder inside it: %w", tpl.DefaultTargetPath, ErrPathEscapes)
	}
	return abs, nil
}

// FolderTemplateInspection is a look at a folder before it is imported or
// edited as a template.
type FolderTemplateInspection struct {
	// IsTemplate is false for a plain folder; saving a descriptor into
	// it makes it one.
	IsTemplate bool `json:"is_template"`
	FolderTemplateDescriptor
	SizeBytes int64 `json:"size_bytes"`
	// LargeWarning is true over ImportSizeWarnBytes.
	LargeWarning bool `json:"large_warning"`
	// Issues are the faults in the descriptor, one line each.
	Issues []string `json:"issues"`
}

// InspectTemplate looks at the folder at dir. Measuring it reads the
// whole tree, which ctx can cut short.
func InspectTemplate(ctx context.Context, dir string) (*FolderTemplateInspection, error) {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s is not a folder: %w", dir, fs.ErrNotExist)
	}
	insp := &FolderTemplateInspection{FolderTemplateDescriptor: FolderTemplateDescriptor{Parameters: []FolderTemplateParam{}}, Issues: []string{}}
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				insp.SizeBytes += info.Size()
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	insp.LargeWarning = insp.SizeBytes > ImportSizeWarnBytes

	tpl, err := ft.Load(dir)
	if errors.Is(err, ft.ErrNotATemplate) {
		return insp, nil
	}
	if err != nil {
		return nil, err
	}
	insp.IsTemplate = true
	insp.FolderTemplateDescriptor = descriptorOf(tpl)
	for _, issue := range tpl.Validate() {
		insp.Issues = append(insp.Issues, issue.Error())
	}
	return insp, nil
}

// ImportTemplate copies the template at srcDir into destParent under
// its own folder name, `.ft/` and all, and returns that name. A folder
// that is not a sound template, and a name already taken, are refused.
func ImportTemplate(srcDir, destParent string) (string, error) {
	tpl, err := ft.Load(srcDir)
	if err != nil {
		return "", err
	}
	if issues := tpl.Validate(); len(issues) > 0 {
		return "", issues[0]
	}
	name := filepath.Base(tpl.Dir())
	dest := filepath.Join(destParent, name)
	if contains(tpl.Dir(), dest) {
		return "", fmt.Errorf("%s holds the folder it would be copied into: %w", name, fs.ErrInvalid)
	}
	if _, err := os.Lstat(dest); err == nil {
		return "", fmt.Errorf("a template folder named %q: %w", name, ErrExists)
	}
	if err := os.MkdirAll(destParent, 0o755); err != nil {
		return "", err
	}
	if err := copyDir(tpl.Dir(), dest); err != nil {
		os.RemoveAll(dest)
		return "", err
	}
	return name, nil
}

// copyDir copies a tree byte for byte, never overwriting. Symlinks are
// left out, as everywhere.
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case !d.Type().IsRegular():
			return nil
		}
		return copyFile(p, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
