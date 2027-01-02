#!/usr/bin/env bash
# Merges upstream's main into the current branch (see README.md).
# UPSTREAM_URL and UPSTREAM_REF name another place to merge from (the Rex branch).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
UPSTREAM=${UPSTREAM_URL:-https://github.com/yetone/alma.git}
REF=${UPSTREAM_REF:-main}
FROM="upstream yetone/alma"
[ "$REF" = main ] || FROM=$REF
[ -z "$(git status --porcelain)" ] || { echo "commit or stash your changes first" >&2; exit 2; }

git fetch --no-tags "$UPSTREAM" "$REF"
theirs=$(git rev-parse FETCH_HEAD)
if ! git merge-base --is-ancestor "$theirs" HEAD; then
    git merge --no-edit -m "Merge $FROM ${theirs:0:9}" "$theirs" || true
    # Generated files: upstream's side now, ours again below.
    git diff --name-only --diff-filter=U -z | while IFS= read -r -d '' f; do
        case "$f" in
            *.png|*.ico|*.icns|*.strings|android-native/app/src/main/res/values*/strings.xml|ios-native/project.yml|ios-native/*/Info.plist)
                if git cat-file -e "$theirs:$f" 2>/dev/null; then git checkout --theirs -- "$f" && git add -- "$f"; else git rm -q -- "$f"; fi ;;
        esac
    done
    left=$(git diff --name-only --diff-filter=U)
    if [ -n "$left" ]; then
        printf 'resolve these, commit the merge, then run this again:\n%s\n' "$left" >&2
        exit 1
    fi
    if git rev-parse -q --verify MERGE_HEAD >/dev/null; then git commit --no-edit -q; fi
fi

python3 scripts/omalchemy/icons.py >/dev/null
python3 scripts/omalchemy/name.py >/dev/null
if [ -n "$(git status --porcelain)" ]; then
    git add -A
    git commit -qm "chore(brand): omalchemy's icons and name again after the upstream merge"
fi
echo "in step with $FROM ${theirs:0:9}"
