# ADR 004 · One ledger per root task

Proposed · 22 December 2026 · [Design contract](../04-provider-layer.md)

## Context

Main, side, child and retry usage overlap in summary views. Free endpoints may omit usage.

## Decision

Reserve each physical attempt before transport. Reconcile exactly once and retain unknown exposure. Project against the strict owner limit including all concurrent holds.

## Alternatives considered

Checking only after a step overspends. Adding a child summary to physical rows double counts. Treating absent values as zero gives false acceptance.

## Consequences

A task may end early when the route cannot bound usage. Local evidence can still reach the owner. Estimates never count as a measured pass.

## Evidence required

Feed partial streams, late usage, out-of-order child receipts and concurrent holds. Compare a known trace with the ledger and require rejection of an over-limit reservation.
