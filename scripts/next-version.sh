#!/usr/bin/env bash
# Prints the next version tag (vX.Y.Z) for a semver level, based on the latest
# vX.Y.Z tag in the repository. Go modules are versioned by git tags, so there
# is no version file to rewrite.
# Usage: scripts/next-version.sh <patch|minor|major>
set -euo pipefail

level="${1:-}"
latest=$(git tag --list 'v[0-9]*.[0-9]*.[0-9]*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n1 || true)

# No release yet: the first one is v0.1.0 whatever the level.
case "$level" in patch | minor | major) ;; *) echo "Invalid level: $level" >&2; exit 1 ;; esac
if [ -z "$latest" ]; then
  echo "v0.1.0"
  exit 0
fi

IFS=. read -r major minor patch <<<"${latest#v}"
case "$level" in
  major) major=$((major + 1)); minor=0; patch=0 ;;
  minor) minor=$((minor + 1)); patch=0 ;;
  patch) patch=$((patch + 1)) ;;
esac
# Go requires a /vN module path suffix from v2, which this module does not have.
if [ "$major" -ge 2 ]; then
  echo "Refusing v$major.x: change the module path to .../v$major first." >&2
  exit 1
fi
echo "v$major.$minor.$patch"
