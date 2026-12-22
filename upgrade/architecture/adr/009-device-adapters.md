# ADR 009 · Portable core and replaceable observers

Proposed · 22 December 2026 · [Design contract](../06-browser-and-desktop.md)

## Context

A GNOME Wayland session can expose one form of observation while another reports nothing. Future Windows support must not fork the planner.

## Decision

Use typed device contracts, independent capability probes and resource generations. Try the next permitted observer on inconclusive evidence. Keep OS-specific code behind adapters.

## Alternatives considered

Shell-first fallback confuses process launch with visible state. Treating all empty responses as proof loses work. Bypassing a refusal is unsafe.

## Consequences

More fixtures are needed per backend. Real support depends on the current session and permission. Windows stays a contract until tested on hardware.

## Evidence required

Run zero-window, stale focus, missing portal, protected-screen and reordered-tab fixtures. Require correct fallback or honest refusal without unauthorized input.
