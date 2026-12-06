#!/usr/bin/env bash
# Runs the agent eval: each task, with and without the ImmyGo knowledge
# pack, scored by evals/score.go. See evals/README.md. It costs money.
#
#   evals/run.sh --yes [--runs N] [--task NAME] [--model M] [--budget USD] [--keep]
set -euo pipefail

repo=$(cd "$(dirname "$0")/.." && pwd)
runs=3 task="" model="" budget=1.00 yes=0 keep=0
while [[ $# -gt 0 ]]; do
	case $1 in
	--yes) yes=1 ;;
	--runs) runs=$2; shift ;;
	--task) task=$2; shift ;;
	--model) model=$2; shift ;;
	--budget) budget=$2; shift ;;
	--keep) keep=1 ;;
	*) echo "unknown argument: $1" >&2; exit 2 ;;
	esac
	shift
done

tasks=()
for t in "$repo"/evals/tasks/*/; do
	t=$(basename "$t")
	if [[ -z $task || $task == "$t" ]]; then tasks+=("$t"); fi
done
if [[ ${#tasks[@]} -eq 0 ]]; then
	echo "no task named $task" >&2
	exit 2
fi
agents=$((${#tasks[@]} * 2 * runs))

if [[ $yes != 1 ]]; then
	cat <<EOF
This eval starts $agents Claude Code agent runs (${#tasks[@]} tasks x 2 arms x $runs runs),
each capped at \$$budget (--budget), so it can cost up to \$$(awk "BEGIN{print $agents*$budget}").
Run it again with --yes to start. See evals/README.md.
EOF
	exit 1
fi

if claude plugin list 2>/dev/null | grep -A4 'immygo@' | grep -q 'enabled'; then
	echo "disable the immygo plugin first; it would leak into the without-pack arm" >&2
	exit 1
fi

# Both arms build against a copy of this checkout with the pack emptied, so
# the without arm cannot find it by reading ImmyGo's source. The with arm
# gets the pack through `immygo agent init` and --plugin-dir.
src=$(mktemp -d)
bin=$(mktemp -d)
trap 'rm -rf "$src" "$bin"' EXIT
# The CLI and the scorer are built here, once: `go run` of a path in this
# repository does not work from inside an app's module.
(cd "$repo" && go build -o "$bin/immygo" ./cmd/immygo && go build -o "$bin/score" evals/score.go)
git -C "$repo" ls-files -z | (cd "$repo" && xargs -0 cp --parents -t "$src" 2>/dev/null) || true
rm -rf "$src/AGENTS.md" "$src/.claude-plugin" "$src/evals" "$src/docs/superpowers"
find "$src/skills/immygo" "$src/skills/templates" -type f -exec truncate -s 0 {} +

results=$(mktemp)
for t in "${tasks[@]}"; do
	for arm in with without; do
		for ((r = 1; r <= runs; r++)); do
			d=$(mktemp -d)
			(cd "$d" && go mod init evalapp >/dev/null 2>&1 &&
				go mod edit -require github.com/amken3d/immygo@v0.0.0 -replace "github.com/amken3d/immygo=$src")
			args=(-p "$(cat "$repo/evals/tasks/$t/prompt.md")"
				--permission-mode acceptEdits
				--allowedTools "Bash(go *),Bash(gofmt *),Read,Write,Edit,Glob,Grep"
				--max-budget-usd "$budget" --output-format json
				--setting-sources project,local)
			if [[ -n $model ]]; then args+=(--model "$model"); fi
			if [[ $arm == with ]]; then
				(cd "$d" && "$bin/immygo" agent init >/dev/null)
				args+=(--plugin-dir "$repo")
			fi
			echo "== $t / $arm / run $r ($d)" >&2
			(cd "$d" && timeout 900 claude "${args[@]}" >"$d/.transcript.json" 2>"$d/.claude.err") || true
			"$bin/score" "$d" "$repo/evals/tasks/$t" "$arm" "$r" | tee -a "$results"
			if [[ $keep == 1 ]]; then echo "   kept $d" >&2; else rm -rf "$d"; fi
		done
	done
done

echo
awk -F'\t' -v n="$runs" '
	{ k = $1 "\t" $2; for (i = 4; i <= 7; i++) pass[k, i] += $i; keys[k] = 1
	  for (i = 4; i <= 7; i++) tot[$2, i] += $i; cnt[$2]++ }
	END {
		for (k in keys) printf "%s\t%d\t%d\t%d\t%d\n", k, pass[k, 4], pass[k, 5], pass[k, 6], pass[k, 7]
		for (a in cnt) printf "TOTAL\t%s\t%d\t%d\t%d\t%d\t(out of %d)\n", a, tot[a, 4], tot[a, 5], tot[a, 6], tot[a, 7], cnt[a]
	}' "$results" | sort | { printf 'task\tarm\tbuild\tvet\tui\tcheck\t(passes out of %s)\n' "$runs"; cat; } | column -t -s $'\t'
rm -f "$results"
