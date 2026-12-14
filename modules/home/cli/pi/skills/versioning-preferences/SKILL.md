---
name: versioning-preferences
description: Load before using git or jj.
---

# Versioning preferences

- Prefer `jj` over `git` in repositories, including colocated repositories.
- After editing files in a Jujutsu repository, run `jj st` so new files are picked up.
- Use `jj diff` and `jj log` to inspect changes and history.
- Initialize new repositories with `jj`. Do not convert an existing Git repository without asking.

## Commits

- Follow Conventional Commits.
- Each commit must contain related changes and leave the project in a working state. Run relevant checks before committing and report any that could not be run.
- When asked to commit, inspect the working copy first and avoid including unrelated changes.
