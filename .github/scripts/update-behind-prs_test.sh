#!/usr/bin/env bash
# Tests for update-behind-prs.sh, with a fake `gh`. Run: .github/scripts/update-behind-prs_test.sh
# Regression: five apps were bumped together, only the first PR merged.
set -euo pipefail

dir="$(cd "$(dirname "$0")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# The fake applies no --jq: it answers with what the real filter would print.
# State: $tmp/prs, $tmp/behind/<app>, $tmp/blocked/<app>, $tmp/update (exit status, and
# whether the failing update is applied anyway).
cat > "$tmp/gh" <<'SH'
#!/usr/bin/env bash
case "$1 $2" in
  "pr list") cat "$FAKE/prs" ;;
  "issue list") cat "$FAKE/blocked/${4#deploy-blocked:}" 2>/dev/null || true ;;
  "api "*) cat "$FAKE/behind/${2##*-}" ;;
  "pr update-branch")
    echo "$3" >> "$FAKE/updated"
    read -r status applied < "$FAKE/update"
    if [ "$applied" = yes ]; then
      app="$(awk -v n="$3" '$1 == n { sub(/.*-/, "", $2); print $2 }' "$FAKE/prs")"
      echo 0 > "$FAKE/behind/$app"
    fi
    exit "$status"
    ;;
  *) echo "unexpected: gh $*" >&2; exit 1 ;;
esac
SH
chmod +x "$tmp/gh"

failures=0
# check <name> <update "status applied"> <want exit> <want updated PRs> [script args...]
check() {
  local name="$1" update="$2" want="$3" updated="$4" got=0 done_prs
  shift 4
  mkdir -p "$tmp/behind" "$tmp/blocked"
  printf '1 chore/infra-deploy-home\n2 chore/infra-deploy-habits\n3 revert/infra-deploy-pastebin-abc1234\n' > "$tmp/prs"
  echo 2 > "$tmp/behind/home"
  echo 0 > "$tmp/behind/habits"
  echo 1 > "$tmp/behind/abc1234"
  echo "$update" > "$tmp/update"
  : > "$tmp/updated"
  FAKE="$tmp" PATH="$tmp:$PATH" "$dir/update-behind-prs.sh" "$@" >/dev/null 2>&1 || got=$?
  done_prs="$(paste -sd' ' - < "$tmp/updated")"
  if [ "$got" = "$want" ] && [ "$done_prs" = "$updated" ]; then
    echo "ok   $name"
  else
    echo "FAIL $name: exit $got updated '$done_prs', want exit $want updated '$updated'"
    failures=$((failures + 1))
  fi
}

check "updates only the PRs behind main" "0 yes" 0 "1 3"
check "one branch only" "0 yes" 0 "1" chore/infra-deploy-home
check "error although applied is fine" "1 yes" 0 "1 3"
check "failed update fails, after trying the others" "1 no" 1 "1 3"

mkdir -p "$tmp/blocked"
echo 42 > "$tmp/blocked/home"
check "blocked app is left alone" "0 yes" 0 "3"

[ "$failures" = 0 ]
