#!/bin/bash
set -e

# Script to bump version number for releases
# Usage: ./scripts/bump-version.sh [major|minor|patch]

VERSION_FILE="internal/version/version.go"
CHANGELOG_FILE="CHANGELOG.md"

# Get current version (macOS compatible)
CURRENT_VERSION=$(grep 'Version = ' "$VERSION_FILE" | sed 's/.*Version = "\(.*\)".*/\1/')

echo "Current version: $CURRENT_VERSION"

# Parse version components
IFS='.' read -r -a VERSION_PARTS <<< "$CURRENT_VERSION"
MAJOR="${VERSION_PARTS[0]}"
MINOR="${VERSION_PARTS[1]}"
PATCH="${VERSION_PARTS[2]}"

# Determine bump type (default: patch)
BUMP_TYPE="${1:-patch}"

case "$BUMP_TYPE" in
    major)
        MAJOR=$((MAJOR + 1))
        MINOR=0
        PATCH=0
        ;;
    minor)
        MINOR=$((MINOR + 1))
        PATCH=0
        ;;
    patch)
        PATCH=$((PATCH + 1))
        ;;
    *)
        echo "Invalid bump type: $BUMP_TYPE. Use major, minor, or patch."
        exit 1
        ;;
esac

NEW_VERSION="$MAJOR.$MINOR.$PATCH"
echo "New version: $NEW_VERSION"

# Update version.go
sed -i.bak "s/Version = \"$CURRENT_VERSION\"/Version = \"$NEW_VERSION\"/" "$VERSION_FILE"
rm -f "$VERSION_FILE.bak"

# Get current date
CURRENT_DATE=$(date +%Y-%m-%d)

# Prepare changelog entry placeholder
CHANGELOG_ENTRY="## [v$NEW_VERSION] - $CURRENT_DATE
### Changes
- **TODO**: Add release notes here

"

# Insert new changelog entry after the header
sed -i.bak "/^All notable changes to this project will be documented in this file./a\\
\\
$CHANGELOG_ENTRY" "$CHANGELOG_FILE"
rm -f "$CHANGELOG_FILE.bak"

echo ""
echo "Version bumped from $CURRENT_VERSION to $NEW_VERSION"
echo ""
echo "Next steps:"
echo "1. Edit $CHANGELOG_FILE and add release notes for v$NEW_VERSION"
echo "2. Review changes: git diff"
echo "3. Commit: git add -A && git commit -m \"chore: bump version to v$NEW_VERSION\""
echo "4. Create tag: git tag -a v$NEW_VERSION -m \"Release v$NEW_VERSION\""
echo "5. Push: git push && git push --tags"
echo ""
