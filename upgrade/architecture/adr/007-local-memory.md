# ADR 007 · Transactional local state with consent

Proposed · 22 December 2026 · [Design contract](../05-memory-and-context.md)

## Context

Project facts, conversation history and long-term owner data have different permissions and correction rules.

## Decision

Propose one local transactional store and one writer with versioned scoped facts, consent records and tombstones. Keep credentials outside it. Move only after a restore drill.

## Alternatives considered

Loose independent writes risk torn task state. A remote vector store adds disclosure and operational cost. Automatic fact mining gives untrusted text persistence.

## Consequences

Driver selection and disk behavior require qualification. Existing memory stays authoritative during shadow reads. Forgetting must invalidate cached and restored data.

## Evidence required

Simulate a crash during cutover, reject poisoned and cross-scope recall, restore an older backup and prove forgotten facts stay absent. Reject the driver if either OS build contract fails.
