#!/usr/bin/env bash
set -euo pipefail

project_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$project_dir"
git rev-parse --git-dir > /dev/null

current_hooks_path="$(git config --get core.hooksPath || true)"
if [[ -n "$current_hooks_path" && "$current_hooks_path" != '.githooks' ]]; then
  printf 'Уже настроен core.hooksPath=%s. Объедини существующие hooks с .githooks перед переключением.\n' "$current_hooks_path" >&2
  exit 1
fi

if [[ -z "$current_hooks_path" ]]; then
  for hook in pre-commit commit-msg; do
    existing_hook="$(git rev-parse --git-path "hooks/$hook")"
    if [[ -x "$existing_hook" ]]; then
      printf 'Найден существующий hook: %s. Объедини его с .githooks перед переключением.\n' "$existing_hook" >&2
      exit 1
    fi
  done
fi

chmod +x .githooks/pre-commit .githooks/commit-msg
git config --local core.hooksPath .githooks
echo 'Git hooks включены: проверка кода и названия коммита.'
