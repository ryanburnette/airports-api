#!/bin/sh
set -eu

g_pages="repos/$GITHUB_REPOSITORY/pages"
g_cycle=$(jq -er 'first(.[]).cycle' airport-data/charts.json)
g_subject="data: refresh FAA charts for cycle $g_cycle"
g_head=$(git rev-parse HEAD)
g_previous=$(git log -1 --format=%s)

fn_build_status() {
   gh api "$g_pages/builds/latest" --jq 'if .commit == "'"$g_head"'" then .status else "pending" end'
}

if git diff --quiet -- airport-data/charts.json; then
   # Recover if a previous run pushed successfully but publication failed.
   [ "$g_previous" = "$g_subject" ] || exit 0
   g_status=$(fn_build_status)
   [ "$g_status" != built ] || exit 0
fi

g_source=$(gh api "$g_pages" --jq '[.build_type, .source.branch, .source.path] | join(" ")')
if [ "$g_source" != "legacy gh-pages /" ]; then
   echo "Unexpected Pages source: $g_source" >&2
   exit 1
fi

if ! git diff --quiet -- airport-data/charts.json; then
   git add -u -- airport-data/charts.json icao
   git diff --cached --check
   git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' commit -qm "$g_subject"
   git push origin HEAD:refs/heads/gh-pages
   g_head=$(git rev-parse HEAD)
fi

# Pushes authenticated with GITHUB_TOKEN do not trigger branch-based Pages builds.
gh api --method POST "$g_pages/builds" --silent
for g_try in $(seq 1 30); do
   sleep 10
   g_status=$(fn_build_status)
   echo "Pages build for $g_head ($g_try/30): $g_status"
   case "$g_status" in
      built) exit 0 ;;
      errored) exit 1 ;;
   esac
done
echo "Timed out waiting for Pages to build $g_head" >&2
exit 1
