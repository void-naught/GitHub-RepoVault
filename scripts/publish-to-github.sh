#!/usr/bin/env bash
set -euo pipefail

command -v gh >/dev/null || { echo 'GitHub CLI (gh) is required.' >&2; exit 1; }
gh auth status >/dev/null
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || git init -b main
if git remote get-url origin >/dev/null 2>&1; then
  echo 'An origin remote already exists; refusing to overwrite it.' >&2
  exit 1
fi
gh_login=$(gh api user --jq .login)
gh_id=$(gh api user --jq .id)
git config user.name "$(gh api user --jq '.name // .login')"
git config user.email "${gh_id}+${gh_login}@users.noreply.github.com"
git add .
git diff --cached --quiet && { echo 'No staged changes to publish.'; exit 1; }
git commit -m 'Initial RepoVault alpha scaffold'
gh repo create void-naught/RepoVault --public --source=. --remote=origin --push
printf '\nPublished: https://github.com/void-naught/RepoVault\n'
