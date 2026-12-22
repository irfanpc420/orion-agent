# ADR 003 · Durable task, action and outbox identity

Proposed · 22 December 2026 · [Design contract](../02-turn-lifecycle.md)

## Context

Updates can be replayed across crashes. CLI and Telegram share one physical seat. A model response cannot determine whether an external write succeeded.

## Decision

Persist deduplication, proposed effect, dispatch marker, evidence, closure and delivery separately. Serialize per chat and lease the physical resource across surfaces.

## Alternatives considered

In-memory conversation ownership loses interrupted tasks. Replaying every unacknowledged operation can duplicate mutations. Globally serializing all reads blocks stop and approval.

## Consequences

An uncertain write may wait for owner reconciliation. Storage integrity is on the critical path. Exactly-once external effects depend on the target supporting them.

## Evidence required

Inject a crash before and after every transition, redeliver the update and require at most one effect, no stale reply and an explicit unknown where observation is impossible.
