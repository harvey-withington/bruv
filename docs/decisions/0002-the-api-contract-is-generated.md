# 0002. The API contract is generated from Go

Status: accepted
Date: 2026-12-04

## Context

In 1.0, adding a backend method meant editing up to six places by hand: the Go method, an allowlist, a 1,900-line TypeScript mirror of the Go types, a wrapper module, the test mock and a routing list. The phone app skipped the typed layer and called 94 methods by string. The hand-kept files were among the most-changed in the repository, and a missed step failed only at run time.

## Decision

The API is the exported methods of the API types in `internal/app` and of `bridge.Shell`. `internal/contract` reads them with go/types and writes `frontend/src/lib/api/contract.gen.ts`: the types, one interface per scope and the method names. The client and the test mock are built from those names. A test fails while the file is out of date. The generator refuses what can't cross cleanly: a method name that doesn't start with an agreed verb, more than one result, an untagged field, a non-string map key.

## Consequences

Adding a method is the Go method plus `npm run generate`. Method names are normalised, so they differ from 1.0's; anything that speaks the old names (the clipper, MCP tool wiring) is ported against the new ones. API types can hold nothing but contract methods, since every exported method is reachable.
