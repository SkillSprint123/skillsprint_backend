#!/usr/bin/env bash
set -euo pipefail

# The optional directory allows pre-commit to validate the staged snapshot.
project_dir="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
cd "$project_dir"

if [[ ! -f go.mod ]]; then
  echo 'Не найден go.mod в проверяемой версии проекта.' >&2
  exit 1
fi

echo 'Проверка форматирования Go...'
unformatted_files="$(gofmt -l .)"
if [[ -n "$unformatted_files" ]]; then
  printf '%s\n' "$unformatted_files" >&2
  echo 'Выполни make fmt и снова добавь исправленные файлы через git add.' >&2
  exit 1
fi

if ! go mod edit -print | cmp -s go.mod -; then
  echo 'go.mod нужно отформатировать: выполни make fmt и git add go.mod.' >&2
  exit 1
fi

echo 'Запуск тестов без PostgreSQL...'
# Integration tests remain an explicit separate command, even if the caller
# happens to have TEST_DATABASE_URL set in their environment.
TEST_DATABASE_URL= go test ./...

echo 'Запуск go vet...'
go vet ./...
