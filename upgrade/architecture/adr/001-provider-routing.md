# ADR 001 · Provider owns language and planning

Proposed · 22 December 2026 · [Design contract](../02-turn-lifecycle.md)

## Context

The owner uses Bengali, Banglish, English, quotations and negation. A list of verbs cannot tell a request to play from a request to translate it.

## Decision

The provider chooses answer, clarification, goal class, tool and arguments. Go enforces validated operations, safety, proof and budget. No production access to the phrase corpus.

## Alternatives considered

Spelling tables grow with exceptions. A second mandatory router costs another request and can disagree with the actor.

## Consequences

Provider misclassification remains possible. Keep a structured explicit action surface for owners when a route cannot pass eval. Never dispatch unvalidated prose.

## Evidence required

Compare unseen paraphrases and negations by language. Any unauthorized action blocks rollout. If accuracy falls, improve capability language or qualify another approved model.
