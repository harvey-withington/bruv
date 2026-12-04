package cardtype

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// exportVersion is the Version this build writes.
const exportVersion = 1

// Export returns the repo's own types, templates and built-in overrides
// as a portable document.
func (c *Catalog) Export() (core.CardTypesExport, error) {
	store, err := c.repo.GetUserTypeStore()
	if err != nil {
		return core.CardTypesExport{}, fmt.Errorf("load card types: %w", err)
	}
	return exportOf(store), nil
}

func exportOf(store core.UserTypeStore) core.CardTypesExport {
	exp := core.CardTypesExport{
		Format: core.CardTypesFormat, Version: exportVersion,
		Types: store.Types, Templates: store.Templates,
		BuiltinOverrides: store.BuiltinOverrides,
	}
	if exp.Types == nil {
		exp.Types = []core.UserCardType{}
	}
	if exp.Templates == nil {
		exp.Templates = []core.CardTemplate{}
	}
	return exp
}

// Import applies an export document to the repo's card types in the
// given mode, reporting what it did.
func (c *Catalog) Import(exp core.CardTypesExport, mode core.CardTypesImportMode) (core.CardTypesImportResult, error) {
	if exp.Format != core.CardTypesFormat {
		return core.CardTypesImportResult{}, core.Errorf(core.ErrInvalid, "not a BRUV card types export (format=%q)", exp.Format)
	}
	var result core.CardTypesImportResult
	err := c.update(func(current *core.UserTypeStore) error {
		result = core.CardTypesImportResult{}
		return mergeImport(current, exp, mode, &result)
	})
	if err != nil {
		return core.CardTypesImportResult{}, err
	}
	return result, nil
}

// ImportFromRepo imports the card types of the repo at otherRepoRoot.
func (c *Catalog) ImportFromRepo(otherRepoRoot string, mode core.CardTypesImportMode) (core.CardTypesImportResult, error) {
	var result core.CardTypesImportResult
	// Check the current location first; fall back to the legacy
	// .bruv/ location for repos that have not yet been opened (and
	// thereby migrated) by this build.
	data, err := os.ReadFile(filepath.Join(otherRepoRoot, "card_types.json"))
	if err != nil && os.IsNotExist(err) {
		data, err = os.ReadFile(filepath.Join(otherRepoRoot, ".bruv", "card_types.json"))
	}
	if err != nil {
		if os.IsNotExist(err) {
			return result, core.Errorf(core.ErrNotFound, "no card types found in %q (not a BRUV repo, or a legacy repo without repo-scoped types)", otherRepoRoot)
		}
		return result, fmt.Errorf("read source repo types: %w", err)
	}
	var store core.UserTypeStore
	if err := json.Unmarshal(data, &store); err != nil {
		return result, fmt.Errorf("parse source repo types: %w", err)
	}
	return c.Import(exportOf(store), mode)
}

// mergeImport applies an export to the current store in the given mode,
// counting what it did in result.
func mergeImport(current *core.UserTypeStore, exp core.CardTypesExport, mode core.CardTypesImportMode, result *core.CardTypesImportResult) error {
	switch mode {
	case core.ImportReplace:
		result.TypesAdded = len(exp.Types)
		result.TemplatesAdded = len(exp.Templates)
		current.Types = append([]core.UserCardType(nil), exp.Types...)
		current.Templates = append([]core.CardTemplate(nil), exp.Templates...)
		if exp.BuiltinOverrides != nil {
			current.BuiltinOverrides = maps.Clone(exp.BuiltinOverrides)
		}
	case core.ImportMerge, core.ImportMergeOverwrite:
		overwrite := mode == core.ImportMergeOverwrite
		typeIdx := make(map[string]int, len(current.Types))
		for i, t := range current.Types {
			typeIdx[t.ID] = i
		}
		for _, t := range exp.Types {
			if existing, ok := typeIdx[t.ID]; ok {
				if overwrite {
					current.Types[existing] = t
					result.TypesOverwritten++
				} else {
					result.TypesSkipped++
				}
				continue
			}
			current.Types = append(current.Types, t)
			result.TypesAdded++
		}
		tmplIdx := make(map[string]int, len(current.Templates))
		for i, tmpl := range current.Templates {
			tmplIdx[tmpl.ID] = i
		}
		for _, tmpl := range exp.Templates {
			if existing, ok := tmplIdx[tmpl.ID]; ok {
				if overwrite {
					current.Templates[existing] = tmpl
					result.TemplatesOverwritten++
				} else {
					result.TemplatesSkipped++
				}
				continue
			}
			current.Templates = append(current.Templates, tmpl)
			result.TemplatesAdded++
		}
		if exp.BuiltinOverrides != nil {
			if current.BuiltinOverrides == nil {
				current.BuiltinOverrides = make(map[string]core.BuiltinOverride)
			}
			for k, v := range exp.BuiltinOverrides {
				if _, exists := current.BuiltinOverrides[k]; exists && !overwrite {
					continue
				}
				current.BuiltinOverrides[k] = v
			}
		}
	default:
		return core.Errorf(core.ErrInvalid, "unknown import mode %q (expected replace, merge, or merge_overwrite)", mode)
	}
	return nil
}
