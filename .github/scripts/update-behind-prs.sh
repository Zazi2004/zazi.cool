#!/usr/bin/env bash
# Usage: update-behind-prs.sh [branch]
# Updates the deployment PRs (bumps and rollbacks) that are behind main. The `main` ruleset
# requires an up-to-date branch and auto-merge never updates it, so without this the first
# merge of several deployment PRs leaves the others open forever. With [branch], only that
# PR is considered. GH_TOKEN must be able to trigger workflows (not GITHUB_TOKEN),
# otherwise the updated PR gets no checks.
set -euo pipefail

only="${1:-}"
failures=0

behind_by() {
  gh api "repos/{owner}/{repo}/compare/main...$1" --jq .behind_by
}

# Only PRs of this repository with auto-merge enabled: the others wait for a human.
prs="$(gh pr list --base main --state open --limit 100 \
  --json number,headRefName,isCrossRepository,autoMergeRequest \
  --jq '.[] | select((.isCrossRepository | not) and .autoMergeRequest != null)
        | select(.headRefName | test("^(chore|revert)/infra-deploy-"))
        | "\(.number) \(.headRefName)"')"

while read -r number branch; do
  [ -n "$number" ] || continue
  [ -z "$only" ] || [ "$branch" = "$only" ] || continue

  # A blocked app must not receive a pending bump. Its rollback PR still has to merge.
  if [[ "$branch" == chore/infra-deploy-* ]]; then
    app="${branch#chore/infra-deploy-}"
    blocked="$(gh issue list --label "deploy-blocked:$app" --state open --json number --jq '.[0].number // empty')"
    if [ -n "$blocked" ]; then
      echo "::warning::PR #$number: bumps of $app are paused (issue #$blocked), not updating"
      continue
    fi
  fi

  behind="$(behind_by "$branch")"
  if [ "$behind" = 0 ]; then
    echo "PR #$number is up to date"
    continue
  fi

  echo "PR #$number is $behind commit(s) behind main, updating"
  # GitHub can report an error although the update was applied: trust the branch, not the
  # exit status.
  if ! gh pr update-branch "$number" && [ "$(behind_by "$branch")" != 0 ]; then
    echo "::error::could not update PR #$number"
    failures=$((failures + 1))
  fi
done <<<"$prs"

[ "$failures" = 0 ]
