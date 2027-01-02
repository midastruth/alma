# omalchemy: what this fork changes, and how it follows upstream

This is a fork of [yetone/alma](https://github.com/yetone/alma) that stays in
step with it. Changes of its own are kept small, and beside upstream's code
rather than in it, so that upstream keeps merging.

| Change | Where |
| --- | --- |
| App icons | `icons.py` draws them from `icon.svg` over upstream's files |
| Name, desktop and Web UI | `desktop-native/internal/i18n/brand.go`, set in `main.go` and `main_js.go`; `cmd/almapack/brand.go` for the packages |
| Name, iOS and Android | `name.py` rewrites the translations, labels and plists |
| Rex beside Herdr | Not written here: it comes from the branch `claude/project-thread-vo8e5e`, upstream plus Rex only, meant for a PR to upstream (`server-go/internal/herdr/rex*.go` and hooks). Change Rex there, never here. `ALMA_REX=0` turns it off, `ALMA_REX_SOCKET` names another server. Not on Windows. `rex_live_test.go` drives a real Rex: run it after Rex updates |
| Updates | A package has no update feed unless `ALMA_UPDATE_URL` names one: upstream's would install Alma over it |

Ids, paths, the `alma` command, the bundle and the data folder keep
upstream's names.

## Following upstream

Until upstream has Rex, in two steps. First upstream goes into the Rex branch
(a plain `git merge`; test and push it), then that branch goes into this one:

    UPSTREAM_URL=https://github.com/midastruth/alma.git \
    UPSTREAM_REF=claude/project-thread-vo8e5e scripts/omalchemy/sync.sh

Afterwards `git diff <rex branch> HEAD -- server-go` is empty. Once upstream
has merged Rex, drop the first step and run it alone:

    scripts/omalchemy/sync.sh

It merges, takes upstream's side of the generated files
(icons, mobile texts) and draws and writes them again. Any other conflict is
left for a person or an agent to resolve; run it again once that is committed.
