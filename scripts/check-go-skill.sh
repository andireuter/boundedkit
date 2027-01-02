#!/usr/bin/env bash
set -euo pipefail

unset CDPATH
cd -P "$(dirname "$0")/.."
root=$PWD
skill="$root/skills/boundedkit-go"
template="$skill/assets/templates"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GOWORK=off GOPROXY=off

fail() {
  echo "boundedkit-go: $*" >&2
  exit 1
}

expect_exit() {
  local expected=$1 actual=0
  shift
  "$@" > "$work/output" 2>&1 || actual=$?
  if [[ $actual != "$expected" ]]; then
    cat "$work/output" >&2
    fail "$* exited with $actual, expected $expected"
  fi
}

check_copy() {
  local dir=$1 expected=$2 replacement file
  replacement=$(go list -C "$dir" -m -f '{{.Replace.Path}}' github.com/andireuter/boundedkit)
  [[ $replacement == "$expected" ]] || fail "replacement in $dir is $replacement, expected $expected"
  cmp LICENSE "$dir/LICENSE"
  for file in "$template"/*.go; do
    cmp "$file" "$dir/${file##*/}"
  done
  go mod tidy -C "$dir" -diff
  go vet -C "$dir" ./...
  go run -C "$dir" . > "$work/copied"
  diff -u "$work/original" "$work/copied"
}

grep -Fxq 'name: boundedkit-go' "$skill/SKILL.md" || fail "missing skill name"
grep -Eq '^description: .+' "$skill/SKILL.md" || fail "missing skill description"
grep -Eq 'default_prompt: .*\$boundedkit-go' "$skill/agents/openai.yaml" || fail "missing skill prompt"
go mod tidy -C "$template" -diff
go mod verify -C "$template"
[[ -n $(go list -C "$template" -f '{{join .TestGoFiles " "}}' .) ]] || fail "no template tests"
go run -C "$template" . > "$work/original"

# Install the same symlink as the README, without touching the user's skills.
export CODEX_HOME="$work/codex"
mkdir -p "$CODEX_HOME/skills" "$work/projects"
ln -s "$skill" "$CODEX_HOME/skills/boundedkit-go"
helper="$CODEX_HOME/skills/boundedkit-go/scripts/copy_templates.sh"
ln -s "$root" "$work/projects/boundedkit"

# Exercise the documented setup without evaluating Markdown as a shell script.
mkdir "$work/projects/consumer"
cp scripts/consumers/go/main.go "$work/projects/consumer/"
(
  cd "$work/projects/consumer"
  awk '/^```sh$/ { setup=1; next } /^```$/ && setup { exit } setup' "$skill/SKILL.md" |
    while read -r tool command operation argument; do
      [[ $tool == go && $command == mod && ( $operation == init || $operation == edit ) ]] ||
        fail "expected a go mod command in the setup example"
      go mod "$operation" "$argument"
    done
  [[ -f go.mod ]] || fail "setup did not create a module"
  go mod tidy -diff
  go run .
)

example="$work/projects/go-example"
"$helper" "$example"
check_copy "$example" ../boundedkit
go test -C "$example" -race -count=1 ./...

expect_exit 64 "$helper"
expect_exit 64 "$helper" ""
expect_exit 64 "$helper" "$work/one" "$work/two"
mkdir "$work/existing"
echo "keep" > "$work/existing/main.go"
expect_exit 73 "$helper" "$work/existing"
expect_exit 73 "$helper" "$work/existing/main.go"
grep -Fxq keep "$work/existing/main.go" || fail "overwrote an existing file"
ln -s "$work/missing" "$work/dangling"
expect_exit 73 "$helper" "$work/dangling"
[[ -L "$work/dangling" && ! -e "$work/missing" ]] || fail "modified a dangling link"

# A failed go mod edit must leave the destination available for a retry.
mkdir "$work/bin"
printf '#!/bin/sh\nexit 42\n' > "$work/bin/go"
chmod +x "$work/bin/go"
expect_exit 42 env PATH="$work/bin:$PATH" "$helper" "$work/retry"
[[ ! -e "$work/retry" ]] || fail "created a partial copy after a failed module edit"

# A copied skill has no checkout of its own. Only a sibling can supply the module.
mkdir -p "$work/detached/skills"
cp -R "$skill" "$work/detached/skills/boundedkit-go"
detached="$work/detached/skills/boundedkit-go/scripts/copy_templates.sh"
expect_exit 66 "$detached" "$work/absent"
[[ ! -e "$work/absent" ]] || fail "created a broken copy without a checkout"
"$detached" "$work/projects/detached"
check_copy "$work/projects/detached" ../boundedkit

# Exercise a relative destination with spaces under a different workspace.
foreign="$work/other workspace"
mkdir "$foreign"
(
  cd "$foreign"
  unset GOWORK
  go mod init example.com/unrelated
  go work init .
  cp go.work "$work/before.work"
  "$helper" "-new example"
)
check_copy "$foreign/-new example" "$root"
cmp "$work/before.work" "$foreign/go.work"
echo "Go skill and copied examples passed."
