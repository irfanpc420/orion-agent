# ADR 008 · Capability-based, owner-approved fallback

Proposed · 22 December 2026 · [Design contract](../04-provider-layer.md)

## Context

Free service can reject schemas, throttle or fail after an action. A paid provider changes the owner's cost and data destination.

## Decision

Normalize provider events, keep one retry authority and permit only approved compatible routes. Deliver existing evidence locally on exhaustion. Funding and new routes remain owner decisions.

## Alternatives considered

Silent paid failover spends without authority. Blind retry repeats bad requests. Always asking a second model to finalize loses evidence during outages.

## Consequences

Some turns end partially. Typed local templates and usage reconciliation are required even when the main model is offline.

## Evidence required

Inject 400, 429, 402 and a stream break after a verified action. Assert no unauthorized destination, no replay and accurate partial delivery.
