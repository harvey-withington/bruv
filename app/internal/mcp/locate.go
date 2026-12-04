package mcp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// A model names a place in the vault by its names (brand, stream,
// project, category), as a person would; the service wants ids. This is
// the way from one to the other.

// location is a place as a tool call names it. Each level matches a name
// or a slug, whatever the case.
type location struct {
	brand, stream, project, category string
}

func (l location) empty() bool { return l == location{} }

func (l location) complete() bool {
	return l.brand != "" && l.stream != "" && l.project != "" && l.category != ""
}

// spot is a location found in the vault, as far down as it was asked for.
type spot struct {
	brand   app.BrandNode
	stream  app.StreamNode
	project app.ProjectNode
}

// breadcrumb is the spot's names, down to a category of its project.
func (s spot) breadcrumb(category string) string {
	return strings.Join([]string{s.brand.Name, s.stream.Name, s.project.Name, category}, " / ")
}

// depth is how far down a location is followed.
type depth int

const (
	toBrand depth = iota
	toStream
	toProject
)

// walk follows a location down to the depth asked for. With create, a
// level that isn't there is made; without, it is an error.
func walk(v *app.Tools, loc location, d depth, create bool) (spot, error) {
	var s spot
	tree, err := v.GetTree()
	if err != nil {
		return s, err
	}
	var found bool
	if s.brand, found = named(tree.Brands, loc.brand, func(b app.BrandNode) (string, string) { return b.Name, b.Slug }); !found {
		if !create {
			return s, fmt.Errorf("brand %q not found", loc.brand)
		}
		made, err := v.CreateBrand(loc.brand)
		if err != nil {
			return s, fmt.Errorf("create brand %q: %w", loc.brand, err)
		}
		s.brand = app.BrandNode{Brand: *made}
	}
	if d == toBrand {
		return s, nil
	}
	if s.stream, found = named(s.brand.Streams, loc.stream, func(st app.StreamNode) (string, string) { return st.Name, st.Slug }); !found {
		if !create {
			return s, fmt.Errorf("stream %q not found", loc.stream)
		}
		made, err := v.CreateStream(s.brand.ID, loc.stream)
		if err != nil {
			return s, fmt.Errorf("create stream %q: %w", loc.stream, err)
		}
		s.stream = app.StreamNode{Stream: *made}
	}
	if d == toStream {
		return s, nil
	}
	if s.project, found = named(s.stream.Projects, loc.project, func(p app.ProjectNode) (string, string) { return p.Name, p.Slug }); !found {
		if !create {
			return s, fmt.Errorf("project %q not found", loc.project)
		}
		made, err := v.CreateProject(s.stream.ID, loc.project)
		if err != nil {
			return s, fmt.Errorf("create project %q: %w", loc.project, err)
		}
		// Read back: a new project starts with a category of its own.
		if s.project, err = projectNode(v, made.ID); err != nil {
			return s, err
		}
	}
	return s, nil
}

// existingProject is the project a call's brand, stream and project
// name. Nothing is created.
func existingProject(v *app.Tools, a args) (spot, error) {
	loc := a.location()
	if loc.brand == "" || loc.stream == "" || loc.project == "" {
		return spot{}, errors.New("brand, stream and project are required")
	}
	return walk(v, loc, toProject, false)
}

// projectNode is a project and its categories as they are now.
func projectNode(v *app.Tools, id string) (app.ProjectNode, error) {
	tree, err := v.GetTree()
	if err != nil {
		return app.ProjectNode{}, err
	}
	for _, brand := range tree.Brands {
		for _, stream := range brand.Streams {
			for _, project := range stream.Projects {
				if project.ID == id {
					return project, nil
				}
			}
		}
	}
	return app.ProjectNode{}, fmt.Errorf("no project with id %q", id)
}

// ensureCategory follows a whole location, making every level that isn't
// there, and returns its category and breadcrumb.
func ensureCategory(v *app.Tools, loc location) (core.Category, string, error) {
	s, err := walk(v, loc, toProject, true)
	if err != nil {
		return core.Category{}, "", err
	}
	category, found := named(s.project.Categories, loc.category, categoryNames)
	if !found {
		made, err := v.CreateCategory(s.project.ID, loc.category)
		if err != nil {
			return core.Category{}, "", fmt.Errorf("create category %q: %w", loc.category, err)
		}
		category = *made
	}
	return category, s.breadcrumb(category.Name), nil
}

// existingCategory follows a whole location without making anything: for
// the tools where a typo must fail rather than add a category.
func existingCategory(v *app.Tools, loc location) (core.Category, string, error) {
	s, err := walk(v, loc, toProject, false)
	if err != nil {
		return core.Category{}, "", err
	}
	category, found := named(s.project.Categories, loc.category, categoryNames)
	if !found {
		return core.Category{}, "", fmt.Errorf("category %q not found in %s / %s / %s", loc.category, s.brand.Name, s.stream.Name, s.project.Name)
	}
	return category, s.breadcrumb(category.Name), nil
}

// findCategory is one of a project's categories by id, else by name or
// slug (an id the model mixed up still gets the name's chance). A name
// two categories share is refused rather than guessed at.
func findCategory(project app.ProjectNode, id, name string) (core.Category, error) {
	if id == "" && name == "" {
		return core.Category{}, errors.New("a category id or name is required")
	}
	var matches []core.Category
	for _, c := range project.Categories {
		if id != "" && c.ID == id {
			return c, nil
		}
		if name != "" && (strings.EqualFold(c.Name, name) || strings.EqualFold(c.Slug, name)) {
			matches = append(matches, c)
		}
	}
	switch len(matches) {
	case 0:
		return core.Category{}, fmt.Errorf("no category %q in %s (see list_categories)", firstNonEmpty(name, id), project.Name)
	case 1:
		return matches[0], nil
	}
	ids := make([]string, len(matches))
	for i, c := range matches {
		ids[i] = c.ID
	}
	return core.Category{}, fmt.Errorf("%d categories in %s are called %q (ids %s); pass the category's id", len(matches), project.Name, name, strings.Join(ids, ", "))
}

func categoryNames(c core.Category) (name, slug string) { return c.Name, c.Slug }

// named is the first item whose name or slug is the one asked for,
// whatever the case.
func named[T any](items []T, want string, names func(T) (name, slug string)) (T, bool) {
	for _, item := range items {
		if name, slug := names(item); strings.EqualFold(name, want) || strings.EqualFold(slug, want) {
			return item, true
		}
	}
	var none T
	return none, false
}
