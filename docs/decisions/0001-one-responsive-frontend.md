# 0001. One responsive frontend

Status: accepted
Date: 2026-12-04

## Context

BRUV 1.0 had two frontends: `frontend/` for the desktop and `mobile/` for the phone. The phone app (85 components, 21k lines) imported nothing from the desktop one; 28 components existed twice under the same name, with two locale files and two of every helper. Each feature and fix had to land twice, and the two drifted. The phone app also didn't fit tablets or headsets.

## Decision

One frontend in `app/frontend` serves every device. `src/components` holds everything shared; `src/desktop` and `src/mobile` hold only the shells and what truly differs by layout. The layout follows the window's width, never the device.

## Consequences

A feature is written once and isn't done until it works in both layouts. Components must be built for touch and pointer from the start (no hover-only controls, generous hit targets). The phone downloads code it may not show; lazy loading can trim that if it matters.
