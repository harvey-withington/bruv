# 0004. Everything in a vault is addressed by id

Status: accepted
Date: 2026-12-05

## Context

A vault stores its hierarchy as folders named by slug, and 1.0's API addressed things the same way: a category was `(brandSlug, streamSlug, projectSlug, categorySlug)`. A rename changes a slug, so every client had to chase renames through its selection, its caches and its remembered state, and each field had its own setter (rename, set description, set icon).

## Decision

The API takes ids. The service keeps a map from id to place on disk, rebuilt after any change to the hierarchy and once more on a miss (a sync may have changed the files underneath). Several fields change in one `UpdateX(id, XEdit)` whose nil fields are left alone. Order is given as a list of ids, and a card's place as "before this card", never as a number. `GetTree` returns the whole hierarchy and `GetProjectView` a project's categories and card tiles, one call each.

## Consequences

A rename is invisible to clients, and a link or a remembered selection survives it. The on-disk format is unchanged, so 1.0 vaults open as they are. The cost is the in-memory map, and a full reread of the hierarchy after each change to it; it is a few dozen small files.
