#!/usr/bin/env sh
# Validate a commit message file against Conventional Commits 1.0.0
# https://www.conventionalcommits.org/en/v1.0.0/
#
# Usage: validate-conventional-commit.sh <path-to-commit-msg-file>
#
# The same grammar `./do version` and the Commits workflow expect. Squash
# merging makes the pull request title the commit header on main, so CI
# checks the title with this script too.
set -eu

msg_file="${1:-}"
if [ -z "$msg_file" ] || [ ! -f "$msg_file" ]; then
  echo "usage: $0 <commit-msg-file>" >&2
  exit 2
fi

# Strip comment lines (# ...) that git may leave in the message file.
subject="$(
  grep -v '^#' "$msg_file" | sed '/./,$!d' | head -n 1 | tr -d '\r'
)"

if [ -z "$subject" ]; then
  echo "error: empty commit message" >&2
  exit 1
fi

# git's own merge and autosquash subjects are not ours to reword. Its
# `Revert "…"` is refused like any other: `./do version` releases on
# `revert:` alone, so a revert merged under git's wording would publish
# nothing.
case "$subject" in
  "Merge "* | "fixup! "* | "squash! "*) ;;
  *)
    # <type>[optional scope][optional !]: <description>, with the types
    # `./do version` reads. The description is not empty and ends without
    # a period.
    if ! printf '%s\n' "$subject" | grep -Eq \
      '^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-zA-Z0-9][a-zA-Z0-9._/-]*\))?(!)?: [^[:space:]].*$'; then
      cat >&2 <<'EOF'
error: commit message does not follow Conventional Commits 1.0.0

  <type>[optional scope][optional !]: <description>

Allowed types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert

Examples:
  feat(graph): draw cut lines across lanes
  fix(api): return the allowed root without a discover walk
  ci(security): add CodeQL for Go and the web UI

Spec: https://www.conventionalcommits.org/en/v1.0.0/
EOF
      echo >&2
      echo "got: $subject" >&2
      exit 1
    fi

    if printf '%s\n' "$subject" | grep -Eq '\.$'; then
      echo "error: subject must not end with a period" >&2
      echo "got: $subject" >&2
      exit 1
    fi

    # A squash appends " (#<n>)" to the title. Ninety-three characters
    # leave room for it under the hundred the lines below are held to.
    if [ "${#subject}" -gt 93 ]; then
      echo "error: header must be at most 93 characters" >&2
      echo "got (${#subject}): $subject" >&2
      exit 1
    fi
    ;;
esac

# The lines under the header, at most 100 characters each. A line that
# holds an address is left whole.
long="$(
  grep -v '^#' "$msg_file" | sed '/./,$!d' | tail -n +2 | tr -d '\r' |
    grep -v '://' | awk 'length($0) > 100' | head -n 1
)"
if [ -n "$long" ]; then
  echo "error: a line under the header must be at most 100 characters" >&2
  echo "got (${#long}): $long" >&2
  exit 1
fi

exit 0
