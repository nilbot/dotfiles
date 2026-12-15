# Traces

Traces are chronological evidence, never current authority. They are tracked in git and must never hold real data, secrets, or machine-specific paths.

- `docs/traces/sessions/` holds one record per working session (`YYYY-MM-DD-topic` directory with a `README.md` inside): what was asked, decided, done, and left open.
- `docs/traces/plans/` holds implementation plans (`YYYY-MM-DD-topic.md`, with a `**Status:**` line at the top): checkboxes updated during work, frozen when done.
- `docs/traces/experiments/` holds spikes, benchmarks, and captured fixtures (`YYYY-MM-DD-topic` directory with a `README.md` inside).

Status lives in the active plan and the newest session record. Repairing a link broken by a decision record's move or deletion is the only edit allowed in a frozen plan or session record.
