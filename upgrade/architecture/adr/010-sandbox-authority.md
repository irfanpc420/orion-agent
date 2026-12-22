# ADR 010 · Explicit host access with independent gates

Proposed · 22 December 2026 · [Design contract](../07-security-and-permissions.md)

## Context

A useful laptop agent sometimes needs real host access. The owner may choose to turn containment off. Text filtering is insufficient isolation.

## Decision

Report effective isolation per tool, preserve explicit owner posture and never downgrade a promised sandbox silently. Full-mode command hard blocks stay catastrophic-only. Keep secret, destination, target and consequential-action checks independent.

## Alternatives considered

Permanent blanket approval makes a hostile page dangerous. Mandatory universal isolation can remove necessary desktop access. Approving every harmless read creates fatigue.

## Consequences

Unsandboxed code can access host data beyond the application proxy. Prefer narrower typed operations. Persistent grants are scoped, expiring and revocable.

## Evidence required

Contrast contained and full modes with inert fixtures, failed sandbox setup, changed approval arguments, sensitive input and destination changes. No new authority without an owner decision.
