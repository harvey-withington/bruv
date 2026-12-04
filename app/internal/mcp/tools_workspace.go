package mcp

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// Tools for a project's workspace and the vault's folder templates. All
// of them only read: a model never writes to a workspace's files, and
// generating a folder from a template is the user's to do, in the app.
// Their answers are plain text, as 1.0's were.

// What a model is shown is capped tighter than what the editor opens:
// it all lands in the model's context.
const (
	workspaceReadBytes   = 100 << 10 // of one file's content
	workspaceTreeEntries = 300       // files listed by workspace_index
)

const (
	workspaceIndexTimeout = 30 * time.Second
	noWorkspace           = "No workspace is attached to this project. The user can attach one from the Workspace panel."
)

func plain(text string) (any, error) { return textResult(text, false), nil }

// workspaceAnswer turns "this project has no workspace" into a plain
// answer for the model to pass on, where an error would have it retry.
func workspaceAnswer(v *app.Tools, projectID string, err error) (any, error) {
	if core.CodeOf(err) == core.ErrNotFound {
		if state, stateErr := v.GetWorkspace(projectID); stateErr == nil && !state.Attached {
			return plain(noWorkspace)
		}
	}
	return nil, err
}

// truncated cuts a file's content to what a model is shown.
func truncated(content string) string {
	if len(content) <= workspaceReadBytes {
		return content
	}
	return content[:workspaceReadBytes] + fmt.Sprintf("\n\n[truncated — file is %d bytes, showing first %d]", len(content), workspaceReadBytes)
}

func workspaceIndex(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	idx, err := v.GetWorkspaceIndex(s.project.ID)
	if err != nil {
		// Not indexed yet: do it now.
		ctx, cancel := context.WithTimeout(context.Background(), workspaceIndexTimeout)
		idx, err = v.UpdateWorkspaceIndex(ctx, s.project.ID)
		cancel()
	}
	if err != nil {
		return workspaceAnswer(v, s.project.ID, err)
	}
	var sb strings.Builder
	sb.WriteString(idx.Summary + "\n")
	keys := make([]string, 0, len(idx.Details))
	for key := range idx.Details {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&sb, "%s: %s\n", key, idx.Details[key])
	}
	sb.WriteString("\nFiles:\n")
	files := 0
	for _, e := range idx.Tree {
		if e.IsDir {
			continue
		}
		if files++; files <= workspaceTreeEntries {
			sb.WriteString(e.Path + "\n")
		}
	}
	if files > workspaceTreeEntries {
		fmt.Fprintf(&sb, "… and %d more files (tree truncated)\n", files-workspaceTreeEntries)
	}
	return plain(sb.String())
}

func workspaceStatus(v *app.Tools, a args) (any, error) {
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	state, err := v.GetWorkspace(s.project.ID)
	if err != nil {
		return nil, err
	}
	if !state.Attached {
		return plain(noWorkspace)
	}
	ws := state.Workspace
	var sb strings.Builder
	fmt.Fprintf(&sb, "Origin: %s", ws.Origin.Kind)
	if ws.Origin.URL != "" {
		sb.WriteString(" (" + ws.Origin.URL + ")")
	}
	fmt.Fprintf(&sb, "\nAdapter: %s\n", ws.Adapter)
	if ws.Origin.Kind == core.OriginLocal {
		sb.WriteString("Files are on this machine — workspace_read_file works.\n")
	} else {
		sb.WriteString("Files are not on this machine.\n")
	}
	if ws.Claim != nil {
		fmt.Fprintf(&sb, "Checked out on %s (state: %s).\n", ws.Claim.Device, ws.Claim.State)
	}
	if state.Index != nil {
		sb.WriteString("Index last refreshed: " + state.Index.GeneratedAt.Format(time.RFC3339) + "\n")
	}
	return plain(sb.String())
}

func workspaceReadFile(v *app.Tools, a args) (any, error) {
	path := a.str("path")
	if path == "" {
		return nil, errors.New("path is required")
	}
	s, err := existingProject(v, a)
	if err != nil {
		return nil, err
	}
	file, err := v.GetWorkspaceFile(s.project.ID, path)
	if err != nil {
		return workspaceAnswer(v, s.project.ID, err)
	}
	return plain(truncated(file.Content))
}

// readCardFile reads a file a card names in a Workspace Files block, or
// one inside a folder it names, and nothing else of the workspace: the
// block is the scope.
func readCardFile(v *app.Tools, a args) (any, error) {
	cardID, path := a.str("card_id"), a.str("path")
	if cardID == "" || path == "" {
		return nil, errors.New("card_id and path are required")
	}
	detail, err := v.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	entries := workspace.CardFileEntries(&detail.Card)
	entry, ok := workspace.AllowedCardFile(entries, path)
	if !ok {
		if len(entries) == 0 {
			return nil, fmt.Errorf("card %s names no workspace files", cardID)
		}
		return nil, fmt.Errorf("%s isn't one of the card's workspace files (%s) or inside one of its folders", path, strings.Join(workspace.CardFilePaths(entries), ", "))
	}
	location, err := v.GetWorkspaceLocation(entry.WorkspaceID)
	if err != nil {
		return nil, errors.New("the workspace this file belongs to is no longer attached")
	}
	file, err := v.GetWorkspaceFile(location.ProjectID, strings.Trim(path, `/\`))
	if err != nil {
		return nil, err
	}
	return plain(truncated(file.Content))
}

func templateList(v *app.Tools, _ args) (any, error) {
	templates, err := v.ListFolderTemplates()
	if err != nil {
		return nil, err
	}
	if len(templates) == 0 {
		return plain("No folder templates in this vault.")
	}
	brands := map[string]string{}
	if tree, err := v.GetTree(); err == nil {
		for _, brand := range tree.Brands {
			brands[brand.ID] = brand.Slug
		}
	}
	var sb strings.Builder
	for _, tpl := range templates {
		// As 1.0 told it: "global", or the brand the template is for.
		scope := firstNonEmpty(brands[tpl.BrandID], tpl.Scope)
		fmt.Fprintf(&sb, "- %s (id: %s, scope: %s)", tpl.Name, tpl.ID, scope)
		if tpl.Description != "" {
			sb.WriteString(" — " + tpl.Description)
		}
		sb.WriteString("\n")
	}
	return plain(sb.String())
}

func templateParams(v *app.Tools, a args) (any, error) {
	id := a.str("template_id")
	if id == "" {
		return nil, errors.New("template_id is required")
	}
	// Only a template template_list names: the service also takes a
	// folder's full path, which is the user's to point at, not a model's.
	if filepath.IsAbs(id) || strings.HasPrefix(id, "/") || strings.HasPrefix(id, `\`) {
		return nil, fmt.Errorf("%q is not a template id from template_list", id)
	}
	params, err := v.GetFolderTemplateParams(id)
	if err != nil {
		return nil, err
	}
	var sb strings.Builder
	for _, p := range params {
		if p.Name == "" {
			continue // a renaming rule, not something the user fills in
		}
		line := "- " + p.Name
		if p.Prompt != nil && *p.Prompt != "" {
			line += fmt.Sprintf(" (prompt: %q)", *p.Prompt)
		} else {
			line += " (internal)"
		}
		if p.DefaultValue != nil && *p.DefaultValue != "" {
			line += fmt.Sprintf(" default: %q", *p.DefaultValue)
		}
		sb.WriteString(line + "\n")
	}
	if sb.Len() == 0 {
		return plain("This template has no parameters.")
	}
	return plain(sb.String())
}
