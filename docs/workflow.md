# Git Workflow Rules

## Branching Strategy
- **Feature Branches**: All new work must be done on a `feature/*` branch.
- **Develop Branch**: The integration branch. Feature branches must be merged into `develop`.
- **Main Branch**: The stable production branch.

## Merge Rules
1. **Feature -> Develop**: Feature branches are merged into `develop`.
   - **Constraint**: Do NOT auto-merge. Wait for explicit user request.
   - `git checkout develop`
   - `git merge feature/my-feature`
   - `git branch -d feature/my-feature` (ALWAYS delete after merge)
2. **Develop -> Main**: The `develop` branch is merged into `main`.
   - `git checkout main`
   - `git merge develop`
3. **Restricted Merges**:
   - **NEVER** merge a `feature/*` branch directly into `main`.
   - Only `develop` can be merged into `main`.

## Sync Policy
- Whenever a feature is merged into `develop`, `develop` must be immediately merged into `main` to keep them in sync (for this project context).
