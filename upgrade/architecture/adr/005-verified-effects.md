# ADR 005 · Independent proof controls claims

Proposed · 22 December 2026 · [Design contract](../06-browser-and-desktop.md)

## Context

A page title, cookie, successful click and process exit are all compatible with the wrong outcome.

## Decision

Bind typed observations to task, account, resource generation and time. Record effect, dispatch and outcome separately. Only a passing postcondition permits a success claim.

## Alternatives considered

A judge-only path can validate misleading text. Retrying an unknown mutation can repeat a payment or cancellation.

## Consequences

Extra reads cost time. Unobservable results remain unknown. The provider can explain evidence but cannot create a receipt.

## Evidence required

Inject wrong-origin banners, two accounts, a future Free date and a paused player. Require zero false success, plus a positive control for each predicate.
