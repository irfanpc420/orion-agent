# Orion · one owner, one task, one truthful reply

**বাংলা বুঝবে মডেল। অনুমতি, খরচ আর কাজের প্রমাণ দেখবে Orion।** A single Go daemon on the owner's GNOME Wayland laptop hosts a task coordinator. Telegram and CLI are views of the same durable work. Language can change mid-turn. No service fleet, second router model or always-on local inference required.

Design proposal for 22 December 2026. [Upstream baseline 834f8e43cdaccb8767c665e3afba4c81d20782e8](https://github.com/irfan420x/orion-agent/tree/834f8e43cdaccb8767c665e3afba4c81d20782e8) differs from [fork baseline ba4eb93](https://github.com/irfanpc420/orion-agent/tree/ba4eb93a7091f0db8f6e882e4e88ecd297f78304). All source references use upstream unless labelled. No runtime sync is implied. [Inventory](01-current-state.md) separates observations from target design. Laptop behavior and projected improvements are **UNVERIFIED**.

```mermaid
flowchart TD
    A[Telegram or CLI] --> B[Owner check and durable inbox]
    C[Schedule or child event] --> B
    B --> D[Task coordinator]
    D <--> E[Local state and evidence]
    D --> F[Context and capability menu]
    F --> G[Budgeted provider transport]
    G --> H[Answer or typed proposal]
    H --> I[Policy and approval]
    I --> J[Go tools and device adapters]
    J --> K[Independent readback]
    K --> E
    H --> L[Claim check and renderer]
    E --> L
    L --> M[One delivery record]
    M --> A
```

## Turn in brief

```mermaid
flowchart TD
    A[Deduplicate and claim reply] --> B[Reserve and ask provider]
    B --> C{Proposal}
    C -->|Conversation| D[Validate final]
    C -->|Action| E{Authorized and current}
    E -->|Wait| F[Edit same message]
    F -->|Owner decision| E
    E -->|Yes| G[Journal then execute]
    G --> H[Read back effect]
    H -->|More work within budget| B
    H -->|Enough or uncertain| D
    E -->|Denied| D
    B -->|Unavailable| D
    D --> I[Seal history and edit final]
```

## Ten decisions

|#|Decision|Rejected alternative and cost|
|---|---|---|
|1|Provider interprets, plans and chooses capabilities|Verb lists fail across spelling, negation and mixed goals|
|2|Small semantic menu with first operation inline, bounded sticky schemas|Full schemas tax chat. Search-only adds a model trip|
|3|One durable task and action log, one writer per chat|A conversation buffer cannot resolve replay after a crash|
|4|Every provider attempt reserves from one parent ledger|Separate side budgets hide the real cost|
|5|Readback controls outcome, with uncertainty preserved|A successful click or a confident judge can certify the wrong thing|
|6|One editable delivery record, surface-specific rendering|Independent progress and final senders duplicate replies|
|7|Local transactional store, consented facts, bounded recall|Implicit transcript mining turns hostile text into future instructions|
|8|Capability-aware provider adapters with explicit owner routes|Silent paid fallback changes the owner's financial decision|
|9|Go proof contracts above replaceable device adapters|Shell-first workarounds confuse process launch with visible results|
|10|Narrow, expiring permissions independent of sandbox posture|Blanket same-origin approval extends to account changes|

Shrink the steering block in `internal/core/agent.go:945–1086`, implicit rewrites at 1759 and 2027, discovery text in `internal/tools/tool_search.go:344–359` and competing send paths in `internal/messaging/turn_message863.go:1–22`. Keep the safety checks. The [turn contract](02-turn-lifecycle.md) stands on its own.

**Owner decisions only** — scope freeze and release, authorized models and funding, profile and account, visible launches, persistent grants, isolation posture, memory retention, external data transfer, media delivery exceptions and any budget extension. Absence of consent leaves the capability unavailable.
