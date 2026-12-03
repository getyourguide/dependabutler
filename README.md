# dependabutler

<img alt="dependabutler logo" src="dependabutler.png" style="width:48px"/>

Automatically create or update the `dependabot.yml` config file of GitHub repositories, based on manifest files present.


## Installation

```
go install github.com/getyourguide/dependabutler/cmd/dependabutler@latest
```

## Usage

### Configuration file
The default configuration file name is `dependabutler.yml`. Use `dependabutler-sample.yml` as a starting point and for reference.

### Rewriting dependabot.yml
When dependabutler changes a `dependabot.yml`, it writes the whole file again. Every key is kept, including keys
dependabutler does not know, which are written after the known ones of the same section. Update entries are sorted by
ecosystem and directory. A directory listed in `directories` that no longer exists is removed, like an entry whose
`directory` no longer exists. If a directory cannot be checked, for example because of a GitHub server error, nothing
is removed: the repository is skipped and counted as failed. Groups keep the order they are written in, since
Dependabot puts a dependency in the first group it matches. Strings keep the quotes they have in the file. Other
strings that need quotes get double quotes, or single quotes when they contain more double quotes, as Prettier does.
Comments stay with the key or list item they are written next to, also when the entry moves. Update entries are told
apart by ecosystem, directories and target branch, so the comments of an entry whose directories change, for example by
directory grouping, are dropped, like those of a removed key or item and of identical items in one list. Each dropped
comment is logged as a warning.
Blank lines are not kept.

### Groups
`update-defaults` and `update-overrides` can set `groups` for new update entries. The groups of an override replace the
default groups as a whole:

```yaml
update-defaults:
  groups:
    minor-patch: {patterns: ["*"], update-types: [minor, patch]}
update-overrides:
  npm:
    groups:
      minor-patch: {patterns: ["*"], update-types: [minor, patch]}
      development-major: {dependency-type: development, update-types: [major]}
```

Keys of a group that dependabutler does not know are dropped with a warning, so a typo is not written into every
repository. The configuration file is rejected when:
- a group has `dependency-type` in `update-defaults`, or in `update-overrides` of an ecosystem other than bundler,
  composer, maven, mix, npm and pip, which Dependabot supports it for;
- a group matching every dependency (`patterns: ["*"]` and nothing else) comes before another group that applies to the
  same updates: Dependabot puts a dependency in the first group it matches, so the later group would stay empty;
- a group has `only-if-used` in `update-defaults`, in `update-overrides` of an ecosystem the dependency graph does not
  cover, like docker or terraform, or without `patterns`.

A group with `only-if-used: true` is added only to repositories that have a dependency of the ecosystem matching its
`patterns` and none of its `exclude-patterns`. As in Dependabot, `*` matches any characters, including `/`, and case is
ignored. This keeps a group for one family of dependencies out of the repositories that do not use them:

```yaml
update-overrides:
  github-actions:
    groups:
      shared-actions: {patterns: ["my-org/actions*"], only-if-used: true}
      minor-patch: {patterns: ["*"], update-types: [minor, patch]}
```

- The dependencies are read from the repository's dependency graph, with one API call per repository, and only when a
  group has `only-if-used`. When the call fails, the repository is skipped and counted as failed. The dependency graph
  also lists indirect dependencies, so a dependency the repository only pulls in through another one counts as well.
- `only-if-used` is not written to `dependabot.yml`. New entries get the group when it is used. Existing entries gain or
  lose it as the dependencies change only with `groups` in `enforce`.
- With `stable-group-prefixes`, groups are numbered by their place in the configuration file, so a group keeps its
  prefix whether or not the groups before it are used.
- Local mode does not read the dependency graph: it leaves these groups out of new entries and does not enforce the
  groups of existing ones, with a warning.

### Ignoring dependencies
`update-defaults` and `update-overrides` can set `ignore` for new update entries, with the keys of Dependabot's
`ignore`: `dependency-name`, which is required, `versions` and `update-types`. The items of an override replace the
default items as a whole:

```yaml
update-overrides:
  docker:
    ignore:
      - dependency-name: "my-org/base-*"
      - dependency-name: "legacy-image"
        update-types: ["version-update:semver-major"]
```

This is for dependencies that another tool or team updates. How Dependabot applies `ignore` to its security updates is
described in Dependabot's documentation. Keys of an item that dependabutler does not know are dropped with a warning.
The configuration file is rejected when an item:
- has no `dependency-name`;
- repeats an earlier item of the same list;
- has a `dependency-name` of only `*` and neither `versions` nor `update-types`, because it would ignore every
  dependency of the ecosystem in every repository.

With `ignore` in `enforce`, existing entries get the configured items they lack. Unlike `schedule`, `cooldown`,
`open-pull-requests-limit` and `groups`, `ignore` is added to and not replaced as a whole, because repositories add
ignore items of their own. An item counts as present when an existing item has the same `dependency-name`, `versions`
and `update-types`, in the same order. Quotes and the order of the keys do not matter. An item for the same dependency
with other `versions` or `update-types` is a different item, so the configured one is added next to it. Items are never
removed, so taking an item out of the configuration file does not take it out of the repositories. A repository that
needs Dependabot to keep updating such a dependency can be listed in the `exceptions-file` for the field `ignore`: it is
then not enforced, and new entries still get the items. In a repository with `directory-grouping` global, a new
directory joins an existing entry whatever ignore items that entry has.

### Directory grouping
In a repository with several directories for the same ecosystem, `directory-grouping` chooses how they are split into
update entries:

- `global`: one entry for all directories (`directories:`), so each group gets one pull request for all of them.
- `per-app`: one entry per directory, so each group gets one pull request per directory.

```yaml
directory-grouping:
  default: global
  property: dependabot-grouping   # optional custom property of a repository, with the value global or per-app
```

- A repository uses the value of its custom property if that is a mode, otherwise `default`. Teams can switch their
  repository in its settings. The property is read with one API call per repository, which needs read access to custom
  properties; if it cannot be read, the repository is skipped and counted as failed. In local mode, `default` is used.
- In `global` mode, the directory of a new manifest is added to an entry of its ecosystem whose settings are the same
  as those of a new entry, apart from directories and registries. If there is none, it gets its own entry.
- Existing entries are changed only when `enforce` lists `directory-grouping`. In `global` mode, entries of an
  ecosystem that have the same settings apart from directories and registries are merged, and their registries are
  combined. Entries with other differences, for example in `ignore`, `commit-message` or `target-branch`, stay
  separate. In `per-app` mode, entries with several directories are split into one entry per directory, unless another
  entry already has one of those directories; directories with a glob pattern are left as they are.

### Schedule slots
With `schedule-slots` in the configuration file, new update entries do not get the `schedule` of `update-defaults`.
Each repository gets its own slot instead, so that Dependabot does not run for all repositories at the same time:

```yaml
schedule:
  interval: cron
  cronjob: "0 4 * * 2,5"
  timezone: Europe/Berlin
```

A repository runs `runs-per-week` times a week (2 by default) at the same hour, on days from `days` (Monday to Friday
by default), spread over them as evenly as they divide. With the defaults, the pairs are Monday and Thursday, Tuesday
and Friday, Wednesday and Monday, Thursday and Tuesday, Friday and Wednesday. Every day is used equally often, so every
day gets about the same number of repositories.

```yaml
schedule-slots:
  salt: "01J9Z3K4M5N6P7Q8R9S0T1V2W3"
  windows:
    - name: daytime
      hours: [10, 11, 13, 14, 15]
      timezone: Europe/Berlin
      rulesets: [critical-services]
      repos-file: daytime-repos.txt
    - name: night
      hours: [2, 3, 4, 5, 6, 7, 8]
      days: [monday, tuesday, wednesday, thursday, friday]  # the default
      runs-per-week: 2                                      # the default
      timezone: Europe/Berlin
```

- A repository uses the first window that selects it: an active ruleset in `rulesets` applies to it, or `repos-file`
  lists it. The last window has neither and holds every other repository.
- Use `rulesets` to reuse a grouping the organization already has: a new repository is picked up as soon as the ruleset
  applies to it. Rulesets of the repository itself count too, so a repository admin can put their repository in a
  window by creating an active ruleset with that name. Use `repos-file` for a list kept by hand.
- `repos-file` is relative to the configuration file and lists one repository name per line. Blank lines are skipped.
- Rulesets are read with one API call per repository, only when they can change its window: not for a repository that a
  `repos-file` already places before them. If they cannot be read, the repository is skipped and counted as failed,
  rather than placed in the wrong window. In local mode rulesets are not read, and the repository name is `repo`, or the
  name of `dir` if `repo` is not set.
- Each repository gets a fixed slot, a day and an hour of its window, based on its name and `salt`. Adding or removing
  repositories does not move the others; changing the salt reshuffles all of them. Names match regardless of case, in
  `repos-file` too. The spread is not perfectly even: to reduce the busiest slot, try a few salts against the real
  repository names once, and keep the best.
- `days` are weekday names in lower case. `runs-per-week` is at most the number of days; 0 or unset means 2.
- Unknown keys under `schedule-slots` are rejected, so a typo cannot quietly put a repository in another window.
- Only new update entries get a slot. A schedule set in `update-overrides` is ignored for them, with a warning.
  Existing entries keep their schedule.

### Enforcing settings on existing entries
By default, dependabutler applies the settings of the configuration file only to update entries it creates. With
`enforce`, it also sets the listed fields of existing entries to the value a new entry of the same ecosystem would get:
`update-defaults`, then `update-overrides`, then the schedule slot. The exception is `ignore`: an entry keeps its own
items and gets the configured ones added, see "Ignoring dependencies".

```yaml
enforce:
  fields: [schedule, cooldown, open-pull-requests-limit]
  exceptions-file: enforce-exceptions.yml
  repos-file: enforce-repos.txt
```

- `fields` can hold `schedule`, `cooldown`, `open-pull-requests-limit`, `groups`, `ignore` and `directory-grouping`.
  Each field is replaced as a whole, so a `cooldown` also gets the configured `include` and `exclude` lists, except
  `ignore`, which only gets the items it lacks, see "Ignoring dependencies". Every other key is left as it is.
  `directory-grouping` merges or splits entries as described in "Directory grouping".
- An entry is changed only if a field differs, or an ignore item is missing, so a repository that already matches gets
  no pull request.
- `exceptions-file` lists repositories that keep their own values for some fields. `repo`, `fields`, `reason` and
  `owner` are required:
  ```yaml
  - repo: some-repo
    fields: [cooldown]
    reason: why the repository needs its own values
    owner: the team responsible for it
  ```
- `repos-file` limits enforcement to the listed repositories, one per line, for example to roll it out in steps. Without
  it, every repository is enforced. Other changes, like new update entries, still apply to every repository.
- Both files are relative to the configuration file. Repository names match regardless of case.
- Each enforced field needs a value to enforce: the schedule needs `schedule-slots` or a `schedule` in
  `update-defaults`; the cooldown, the open pull request limit and the groups need theirs in `update-defaults`; the
  ignore needs items in `update-defaults` or in an `update-overrides` entry; `directory-grouping` needs its block. When
  the cooldown is enforced, `update-missing-cooldown-settings` does not fill in its missing fields.

The pull request lists the enforced settings. When they are the only change, `pull-request-parameters` can set its own
title, commit message and a note, for example to explain why and how to request an exception:

```yaml
pull-request-parameters:
  enforce-pr-title: "[dependabutler] apply the default dependabot settings"
  enforce-commit-message: "[dependabutler] apply the default dependabot settings"
  enforce-pr-note: |
    These settings follow the defaults. To keep your own, add the repository to the exceptions file.
```

The note is added to every pull request that enforces settings. The title is set only when the pull request is created:
an open dependabutler pull request keeps its title when enforced settings are added to it.

### Closing stale pull requests
A dependabutler pull request goes stale when `dependabot.yml` on the default branch no longer needs an update, for
example because the configuration changed or the repository was fixed by hand. Merging it would put back what an
earlier run wanted. With `close-stale-prs`, dependabutler closes such a pull request with a comment when the repository
needs no update:

```yaml
pull-request-parameters:
  close-stale-prs: true
```

- Only a pull request on a branch dependabutler names (`branch-name`, with the random suffix if that is on) whose
  commits are all authored and committed by `author-email` is closed. A pull request someone else pushed to, or whose
  commits someone amended or rebased, is left open, and so is one opened before `branch-name` or
  `branch-name-random-suffix` changed.
- A pull request is also left open when not all of its commits can be checked (GitHub lists at most 250), when the
  file tree of the repository is truncated by GitHub, since manifests may be missed, or when a file of the repository
  cannot be read, since a needed change may be missed.
- The branch is kept, so the pull request can be reopened.
- A repository whose `dependabot.yml` cannot be parsed is skipped, and its pull request is left open.
- Each repository that needs no update takes one more API call. An open pull request takes at least two more to check
  it (one per 100 commits), and two more to close it.
- In log-only mode, the pull request is only logged.

### Pull request description note
`pr-description-note` adds free-form Markdown to the end of the description of every pull request dependabutler creates
or updates, including those that only reset enforced settings. For example, it can tell owners how to get the
Dependabot pull requests that follow merged automatically:

```yaml
pull-request-parameters:
  pr-description-note: |
    Dependabot opens pull requests for the entries in this file. Set up auto-merge so they do not pile up.
```

Without it, nothing is added.

### Parameters

| parameter           | mandatory | default             | description                                   |
|---------------------|-----------|---------------------|-----------------------------------------------|
| mode                | yes       | local               | local, remote or report                       |
| configFile          | yes       | dependabutler.yml   | yml file holding the config for the tool      |
| execute             | yes       | false               | true: create PR / write file; false: log-only |
| dir                 | ¹         | *current directory* | directory containing repositories             |
| org                 | ²         |                     | organisation name on GitHub                   |
| repo                | ³         |                     | name of the repository to scan; in local mode, the name used for schedule slots |
| repoFile            | ³         |                     | file containing repositories, one per line    |
| stable-group-prefixes | no      | true                | ensures group names have numeric prefixes (01_, 02_, etc.), numbered in the order the groups are written |
| update-missing-cooldown-settings | no | true          | update existing manifests adding default settings |

¹ mandatory for local mode  
² mandatory for remote and report mode  
³ one of `repo` and `repoFile` required for remote and report mode (if both are set, `repo` takes precedence)

### GitHub API Rate Limits

GitHub enforces API rate limits (e.g. 5000 requests per hour), and each repository takes several API calls. The
remaining budget is read from the `X-RateLimit-*` headers of the API responses dependabutler already receives, so no
configuration is needed. When the budget is used up or a call is rejected, dependabutler waits until the reset time
reported by GitHub; a repository that ran into the limit halfway through is retried once after the reset.

The `GET /rate_limit` endpoint is deliberately not used: it has been observed reporting an untouched budget
(`used=0`, `remaining=5000`) with a reset sliding along with wall-clock time, while the counter enforced on the same
token's other requests had already been spent. GitHub's documentation also recommends the response headers over that
endpoint.


### Local Mode

Scan a local directory and write the `dependabot.yml` file back.

Examples:

- `dependabutler`  
  scan the current directory, log-only mode

- `dependabutler -execute=true`  
  scan the current directory and write `.github/dependabot.yml`

- `dependabutler -dir=/home/joe/myproject/ -configFile=/home/joe/dependabutler.yml -execute`  
  scan `/home/joe/myproject` and write `/home/joe/myproject/.github/dependabot.yml`, using config in `/home/joe/dependabutler.yml`


### Remote Mode
Scan a repo on GitHub using the API, and create a pull request for the `dependabot.yml` file.
For remote mode, a GitHub API token is required. It must be provided as an environment variable named `GITHUB_TOKEN`.

Examples:

- `dependabutler -mode=remote -org=acme -repo=myproject`  
  scan github.com/acme/myproject, log-only mode

- `dependabutler -mode=remote -org=acme -repo=myproject -execute=true`
  scan github.com/acme/myproject and create a PR if needed

- `dependabutler -mode=remote -org=acme -repoFile=repolist.txt -execute=true`  
  scan all projects listed in `repolist.txt` and create PRs if needed


### Report Mode
Scan repos on GitHub like remote mode, and print what dependabutler detects instead of changing anything: the manifest
files found, whether an update entry in `dependabot.yml` covers each of them, and the update entries with their
schedule. Report mode never writes: no branch, commit, pull request or label is created, and `execute` has no effect.
It needs the same parameters and `GITHUB_TOKEN` as remote mode.

Each repo is printed as one JSON object per line on stdout, in the order of the input. Log messages go to stderr.

Examples:

- `dependabutler -mode=report -org=acme -repoFile=repolist.txt 2>/dev/null | jq -c 'select(.manifests) | {repo, uncovered: [.manifests[] | select(.covered | not) | .path]}'`  
  list the manifests of each repo that no update entry covers

Output for a repo that could be read:

```json
{"repo":"myproject","default_branch":"main","dependabot_yml":true,"tree_truncated":false,"manifests":[{"path":"Dockerfile","ecosystem":"docker","covered":true},{"path":"web/package.json","ecosystem":"npm","covered":false}],"updates":[{"ecosystem":"docker","directory":"/","schedule":{"interval":"weekly","day":"sunday","timezone":"Europe/Berlin"}}]}
```

| field                 | description                                                                               |
|-----------------------|-------------------------------------------------------------------------------------------|
| repo                  | name of the repository, as given in `repo` or `repoFile`                                  |
| default_branch        | branch that was scanned                                                                   |
| dependabot_yml        | whether `.github/dependabot.yml` exists                                                   |
| tree_truncated        | GitHub returned an incomplete file list, so some manifests may be missing from the report |
| manifests             | manifest files matching `manifest-patterns`, sorted by path                               |
| manifests[].path      | path of the file, relative to the repository root                                         |
| manifests[].ecosystem | the `manifest-patterns` key the file matched                                              |
| manifests[].covered   | whether an existing update entry covers the file (the same check as in remote mode)       |
| updates               | update entries of `dependabot.yml`, in file order                                         |
| updates[].ecosystem   | `package-ecosystem` of the entry                                                          |
| updates[].directory   | `directory` of the entry, if set                                                          |
| updates[].directories | `directories` of the entry, if set                                                        |
| updates[].schedule    | `interval`, and `cronjob`, `day`, `time` and `timezone` if set                            |

Registries are not part of the report, so no registry URLs or credentials are printed.

A repo that is skipped or cannot be read is still printed, with only `repo` and one of these fields:

```json
{"repo":"oldproject","skipped":"archived"}
{"repo":"missing","error":"GET https://api.github.com/repos/acme/missing: 404 Not Found []"}
```

`skipped` is `archived` or `empty`. As in remote mode, the exit code is 1 if any repo has an `error`.

Known limits:

- Detection relies on `manifest-patterns`: files that match no pattern are not reported. To find candidates for a new
  pattern, run the report with an extended pattern in a copy of the configuration file.
- Coverage uses the same rules as remote mode: an entry covers the manifests in its directory and below, except for
  `docker`, where the directory must match exactly, and `github-actions`, where one entry for `/` covers all
  workflows. Glob patterns in `directories` (like `/apps/*`) are not recognized, so the manifests they cover are
  reported as not covered.


## Contributing

If you're interested in contributing to this project or running a dev version, have a look into the [CONTRIBUTING](CONTRIBUTING.md) document.


## Legal

Copyright 2026 GetYourGuide GmbH.

dependabutler is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for the full text.
