# Deployment Scripts

This directory contains scripts for version management and deployment.

## Version Management Workflow

### 1. Bump Version

When you're ready to create a new release, use the version bump script:

```bash
# Bump patch version (0.4.0 -> 0.4.1)
./scripts/bump-version.sh patch

# Bump minor version (0.4.0 -> 0.5.0)
./scripts/bump-version.sh minor

# Bump major version (0.4.0 -> 1.0.0)
./scripts/bump-version.sh major
```

This script will:
- Increment the version number in `internal/version/version.go`
- Add a new entry to `CHANGELOG.md` with a TODO placeholder
- Display next steps

### 2. Update Changelog

Edit `CHANGELOG.md` and replace the TODO section with actual release notes:

```markdown
## [v0.4.1] - 2026-01-24
### Bug Fixes
- **Fixed**: Issue with data loading
- **Modified**: Improved error handling

### Features
- **Added**: New indicator for market sentiment
```

### 3. Commit Version Changes

```bash
git add -A
git commit -m "chore: bump version to v0.4.1"
```

### 4. Deploy to Production

Use the deployment script to build and deploy:

```bash
./scripts/deploy.sh
```

This script will:
- Display the current version
- Apply Kubernetes manifests
- Build the Go binary for Linux ARM64
- Build the Docker image with nerdctl
- Restart the Kubernetes deployment
- Wait for rollout to complete
- Display the application URL and next steps

### 5. Create GitHub Release

After successful deployment, create a GitHub release:

```bash
# Using gh CLI (recommended)
gh release create v0.4.1 --title "v0.4.1" --notes-file <(sed -n '/## \[v0.4.1\]/,/## \[v/p' CHANGELOG.md | head -n -1)

# Or manually at GitHub
# https://github.com/venkystays/option-info/releases/new?tag=v0.4.1
```

### 6. Push Changes and Tags

```bash
git push origin feature/your-branch-name
# After merging to main/develop:
git tag -a v0.4.1 -m "Release v0.4.1"
git push --tags
```

## Quick Reference

| Script | Purpose |
|--------|---------|
| `bump-version.sh` | Increment version number and update CHANGELOG |
| `deploy.sh` | Build and deploy to Kubernetes production |

## Version Display

The version is automatically displayed on the website footer with a link to GitHub release notes.

Location: `templates/base.html` (footer)

The version is fetched from `internal/version/version.go` and passed to the template via `handlers/home.go`.

## Notes

- Always update CHANGELOG.md with meaningful release notes
- Follow semantic versioning (MAJOR.MINOR.PATCH)
- Create GitHub releases for every production deployment
- The website footer automatically links to the GitHub release page
