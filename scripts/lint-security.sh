#!/usr/bin/env sh
# Scan the git history for secrets (Gitleaks).
#
# ShellCheck already runs from `./do lint` on every script. yagit ships no
# container image, so there is no Dockerfile for Hadolint. What remains is a
# value that once lived in a commit: gitleaks reads the whole history.
#
# Prefer the gitleaks from PATH (mise installs the pin in mise.toml). On
# Linux x86-64 CI without mise, download that same release and check its
# SHA-256 before running.
#
#   scripts/lint-security.sh
#
# A value known to be made up is listed by its fingerprint in
# `.gitleaksignore`, so the same file can still be refused for a new one.
set -eu

root="$(cd -- "$(dirname "$0")/.." && pwd)"
cd "$root"

GITLEAKS_VERSION=8.30.1
GITLEAKS_SHA256=551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb

if ! command -v gitleaks >/dev/null 2>&1; then
  if [ "$(uname -s)-$(uname -m)" != "Linux-x86_64" ]; then
    echo "Install gitleaks $GITLEAKS_VERSION (mise install), or run this in CI." >&2
    exit 1
  fi
  tools="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap 'rm -rf "$tools"' EXIT
  archive="$tools/gitleaks.tgz"
  curl --fail --silent --show-error --location --proto '=https' --tlsv1.2 --output "$archive" \
    "https://github.com/gitleaks/gitleaks/releases/download/v${GITLEAKS_VERSION}/gitleaks_${GITLEAKS_VERSION}_linux_x64.tar.gz"
  echo "${GITLEAKS_SHA256}  ${archive}" | sha256sum --check --quiet
  tar --extract --gzip --file "$archive" --directory "$tools" gitleaks
  PATH="$tools:$PATH"
fi

gitleaks git --no-banner --redact --log-level=warn .
echo "Git history is clean of secrets."
