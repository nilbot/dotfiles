# Traces

Traces are chronological evidence, never current authority. They are tracked in git and must never hold real data, secrets, or machine-specific paths.

- `sessions/` holds one record per working session, in `sessions/YYYY-MM-DD-topic/README.md`: what was asked, decided, done, and left open.
- `plans/` holds implementation plans, in `plans/YYYY-MM-DD-topic.md`: checkboxes updated during work, frozen when done.
- `experiments/` holds spikes and benchmarks, in `experiments/YYYY-MM-DD-topic/README.md`: hypothesis, method, environment, results, conclusion, and linked decision record.

Status lives in the active plan and the newest session record. Repairing a link broken by a decision record's move or deletion is the only edit allowed in a frozen plan or session record.
