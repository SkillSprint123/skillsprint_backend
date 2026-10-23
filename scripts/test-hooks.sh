#!/usr/bin/env bash
set -euo pipefail

project_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
test_root="$(mktemp -d "${TMPDIR:-/tmp}/skillsprint-hooks-test.XXXXXX")"
trap 'rm -rf "$test_root"' EXIT
message_file="$test_root/message"

for message in \
  'feat: add interview API' \
  'refactor(api): separate request DTOs' \
  'fix(auth)!: require a Bearer token' \
  'docs: обновить описание проекта' \
  'Merge branch example' \
  'Revert "previous change"' \
  'fixup! feat: add interview API'; do
  printf '%s\n' "$message" > "$message_file"
  bash "$project_dir/scripts/check-commit-msg.sh" "$message_file"
done

for message in '' 'update files' 'feat: ' 'unknown: something' 'feat: trailing space '; do
  printf '%s\n' "$message" > "$message_file"
  if bash "$project_dir/scripts/check-commit-msg.sh" "$message_file" > "$test_root/output" 2>&1; then
    printf 'Неверное сообщение принято: %s\n' "$message" >&2
    exit 1
  fi
done

fixture_dir="$test_root/repo"
mkdir -p "$fixture_dir/scripts"
git init --quiet "$fixture_dir"
cp "$project_dir/scripts/check.sh" "$fixture_dir/scripts/check.sh"
cd "$fixture_dir"
printf 'module hooksfixture\n\ngo 1.27\n' > go.mod
cat > sum.go <<'GO'
package fixture

func Sum(a, b int) int { return a + b }
GO
cat > sum_test.go <<'GO'
package fixture

import "testing"

func TestSum(t *testing.T) {
	if Sum(1, 2) != 3 {
		t.Fatal("wrong sum")
	}
}
GO
gofmt -w .
go mod edit -fmt
git add .
bash "$project_dir/.githooks/pre-commit" > "$test_root/output" 2>&1

# Use a real terminal: redirected stdout would hide accidental pager activation.
python3 - "$project_dir/.githooks/pre-commit" "$test_root" <<'PY'
import os
from pathlib import Path
import pty
import select
import shlex
import signal
import subprocess
import sys
import time

hook, test_root = sys.argv[1], Path(sys.argv[2])
marker = test_root / "pager-invoked"
pager = test_root / "pager.sh"
pager.write_text('#!/usr/bin/env bash\nprintf invoked > "$PAGER_MARKER"\ncat\n')
environment = dict(
    os.environ,
    GIT_PAGER="bash " + shlex.quote(str(pager)),
    PAGER_MARKER=str(marker),
    TERM="xterm",
)
master, slave = pty.openpty()
process = subprocess.Popen(
    ["bash", hook],
    stdin=slave,
    stdout=slave,
    stderr=slave,
    env=environment,
    start_new_session=True,
)
os.close(slave)
output = bytearray()
deadline = time.monotonic() + 60
try:
    while process.poll() is None and time.monotonic() < deadline:
        if select.select([master], [], [], 0.1)[0]:
            try:
                data = os.read(master, 65536)
            except OSError:
                break
            if not data:
                break
            output.extend(data)
    try:
        result = process.wait(timeout=2)
    except subprocess.TimeoutExpired:
        raise SystemExit("Hook завис в терминале.")
    if result:
        raise SystemExit(output.decode(errors="replace"))
    if marker.exists():
        raise SystemExit("Hook открыл pager вместо завершения проверки.")
finally:
    if process.poll() is None:
        os.killpg(process.pid, signal.SIGTERM)
        process.wait()
    os.close(master)
PY

# A bad staged file must fail even when the working copy is already formatted.
printf 'package fixture\nfunc Sum(a,b int)int{return a+b}\n' > sum.go
git add sum.go
gofmt -w sum.go
if bash "$project_dir/.githooks/pre-commit" > "$test_root/output" 2>&1; then
  echo 'Hook пропустил неотформатированную staged-версию.' >&2
  exit 1
fi

# An unstaged formatting change must not break an otherwise valid commit.
git add sum.go
printf 'package fixture\nfunc Sum(a,b int)int{return a+b}\n' > sum.go
bash "$project_dir/.githooks/pre-commit" > "$test_root/output" 2>&1
gofmt -w sum.go

# A failing staged test must fail even when its working copy is fixed.
sed 's/!= 3/!= 4/' sum_test.go > "$test_root/failing_test.go"
cp "$test_root/failing_test.go" sum_test.go
git add sum_test.go
sed 's/!= 4/!= 3/' sum_test.go > "$test_root/fixed_test.go"
cp "$test_root/fixed_test.go" sum_test.go
if bash "$project_dir/.githooks/pre-commit" > "$test_root/output" 2>&1; then
  echo 'Hook пропустил падающий staged-тест.' >&2
  exit 1
fi

echo 'Проверены названия коммитов, форматирование и тесты именно staged-версии.'
