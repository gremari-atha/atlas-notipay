# Issue tracker: Local Markdown

Issues and specs for this repo live as Markdown files in `.scratch/`.

## Conventions

- One feature per directory: `.scratch/<feature-slug>/`
- Spec: `.scratch/<feature-slug>/spec.md`
- Implementation tickets: `.scratch/<feature-slug>/issues/<NN>-<slug>.md`,
  numbered from `01`, one file per ticket.
- Triage state: a `Status:` line near the top of each issue file.
  Use the role strings in `triage-labels.md`.
- Comments: append under a `## Comments` heading.

## Publishing

When a skill says "publish to the issue tracker", create the appropriate
spec or ticket file using the paths above. Create directories as needed.

## Fetching tickets

Read the file at the referenced path. If given only an issue number,
resolve it within the feature directory; ask if the feature is ambiguous.

## Wayfinding operations

Used by `/wayfinder`. The map is a file with one child file per ticket.

- Map: `.scratch/<effort>/map.md`, containing Notes, Decisions-so-far,
  and Fog.
- Child ticket: `.scratch/<effort>/issues/<NN>-<slug>.md`, numbered from
  `01`, with the question in the body.
- Type: a `Type:` line records `research`, `prototype`, `grilling`, or `task`.
- Lifecycle: wayfinding tickets use `Status: open`, `Status: claimed`,
  or `Status: resolved`.
- Blocking: a `Blocked by: NN, NN` line lists dependencies. A ticket is
  unblocked when every listed ticket is resolved.
- Frontier: choose the lowest-numbered open, unblocked, unclaimed ticket.
- Claim: set `Status: claimed` and save before starting work.
- Resolve: append the answer under `## Answer`, set `Status: resolved`,
  then append a gist and link to the map's Decisions-so-far.
