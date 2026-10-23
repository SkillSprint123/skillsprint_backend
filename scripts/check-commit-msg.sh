#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || ! -f "$1" ]]; then
  echo 'Использование: bash scripts/check-commit-msg.sh <файл сообщения>' >&2
  exit 1
fi

subject=''
IFS= read -r subject < "$1" || true
subject="${subject%$'\r'}"

# Preserve Git-generated merge/revert and interactive-rebase workflows.
case "$subject" in
  Merge\ *|Revert\ \"*|fixup\!\ *|squash\!\ *|amend\!\ *) exit 0 ;;
esac

pattern='^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-zA-Z0-9_./-]+\))?(!)?: .+$'
description="${subject#*: }"
if [[ ! "$subject" =~ $pattern || -z "${description//[[:space:]]/}" || "$subject" =~ [[:space:]]$ || ${#subject} -gt 100 ]]; then
  cat >&2 <<'MESSAGE'
Название коммита должно иметь вид: type(scope): краткое описание
Scope необязателен. Заголовок — до 100 символов, без пробелов в конце.
Типы: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.
Примеры:
  feat: add interview API and Swagger
  refactor(api): separate DTOs and PostgreSQL queries
  fix(auth): reject an invalid token
MESSAGE
  exit 1
fi
