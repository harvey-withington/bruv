# 0010. Back is Escape, through one entry that is never taken away

Status: accepted
Date: 2026-12-11

## Context

On a phone, Back (the button or the gesture) is the way out of anything. 2.0 only gave a card a history entry, so Back with a menu, an edit, a dialog or the drawer open left the page under it (or the app), and an edit's draft was lost; closing a card with X pushed a new entry, so Back opened it again. 1.0 fixed these one sheet at a time: each pushed its own entry and popped it with `history.back()` when it closed some other way. That `history.back()` arrives later, and whatever navigated in the meantime (a menu choice that opens a card) was undone by it. Most of 1.0's Back bugs were that race.

## Decision

Back does what Escape does, on the same stack (`lib/layers`). While anything is on it, there is one entry of ours on top of the history at the same address (`lib/back`). Back taking that entry away is the signal: the top layer gets Escape, and if anything is still open a new entry goes on. We never take the entry away ourselves: when things close some other way it stays, and the next Back that takes it finds nothing open and goes back once more itself, so one press is still one step.

The router moves through history only through `lib/back`. Closing a card goes back to the entry it was opened over instead of pushing one, and the router's own step back is not read as the user's Back. A card the window was opened on gets its project's entry put under it.

## Consequences

Anything new that opens over the page gets Back by being a layer, with nothing more to do. Nothing calls `history.back()` to tidy up, so there is no race with navigation. The cost is a stale entry of ours left in the history after something closed without Back: invisible (same address) and stepped over on the next Back, but Forward can land on one.
