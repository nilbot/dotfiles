# Glossary

Canonical terms for the machine provisioner and repository context tooling in this project. Definitions describe domain concepts only; concrete files, packages, and formats live in [DESIGN.md](DESIGN.md).

## Language

**Harness**:
An AI coding runtime that reads repository or global instructions and discovers executable skills.
_Avoid_: client, IDE, assistant, editor

**Profile**:
A named scope of machine provisioning passed to the provisioner, selecting either machine-wide setup or configuration-only reconciliation.
_Avoid_: mode, preset, target

**Manifest**:
The declarative mapping between tracked machine configuration sources and their target locations in a user's home directory.
_Avoid_: link table, symlink config

**Chain**:
The machine-owned Git hook dispatch installation that runs repository hooks, personal hook stages, and built-in checks in order.
_Avoid_: hook shim, global hooks dir

**Stage zero**:
The minimal operating-system prerequisites installed on Linux before package-manager provisioning can run.
_Avoid_: pre-brew, bootstrap prereqs

**Bundled skill**:
A default executable workflow shipped with the repository context tool and optionally refreshed when unmodified from a prior release.
_Avoid_: built-in skill, default prompt

**Decision record**:
A durable document capturing lasting architectural or process rationale, the alternatives weighed, and the resulting consequences.
_Avoid_: spec note, agent note, ADR

**Trace**:
A chronological artifact (plan, session record, or experiment) preserved as evidence rather than current authority.
_Avoid_: journal, log
