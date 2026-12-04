package app

import (
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// Folder templates: folders a new folder is generated from, with the
// names and the text in them filled in from a form. A vault keeps some
// for every brand and some for one brand; a workspace may hold its own.
// Generating is always something the user confirms, never a model.
//
// A template is named by its id (workspace.FolderTemplate.ID). Where the user
// is pointing at a folder on the machine serving the vault (to look at
// it, make it a template, or import it), its full path is taken too.

// workspaceTemplatePrefix starts the id of a template kept in a
// workspace: "workspace:<workspace id>:<path in the workspace>".
const workspaceTemplatePrefix = "workspace:"

// seedFolderTemplates gives a vault the templates BRUV comes with, once.
// A vault that can't take them only lacks them in the picker.
func seedFolderTemplates(vaultRoot string) {
	if _, err := workspace.SeedBuiltinTemplates(vaultRoot); err != nil {
		slog.Warn("couldn't add the built-in folder templates", "vault", vaultRoot, "err", err)
	}
}

func (a *RepoAPI) folderTemplatesChanged() {
	a.v.hub.Publish(TopicFolderTemplatesChanged, FolderTemplatesChanged{})
}

// templateDir is the folder a template reference names: a template of
// the vault, one kept in a workspace, or a folder by its full path.
func (a *RepoAPI) templateDir(ref string) (string, error) {
	if rest, ok := strings.CutPrefix(ref, workspaceTemplatePrefix); ok {
		workspaceID, rel, _ := strings.Cut(rest, ":")
		w, err := a.workspaceByID(workspaceID)
		if err != nil {
			return "", err
		}
		root, err := w.root()
		if err != nil {
			return "", err
		}
		dir, err := workspace.Resolve(root, rel)
		return dir, workspaceErr(err)
	}
	if filepath.IsAbs(ref) {
		return filepath.Clean(ref), nil
	}
	dir, err := workspace.VaultTemplateDir(a.v.repo.Root, ref)
	return dir, workspaceErr(err)
}

// vaultTemplates is where the vault keeps the templates for every brand.
func (a *RepoAPI) vaultTemplates() workspace.TemplateSource {
	return workspace.TemplateSource{
		Dir:      filepath.Join(a.v.repo.Root, workspace.TemplatesDir),
		IDPrefix: workspace.TemplatesDir + "/",
		Scope:    workspace.ScopeGlobal,
	}
}

// brandTemplates is where the vault keeps one brand's own templates.
func (a *RepoAPI) brandTemplates(brand core.Brand) workspace.TemplateSource {
	return workspace.TemplateSource{
		Dir:      filepath.Join(a.v.repo.Root, "brands", brand.Slug, workspace.TemplatesDir),
		IDPrefix: "brands/" + brand.Slug + "/" + workspace.TemplatesDir + "/",
		Scope:    workspace.ScopeBrand,
		BrandID:  brand.ID,
	}
}

// ListFolderTemplates returns the vault's folder templates: those for
// every brand, then each brand's own.
func (a *RepoAPI) ListFolderTemplates() ([]workspace.FolderTemplate, error) {
	h, err := a.v.loaded()
	if err != nil {
		return nil, err
	}
	out := workspace.ScanTemplates(a.vaultTemplates())
	for _, brand := range h.tree.Brands {
		out = append(out, workspace.ScanTemplates(a.brandTemplates(brand.Brand))...)
	}
	return out, nil
}

// ListProjectFolderTemplates returns the templates usable from a
// project: those kept in its workspace first (they travel with the
// work), then the vault's.
func (a *RepoAPI) ListProjectFolderTemplates(projectID string) ([]workspace.FolderTemplate, error) {
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	out := []workspace.FolderTemplate{}
	if record, err := a.v.repo.GetWorkspace(project.brand, project.stream, project.Slug); err == nil && record.Origin.Kind == core.OriginLocal {
		out = workspace.ScanTemplates(workspace.TemplateSource{
			Dir: record.Origin.URL, IDPrefix: workspaceTemplatePrefix + record.ID + ":", Scope: workspace.ScopeWorkspace,
		})
	}
	vault, err := a.ListFolderTemplates()
	if err != nil {
		return nil, err
	}
	return append(out, vault...), nil
}

// GetFolderTemplateParams returns what a template asks for, for the
// form that fills it in.
func (a *RepoAPI) GetFolderTemplateParams(ref string) ([]workspace.FolderTemplateParam, error) {
	dir, err := a.templateDir(ref)
	if err != nil {
		return nil, err
	}
	descriptor, err := workspace.LoadTemplate(dir)
	if err != nil {
		return nil, workspaceErr(err)
	}
	return descriptor.Parameters, nil
}

// GetFolderTemplatePreview returns what a template would make with the
// given values, writing nothing.
func (a *RepoAPI) GetFolderTemplatePreview(ref string, values map[string]string) (workspace.FolderTemplatePreview, error) {
	dir, err := a.templateDir(ref)
	if err != nil {
		return workspace.FolderTemplatePreview{}, err
	}
	preview, err := workspace.PreviewTemplate(dir, values, a.templateContext(nil, ""))
	return preview, workspaceErr(err)
}

// templateContext is what a template may use without asking for it:
// {{$bruvDate}}, and for a project {{$bruvBrand}}, {{$bruvStream}} and
// {{$bruvProject}}, and from a card {{$bruvCard}}.
func (a *RepoAPI) templateContext(project *projectAt, cardTitle string) map[string]string {
	extra := map[string]string{"bruvDate": time.Now().Format("2006-01-02")}
	if cardTitle != "" {
		extra["bruvCard"] = cardTitle
	}
	if project == nil {
		return extra
	}
	extra["bruvProject"] = project.Name
	if h, err := a.v.loaded(); err == nil {
		extra["bruvBrand"] = h.brands[project.BrandID].Name
		extra["bruvStream"] = h.streams[project.StreamID].Name
	}
	return extra
}

// CreateWorkspaceFromTemplate generates a new folder from a template
// and connects it to the project as its workspace. targetParent is the
// folder, on the machine serving the vault, to generate under, by its
// full path; empty is the template's own default target.
func (a *RepoAPI) CreateWorkspaceFromTemplate(ctx context.Context, projectID, ref, targetParent string, values map[string]string) (*core.Workspace, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	if a.v.repo.HasWorkspace(project.brand, project.stream, project.Slug) {
		return nil, core.Errorf(core.ErrConflict, "the project %q already has a workspace; disconnect it first", project.Name)
	}
	dir, err := a.templateDir(ref)
	if err != nil {
		return nil, err
	}
	if targetParent == "" {
		descriptor, err := workspace.LoadTemplate(dir)
		if err != nil {
			return nil, workspaceErr(err)
		}
		if targetParent = filepath.FromSlash(descriptor.DefaultTargetPath); targetParent != "" && !filepath.IsAbs(targetParent) {
			targetParent = filepath.Join(filepath.Dir(dir), targetParent)
		}
	}
	if !filepath.IsAbs(targetParent) {
		return nil, core.Errorf(core.ErrInvalid, "say which folder to create the workspace in, by its full path")
	}
	made, err := workspace.GenerateTemplate(dir, targetParent, values, a.templateContext(&project, ""))
	if err != nil {
		return nil, workspaceErr(err)
	}
	return a.attach(ctx, project, made)
}

// CreateWorkspaceFolderFromTemplate generates a folder from a template
// inside a project's workspace and returns its path there. targetPath
// is the folder in the workspace to generate under; empty is the
// template's own default target. cardID, when the folder is made from
// a card, lends the card's title to {{$bruvCard}}; empty for none.
func (a *RepoAPI) CreateWorkspaceFolderFromTemplate(ctx context.Context, projectID, ref, targetPath, cardID string, values map[string]string) (string, error) {
	w, root, err := a.workspaceRoot(projectID)
	if err != nil {
		return "", err
	}
	dir, err := a.templateDir(ref)
	if err != nil {
		return "", err
	}
	cardTitle := ""
	if cardID != "" {
		card, err := a.v.repo.GetCard(cardID)
		if err != nil {
			return "", err
		}
		cardTitle = card.Title
	}
	parent, err := workspace.TemplateTarget(root, dir, targetPath)
	if err != nil {
		return "", workspaceErr(err)
	}
	made, err := workspace.GenerateTemplate(dir, parent, values, a.templateContext(&w.project, cardTitle))
	if err != nil {
		return "", workspaceErr(err)
	}
	rel := workspace.Rel(root, made)
	a.commitIfEnabled(ctx, w, root, rel, "Generate "+rel+" from template (BRUV)")
	// The folder is the result; an index that can't be refreshed is not
	// a failure, but the panels still need telling.
	if _, err := a.reindex(ctx, w); err != nil {
		slog.Warn("couldn't refresh a workspace's index after generating into it", "project", projectID, "err", err)
		a.workspaceChanged(projectID)
	}
	return rel, nil
}

// GetFolderTemplateInspection looks at a template, or at any folder on
// the machine serving the vault (by its full path) before it is made a
// template or imported: is it one, what does it ask for, how big is it.
func (a *RepoAPI) GetFolderTemplateInspection(ctx context.Context, ref string) (*workspace.FolderTemplateInspection, error) {
	dir, err := a.templateDir(ref)
	if err != nil {
		return nil, err
	}
	inspection, err := workspace.InspectTemplate(ctx, dir)
	return inspection, workspaceErr(err)
}

// ImportFolderTemplate copies a template folder on the machine serving
// the vault into the vault's templates: a brand's own when brandID
// names one, every brand's when it is empty.
func (a *RepoAPI) ImportFolderTemplate(srcDir, brandID string) (*workspace.FolderTemplate, error) {
	if !filepath.IsAbs(srcDir) {
		return nil, core.Errorf(core.ErrInvalid, "a folder to import is given by its full path")
	}
	src := a.vaultTemplates()
	if brandID != "" {
		brand, err := a.v.brand(brandID)
		if err != nil {
			return nil, err
		}
		src = a.brandTemplates(brand)
	}
	name, err := workspace.ImportTemplate(srcDir, src.Dir)
	if err != nil {
		return nil, workspaceErr(err)
	}
	descriptor, err := workspace.LoadTemplate(filepath.Join(src.Dir, name))
	if err != nil {
		return nil, err
	}
	a.folderTemplatesChanged()
	return &workspace.FolderTemplate{ID: src.IDPrefix + name, FolderTemplateDescriptor: descriptor, Scope: src.Scope, BrandID: src.BrandID}, nil
}

// UpdateFolderTemplate saves a template's descriptor: its name, its
// description and what it asks for. Saving one into a plain folder
// makes that folder a template.
func (a *RepoAPI) UpdateFolderTemplate(ref string, descriptor workspace.FolderTemplateDescriptor) error {
	dir, err := a.templateDir(ref)
	if err != nil {
		return err
	}
	if err := workspace.SaveTemplate(dir, descriptor); err != nil {
		return workspaceErr(err)
	}
	a.folderTemplatesChanged()
	return nil
}

// DeleteFolderTemplate deletes one of the vault's templates, folder and
// all. A template kept in a workspace, and a folder named by its path,
// are not the vault's to delete.
func (a *RepoAPI) DeleteFolderTemplate(id string) error {
	dir, err := workspace.VaultTemplateDir(a.v.repo.Root, id)
	if err != nil {
		return core.Errorf(core.ErrInvalid, "only a template kept in the vault can be deleted")
	}
	if err := workspace.DeleteTemplate(dir); err != nil {
		return workspaceErr(err)
	}
	a.folderTemplatesChanged()
	return nil
}
