# ADR 006 · One editable owner reply

Proposed · 22 December 2026 · [Design contract](../02-turn-lifecycle.md)

## Context

Independent progress, approval, media and final senders obscure which task is complete.

## Decision

A durable serialized outbox owns one bot message per task. Approvals replace the same view. Final content removes buttons and progress. CLI uses a terminal renderer.

## Alternatives considered

Sending a fresh final on every edit failure duplicates messages. Splitting long answers or sending attachments automatically breaks the one-message contract.

## Consequences

Initial media may delay progress. Unsupported conversions require a local reference or a separate explicit retrieval task. A lost send acknowledgement may leave delivery unknown.

## Evidence required

Exercise slow edits, callback saturation, panic, unsupported Markdown, final retry, media-only delivery and deleted messages on the owner's client. Count actual message IDs.
