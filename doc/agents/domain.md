# Domain docs

How the engineering skills read this repo's domain documentation when exploring the codebase.

## Before exploring, read these

- `GLOSSARY.md` at the repo root, or
- `GLOSSARY-MAP.md` at the repo root when it exists: it points at one `GLOSSARY.md` per context.
  Read each one relevant to the topic.
- `doc(s)/adr/`: read the ADRs that touch the area you are about to work in. In a multi-context
  repo, also check `src/<context>/docs/adr/` for context-scoped decisions.

If any of these files does not exist, proceed silently: don't flag its absence, and don't suggest
creating it upfront. `domain-modeling` (reached through `grill-with-docs` or
`improve-codebase-architecture`) creates them lazily when a term or a decision actually gets
resolved.

## File structure

Single-context repo (most repos):

```
/
├── GLOSSARY.md
├── doc(s)/adr/
│   ├── 0001-event-sourced-orders.md
│   └── 0002-postgres-for-write-model.md
└── src/
```

Multi-context repo (a `GLOSSARY-MAP.md` at the root):

```
/
├── GLOSSARY-MAP.md
├── doc(s)/adr/                        ← system-wide decisions
└── src/
    ├── ordering/
    │   ├── GLOSSARY.md
    │   └── docs/adr/                  ← context-specific decisions
    └── billing/
        ├── GLOSSARY.md
        └── docs/adr/
```

## Use the glossary's vocabulary

When your output names a domain concept — in a ticket title, a refactor proposal, a hypothesis, a
test name — use the term as `GLOSSARY.md` defines it, never a synonym it avoids.

A concept the glossary lacks is a signal: either you are inventing language the project does not use
(reconsider), or there is a real gap (note it for `domain-modeling`).

## Flag ADR conflicts

When your output contradicts an existing ADR, say so rather than overriding it silently:

> _Contradicts ADR-0007 (event-sourced orders), but worth reopening because…_