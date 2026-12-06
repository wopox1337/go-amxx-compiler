#!/usr/bin/env bash
# Create missing roadmap milestones and assign the existing roadmap issues.
# Requires GitHub CLI (gh), jq, and an authenticated account with Issues write access.
set -euo pipefail

repo="wopox1337/go-amxx-compiler"
mode="${1:---dry-run}"
case "$mode" in
  --dry-run|--apply) ;;
  *) echo "Usage: bash scripts/sync-roadmap-milestones.sh [--dry-run|--apply]" >&2; exit 2 ;;
esac
[[ $# -le 1 ]] || { echo "Unexpected arguments" >&2; exit 2; }
command -v gh >/dev/null
command -v jq >/dev/null
gh auth status >/dev/null 2>&1

titles=(
  "M1 — Compiler Correctness"
  "M2 — Core & SDK"
  "M3 — Shared Syntax Infrastructure"
  "M4 — Formatter"
  "M5 — Linter"
  "M6 — AMXX-aware Analysis"
  "M7 — Modern Builds"
  "M8 — Bytecode Optimization"
  "M9 — Integrations"
)
first=(10 14 18 22 26 30 34 37 41)
last=(13 17 21 25 29 33 36 40 44)

milestones=$(gh api --paginate --slurp "repos/$repo/milestones?state=all&per_page=100" | jq 'add // []')
issues=$(gh api --paginate --slurp "repos/$repo/issues?state=all&per_page=100" | jq 'add // [] | map(select(has("pull_request") | not))')

# Validate every epic and task before making any change. Never reassign
# an issue already assigned to an unrelated milestone.
for i in "${!titles[@]}"; do
  title="${titles[$i]}"
  epic=$((i + 1))
  count=$(jq --arg title "$title" '[.[] | select(.title == $title)] | length' <<<"$milestones")
  [[ "$count" -le 1 ]] || { echo "Ambiguous milestone: $title" >&2; exit 1; }
  for n in "$epic" $(seq "${first[$i]}" "${last[$i]}"); do
    item=$(jq -c --argjson n "$n" '.[] | select(.number == $n)' <<<"$issues")
    [[ -n "$item" ]] || { echo "Missing issue #$n" >&2; exit 1; }
    current_title=$(jq -r '.title' <<<"$item")
    [[ "$current_title" == "[M$epic] "* ]] || { echo "Unexpected title for #$n: $current_title" >&2; exit 1; }
    current_milestone=$(jq -r '.milestone.title // empty' <<<"$item")
    if [[ -n "$current_milestone" && "$current_milestone" != "$title" ]]; then
      echo "Conflict: #$n is already assigned to '$current_milestone'" >&2
      exit 1
    fi
  done
done

for i in "${!titles[@]}"; do
  title="${titles[$i]}"
  epic=$((i + 1))
  number=$(jq -r --arg title "$title" '.[] | select(.title == $title) | .number' <<<"$milestones")
  if [[ -z "$number" ]]; then
    echo "Create milestone: $title"
    if [[ "$mode" == "--apply" ]]; then
      number=$(gh api --method POST "repos/$repo/milestones" -f title="$title" -f description="Roadmap tracking epic #$epic. See ROADMAP.md." --jq '.number')
    fi
  else
    echo "Reuse milestone #$number: $title"
  fi
  for n in "$epic" $(seq "${first[$i]}" "${last[$i]}"); do
    current=$(jq -r --argjson n "$n" '.[] | select(.number == $n) | .milestone.number // empty' <<<"$issues")
    if [[ -n "$number" && "$current" == "$number" ]]; then
      echo "  #$n already assigned"
      continue
    fi
    echo "  Assign #$n"
    if [[ "$mode" == "--apply" ]]; then
      gh api --method PATCH "repos/$repo/issues/$n" -F milestone="$number" --silent
    fi
  done
done
echo "Finished ($mode)."
