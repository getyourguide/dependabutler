# Changelog

## v0.1.0

Initial version.

## v0.2.0

- Improved parser of existing config files.

- Added new configuration options
    - Switch to make dependabutler verify that a registry is really used, before adding it to the config.
    - List of files to search for the above, in addition to the manifest file itself.

- Ignoring archived and empty repositories.

- Updated sample config files (new options, improved patterns).

## v0.2.1

- Added manifest type specific configuration to allow overriding default update settings.

## v0.2.2

- Added config parameter for adding a random suffix to PR branch names (`branch-name-random-suffix`).
- Added check to avoid `insecure-external-code-execution` being set on invalid manifest types.
- Code cleanup.

## v0.3.0

- Added support for updates of existing PRs.

- Added config parameter for adding a sleep time after PR creation/update (`sleep-after-pr-action`).

- Fixes and code cleanup.

## v0.3.1

- Fixes.

## v0.3.2

- Fix incorrect path comparison when checking if manifest is covered by existing config.
- Process manifests sorted by path, to generate stable output.

## v0.3.3

- Fix addition of default registries.

## v0.4.0

- Update to Go 1.21.
- Added parsing of `enable-beta-ecosystems` and `groups` config properties.

## v0.5.0

- Update to Go 1.22.
- Added config property `manifest-ignore-pattern` to exclude directories from the manifest file search.

## v0.6.0

- Update to Go 1.24.
- Fail and stop in case a PR cannot be created.

## v0.6.2

- Added fixing existing updates.
- Fix an empty Directory values, setting them to /

## v0.7.0

- Added removing unused updates.
- Added support for the `directories` property.

## v0.7.1

- Added removing unused registries.

## v0.7.2

- Added `stable-group-prefixes` option (default: true) that ensures group names have unique numeric prefixes (01_, 02_, 03_, etc.).

## v0.7.3

- Fixed a bug related to the `directories` property.

## v0.8.0

- Added support for the `cooldown` property.
- Added configuration flag `update-missing-cooldown-settings` to update existing manifests with default settings for the `cooldown` property.

## v0.8.1

- Fixed `update-missing-cooldown-settings` to also take into account potential override settings for the `cooldown` property.

## v0.8.2

- Added deprecation support for the `reviewers` field in `dependabot.yml` (will be removed by GitHub in May 2025)

## v0.9.0

- Added support for zero value in `open-pull-requests-limit` configuration option to stop PRs from Dependabot.
- Added support for registry URL as environment variable (previously only username and password were supported).
- Added error handling to exit with status code 1 when errors occur during processing, ensuring GitHub Actions can detect failures.
- Added throttling mechanism for GitHub API calls with new `rateLimitBuffer` CLI parameter to prevent silent failures due to rate limit exhaustion.
- Migrated from unmaintained `gopkg.in/yaml.v3` to actively maintained `github.com/goccy/go-yaml` library, fixing emoji corruption issues.

## v0.9.4

- Added config parameter `pr-labels` to control the labels applied to PRs created by dependabutler (defaults to `dependabutler`).

## v0.9.5

- Fixed the API throttling introduced in v0.9.0: the remaining rate limit is now taken from the `X-RateLimit-*`
  headers of real API responses instead of the `GET /rate_limit` endpoint, which was observed reporting an unused
  budget while the enforced counter had already been spent. The tool now waits until the reported reset time rather
  than sleeping blindly, and retries a repository once if it ran into the limit while being processed. When a
  response reports the budget as fully used, the tool pauses proactively instead of running into the rejection.
- Upgraded `go-github` from v50 to v90. Among other fixes, the old version did not recognize rate limit rejections
  with HTTP status 429, which GitHub can return for both primary and secondary limits.
- Deprecated the `rateLimitBuffer` parameter: rate limits no longer need to be configured. The flag is still
  accepted so existing callers keep working, but it has no effect (a warning is logged) and will be removed in a
  future release.

## v0.10.0

- Update to Go 1.27.1
- Added `-mode=report`: prints one JSON line per repository with the manifests found, whether an update entry covers
  each of them, and the update entries with their schedule. Nothing is written to the repositories.
- A permission error when creating a pull request no longer stops the run: the repository is counted as failed and
  the next one is processed.
- Fixed `cronjob` being removed from `schedule` when `dependabot.yml` is rewritten, which left an invalid file for
  entries using `interval: cron`.
- A warning is logged when GitHub truncates the file list of a large repository, since manifests may be missed.
- Remote mode fails if `repoFile` cannot be read or lists no repository, instead of exiting successfully without doing
  anything. Blank lines in `repoFile` are skipped.

## v0.10.1

- Keys of `dependabot.yml` that dependabutler does not know (like `multi-ecosystem-groups`, `exclude-paths` or
  `group-by`) are kept when the file is rewritten, at every level. Before, they were removed. Unknown keys are
  written after the known ones of the same section.
- Fixed `replaces-base` being rewritten as the string `"true"` instead of the boolean `true`. Files that contain the
  string form are read, and written back as a boolean the next time dependabutler rewrites them.

## v0.11.0

- Added `schedule-slots`: new update entries get a `cron` schedule derived from the repository name, in one of several
  windows of hours. A window selects repositories by ruleset or by a file listing them, and sets the days and the runs
  per week (twice a week, Monday to Friday, by default). Unknown keys in the block are rejected. Off unless the
  configuration file has the block. See "Schedule slots" in the README.
- `-repo` sets the repository name used for schedule slots in local mode.
- Added `enforce`: sets `schedule`, `cooldown` and `open-pull-requests-limit` of existing update entries to the
  configured values. Repositories can keep their own values through an exceptions file, and enforcement can be limited
  to a list of repositories. Off unless the configuration file has the block. See "Enforcing settings on existing
  entries" in the README.
- Added `enforce-pr-title`, `enforce-commit-message` and `enforce-pr-note` to `pull-request-parameters`, used when
  enforced settings are the only change.
- Added `groups` to `update-defaults` and `update-overrides`: new update entries get the configured groups, and
  `enforce` can set them on existing entries. The configuration file is rejected when a group uses `dependency-type` on
  an ecosystem that does not support it, or when a group matching every dependency comes before another group.
- Groups keep the order they are written in when `dependabot.yml` is rewritten. Before, they were sorted by name, which
  could change the group a dependency is put in.
- `stable-group-prefixes` numbers groups in the order they are written instead of by name, so the prefixes keep the
  order Dependabot matches groups in. Groups that already have unique prefixes are not renamed.
- Unknown keys in the groups of the configuration file are dropped with a warning. `group-by` is known.
- A merge key (`<<`) in `groups` of a `dependabot.yml` is rejected instead of being read as a group named `<<`.
- Added `directory-grouping`: in a repository with several directories for an ecosystem, new manifests are added to
  one entry for all directories (`global`) or get one entry per directory (`per-app`). A custom property of the
  repository can choose the mode. With `directory-grouping` in `enforce`, existing entries are merged or split to match.
- Directories listed in `directories` that no longer exist are removed. Before, only entries with a missing `directory`
  were removed.
- A directory that cannot be checked, for example because of a GitHub server error, is no longer treated as missing:
  the repository is skipped and counted as failed. Before, the entry was removed and added back on the next run without
  its settings.

## v0.11.1

- Strings keep the quotes they have in `dependabot.yml`, and new strings that need quotes get double quotes, the style
  formatters like Prettier use. Before, quoted strings were rewritten with single quotes or without quotes, so
  repositories that check the formatting of the file failed their checks on every pull request from dependabutler.

## v0.11.2

- Comments in `dependabot.yml` are kept when the file is rewritten, next to the key or list item they belong to, also
  when update entries are sorted. Before, every comment was removed. A comment whose key or item is removed, or whose
  update entry gets other directories, is dropped with a warning in the log. So are the comments of identical items in
  one list, which cannot be told apart.

## v0.12.0

- Added `only-if-used` for groups in `update-overrides`: the group is added only to repositories that have a dependency
  of the ecosystem matching its patterns, read from the repository's dependency graph. A group for one family of
  dependencies no longer has to be written into every repository. The dependency graph is read only when a group has
  `only-if-used`, with one API call per repository; when it cannot be read, the repository is skipped and counted as
  failed.

## v0.13.0

- Added `close-stale-prs` to `pull-request-parameters`: when a repository needs no update, its open dependabutler pull
  request on a `branch-name` branch is closed with a comment, since merging it would put back what an earlier run
  wanted. Pull requests with commits by other authors or committers, or with more commits than GitHub lists, are left
  open, as are those of a repository whose file tree is truncated or one of whose files cannot be read. The branch is
  kept. Off unless set. See "Closing stale pull requests" in the README.
- A `dependabot.yml` that cannot be parsed is told apart from one that needs no update. The repository is still skipped
  without counting as a failure.
- Added `pr-description-note` to `pull-request-parameters`: free-form Markdown added to the end of the description of
  every pull request, for example to tell owners how to get the Dependabot pull requests that follow merged
  automatically. See "Pull request description note" in the README.
- Added `ignore` to `update-defaults` and `update-overrides`: a list of items with the keys of Dependabot's `ignore`
  that new update entries get. The items of an override replace the default items as a whole. Unknown keys of an item
  are dropped with a warning. The configuration file is rejected for an item without a `dependency-name`, a repeated
  item, and an item that names every dependency without `versions` or `update-types`.
- Added `ignore` to the fields that `enforce` accepts, which needs ignore items in `update-defaults` or in an
  `update-overrides` entry. Unlike `schedule`, `cooldown`, `open-pull-requests-limit` and `groups`, `ignore` is added to
  and not replaced: an existing entry gets the configured items it lacks and keeps its own, and the pull request says
  "items added". The heading of the enforced settings in the pull request now reads "settings brought in line with the
  configured values", since not every setting is reset. A new directory joins an existing entry in `global` directory
  grouping whatever ignore items that entry has. See "Ignoring dependencies" in the README.
