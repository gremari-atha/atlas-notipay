# Domain Docs

## Layout

This repo uses a single context:

- `GLOSSARY.md` at the repo root defines domain vocabulary.
- `docs/adr/` contains architectural decision records.

## Before exploring

Read `GLOSSARY.md` and any ADRs relevant to the area being explored.

If these files are absent, proceed silently. The `/domain-modeling`
skill creates them lazily when terms or decisions are resolved.

## Use the glossary's vocabulary

Use glossary terms when naming domain concepts in issues, proposals,
hypotheses, and tests. Follow any explicit guidance about synonyms.

If a needed concept is missing, reconsider whether it belongs in the
domain or note the vocabulary gap for `/domain-modeling`.

## Flag ADR conflicts

If a proposal contradicts an existing ADR, explicitly identify the
decision and explain why it is worth reopening.
