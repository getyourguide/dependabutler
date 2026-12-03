package config

import (
	"reflect"
	"strings"
	"testing"
)

const ignoreToolConfig = `
update-defaults:
  schedule:
    interval: weekly
  ignore:
    - dependency-name: "legacy-*"
update-overrides:
  docker:
    ignore:
      - dependency-name: "example/*"
      - dependency-name: "other"
        update-types: ["version-update:semver-major"]
enforce:
  fields: [ignore]
`

func parseIgnoreToolConfig(t *testing.T) ToolConfig {
	t.Helper()

	toolConfig, err := ParseToolConfig([]byte(ignoreToolConfig))
	if err != nil {
		t.Fatalf("ParseToolConfig() failed: %v", err)
	}

	return *toolConfig
}

func TestParseToolConfigReadsIgnore(t *testing.T) {
	toolConfig := parseIgnoreToolConfig(t)

	expectedDefaults := []Ignore{{DependencyName: "legacy-*"}}
	if !reflect.DeepEqual(toolConfig.UpdateDefaults.Ignore, expectedDefaults) {
		t.Errorf("update-defaults ignore = %+v, expected %+v", toolConfig.UpdateDefaults.Ignore, expectedDefaults)
	}

	expectedDocker := []Ignore{
		{DependencyName: "example/*"},
		{DependencyName: "other", UpdateTypes: []string{"version-update:semver-major"}},
	}
	if got := toolConfig.UpdateOverrides["docker"].Ignore; !reflect.DeepEqual(got, expectedDocker) {
		t.Errorf("docker ignore = %+v, expected %+v", got, expectedDocker)
	}
}

func TestParseToolConfigRejectsInvalidIgnore(t *testing.T) {
	for _, tt := range []struct {
		name   string
		config string
		error  string
	}{
		{"default without a dependency-name", "update-defaults:\n  ignore:\n    - versions: [\"1.x\"]\n", "update-defaults.ignore item 1 needs a dependency-name"},
		{"override without a dependency-name", "update-overrides:\n  docker:\n    ignore:\n      - update-types: [\"version-update:semver-major\"]\n", "update-overrides.docker.ignore item 1 needs a dependency-name"},
		{"a second item without a dependency-name", "update-defaults:\n  ignore:\n    - dependency-name: a\n    - versions: [\"1.x\"]\n", "update-defaults.ignore item 2 needs a dependency-name"},
		{"a repeated item", "update-defaults:\n  ignore:\n    - dependency-name: a\n    - dependency-name: b\n    - dependency-name: a\n", "update-defaults.ignore item 3 repeats item 1"},
		{"an item for every dependency", "update-overrides:\n  docker:\n    ignore:\n      - dependency-name: \"*\"\n", "update-overrides.docker.ignore item 1 would ignore every dependency"},
		{"enforced without an ignore to enforce", "enforce:\n  fields: [ignore]\n", "enforcing the ignore needs ignore items in update-defaults or in update-overrides"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseToolConfig([]byte(tt.config))

			if err == nil || !strings.Contains(err.Error(), tt.error) {
				t.Errorf("ParseToolConfig() error = %v, expected it to contain %q", err, tt.error)
			}
		})
	}
}

func TestParseToolConfigAcceptsAWildcardItemThatNarrowsTheUpdates(t *testing.T) {
	config := "update-defaults:\n  ignore:\n    - dependency-name: \"*\"\n      update-types: [\"version-update:semver-major\"]\n"

	if _, err := ParseToolConfig([]byte(config)); err != nil {
		t.Errorf("ParseToolConfig() failed: %v", err)
	}
}

func TestParseToolConfigEnforcesIgnoreFromAnOverride(t *testing.T) {
	config := "update-overrides:\n  docker:\n    ignore:\n      - dependency-name: \"example/*\"\nenforce:\n  fields: [ignore]\n"

	if _, err := ParseToolConfig([]byte(config)); err != nil {
		t.Errorf("ParseToolConfig() failed: %v", err)
	}
}

func TestParseToolConfigDropsUnknownKeysOfIgnore(t *testing.T) {
	config := "update-defaults:\n  ignore:\n    - dependency-name: \"legacy-*\"\n      reason: typo\n"

	toolConfig, err := ParseToolConfig([]byte(config))
	if err != nil {
		t.Fatalf("ParseToolConfig() failed: %v", err)
	}

	if got := toolConfig.UpdateDefaults.Ignore[0].Unknown; len(got) != 0 {
		t.Errorf("unknown keys = %v, expected them to be dropped", got)
	}
}

func TestCreateUpdateEntryGetsTheConfiguredIgnore(t *testing.T) {
	toolConfig := parseIgnoreToolConfig(t)

	docker := createUpdateEntry("docker", "/", toolConfig, RepoSettings{})
	npm := createUpdateEntry("npm", "/", toolConfig, RepoSettings{})

	expectedDocker := []Ignore{
		{DependencyName: "example/*"},
		{DependencyName: "other", UpdateTypes: []string{"version-update:semver-major"}},
	}
	if !reflect.DeepEqual(docker.Ignore, expectedDocker) {
		t.Errorf("docker ignore = %+v, expected the override to replace the defaults: %+v", docker.Ignore, expectedDocker)
	}

	if expected := []Ignore{{DependencyName: "legacy-*"}}; !reflect.DeepEqual(npm.Ignore, expected) {
		t.Errorf("npm ignore = %+v, expected the defaults: %+v", npm.Ignore, expected)
	}
}

const dockerEntryWithOwnIgnore = `
version: 2
updates:
  - package-ecosystem: docker
    directory: /
    schedule:
      interval: weekly
    ignore:
      - dependency-name: own-image
        versions: ["2.x"]
`

func TestUpdateConfigEnforcesIgnoreByAddingTheMissingEntries(t *testing.T) {
	dependabotConfig, changeInfo := updateConfigWith(t, dockerEntryWithOwnIgnore, parseIgnoreToolConfig(t), []string{"ignore"})

	expected := []Ignore{
		{DependencyName: "own-image", Versions: []string{"2.x"}},
		{DependencyName: "example/*"},
		{DependencyName: "other", UpdateTypes: []string{"version-update:semver-major"}},
	}
	if got := dependabotConfig.Updates[0].Ignore; !reflect.DeepEqual(got, expected) {
		t.Errorf("ignore = %+v, expected the repository's own entry kept and the configured ones added: %+v", got, expected)
	}

	expectedEnforced := []EnforcedUpdateInfo{{Type: "docker", Directory: "/", Fields: []string{"ignore"}}}
	if !reflect.DeepEqual(changeInfo.EnforcedUpdates, expectedEnforced) {
		t.Errorf("EnforcedUpdates = %+v, expected %+v", changeInfo.EnforcedUpdates, expectedEnforced)
	}
}

func TestUpdateConfigEnforcesIgnoreOnlyWhereAnEntryIsMissing(t *testing.T) {
	_, changeInfo := updateConfigWith(t, `
version: 2
updates:
  - package-ecosystem: docker
    directory: /
    schedule:
      interval: weekly
    ignore:
      - dependency-name: other
        update-types: ["version-update:semver-major"]
      - dependency-name: "example/*"
      - dependency-name: own-image
`, parseIgnoreToolConfig(t), []string{"ignore"})

	if len(changeInfo.EnforcedUpdates) != 0 {
		t.Errorf("EnforcedUpdates = %+v, expected none for an entry that has every configured item, in any order", changeInfo.EnforcedUpdates)
	}
}

func TestUpdateConfigEnforcesIgnoreAsWholeItems(t *testing.T) {
	dependabotConfig, _ := updateConfigWith(t, `
version: 2
updates:
  - package-ecosystem: docker
    directory: /
    schedule:
      interval: weekly
    ignore:
      - dependency-name: other
      - dependency-name: "example/*"
`, parseIgnoreToolConfig(t), []string{"ignore"})

	// "other" without update-types ignores more than the configured item, but it is a different item, so the
	// configured one is added next to it.
	if got := len(dependabotConfig.Updates[0].Ignore); got != 3 {
		t.Errorf("ignore has %d items, expected 3: %+v", got, dependabotConfig.Updates[0].Ignore)
	}
}

func TestUpdateConfigEnforcesIgnoreOnceWritten(t *testing.T) {
	first, _ := updateConfigWith(t, dockerEntryWithOwnIgnore, parseIgnoreToolConfig(t), []string{"ignore"})

	_, changeInfo := updateConfigWith(t, string(first.ToYaml()), parseIgnoreToolConfig(t), []string{"ignore"})
	if len(changeInfo.EnforcedUpdates) != 0 {
		t.Errorf("EnforcedUpdates = %+v, expected none on the second run", changeInfo.EnforcedUpdates)
	}
}

func TestParseToolConfigEnforcesIgnoreFromTheDefaults(t *testing.T) {
	config := "update-defaults:\n  ignore:\n    - dependency-name: \"legacy-*\"\nenforce:\n  fields: [ignore]\n"

	if _, err := ParseToolConfig([]byte(config)); err != nil {
		t.Errorf("ParseToolConfig() failed: %v", err)
	}
}

func TestParseToolConfigDropsUnknownKeysOfIgnoreInOverrides(t *testing.T) {
	config := "update-overrides:\n  docker:\n    ignore:\n      - dependency-name: \"example/*\"\n        reason: typo\n"

	toolConfig, err := ParseToolConfig([]byte(config))
	if err != nil {
		t.Fatalf("ParseToolConfig() failed: %v", err)
	}

	dependabotConfig := DependabotConfig{Version: 2, Updates: []Update{createUpdateEntry("docker", "/", *toolConfig, RepoSettings{})}}
	if written := string(dependabotConfig.ToYaml()); strings.Contains(written, "reason") {
		t.Errorf("the unknown key was written to dependabot.yml:\n%v", written)
	}
}

func TestCreateUpdateEntryDoesNotShareIgnoreItems(t *testing.T) {
	config := "update-defaults:\n  ignore:\n    - dependency-name: \"legacy-*\"\n      versions: [\"1.x\"]\n" +
		"update-overrides:\n  docker:\n    ignore:\n      - dependency-name: \"example/*\"\n        versions: [\"2.x\"]\n"

	toolConfig, err := ParseToolConfig([]byte(config))
	if err != nil {
		t.Fatalf("ParseToolConfig() failed: %v", err)
	}

	for _, ecosystem := range []string{"docker", "npm"} {
		first := createUpdateEntry(ecosystem, "/a", *toolConfig, RepoSettings{})
		second := createUpdateEntry(ecosystem, "/b", *toolConfig, RepoSettings{})

		first.Ignore[0].DependencyName = "changed"
		first.Ignore[0].Versions[0] = "changed"

		if second.Ignore[0].DependencyName == "changed" || second.Ignore[0].Versions[0] == "changed" {
			t.Errorf("%v: a change to one new entry changed another: %+v", ecosystem, second.Ignore)
		}
	}

	if toolConfig.UpdateDefaults.Ignore[0].Versions[0] != "1.x" || toolConfig.UpdateOverrides["docker"].Ignore[0].Versions[0] != "2.x" {
		t.Errorf("a change to a new entry changed the tool config: %+v", toolConfig)
	}
}

func TestMergeIgnoreDoesNotWriteIntoSharedCapacity(t *testing.T) {
	shared := make([]Ignore, 1, 4)
	shared[0] = Ignore{DependencyName: "own"}
	first, second := shared, shared

	mergeIgnore(&first, []Ignore{{DependencyName: "one"}})
	mergeIgnore(&second, []Ignore{{DependencyName: "two"}})

	if first[1].DependencyName != "one" || second[1].DependencyName != "two" {
		t.Errorf("entries that shared a list changed each other: %+v and %+v", first, second)
	}
}

func TestUpdateConfigEnforcesIgnoreOnEntriesWithoutIgnore(t *testing.T) {
	dependabotConfig, changeInfo := updateConfigWith(t, `
version: 2
updates:
  - package-ecosystem: docker
    directory: /
    schedule:
      interval: weekly
  - package-ecosystem: npm
    directory: /
    schedule:
      interval: weekly
`, parseIgnoreToolConfig(t), []string{"ignore"})

	if got := dependabotConfig.Updates[0].Ignore; len(got) != 2 || got[0].DependencyName != "example/*" {
		t.Errorf("docker ignore = %+v, expected the two override items", got)
	}
	if got := dependabotConfig.Updates[1].Ignore; !reflect.DeepEqual(got, []Ignore{{DependencyName: "legacy-*"}}) {
		t.Errorf("npm ignore = %+v, expected the default item", got)
	}
	if len(changeInfo.EnforcedUpdates) != 2 {
		t.Errorf("EnforcedUpdates = %+v, expected both entries", changeInfo.EnforcedUpdates)
	}
}

func TestIgnoreExceptionKeepsARepositoryOutOfEnforcementButNotOutOfNewEntries(t *testing.T) {
	enforce := Enforce{Fields: []string{"ignore", "cooldown"}, ExceptionsFile: "exceptions.yml"}
	dir := writeEnforceFiles(t, "- {repo: kept, fields: [ignore], reason: needs the updates, owner: team-a}", "")

	if err := enforce.LoadFiles(dir); err != nil {
		t.Fatalf("LoadFiles() failed: %v", err)
	}

	if got := enforce.FieldsFor("kept"); !reflect.DeepEqual(got, []string{"cooldown"}) {
		t.Errorf("FieldsFor(kept) = %v, expected ignore left out", got)
	}
	if got := enforce.FieldsFor("other"); !reflect.DeepEqual(got, []string{"ignore", "cooldown"}) {
		t.Errorf("FieldsFor(other) = %v, expected both fields", got)
	}

	if update := createUpdateEntry("docker", "/", parseIgnoreToolConfig(t), RepoSettings{}); len(update.Ignore) != 2 {
		t.Errorf("a new entry has %d ignore items, expected the configured two", len(update.Ignore))
	}
}

func TestGlobalAddsNewManifestsToAnEntryWithoutTheConfiguredIgnore(t *testing.T) {
	dependabotConfig, err := ParseDependabotConfig([]byte(dockerApp))
	if err != nil {
		t.Fatal(err)
	}

	toolConfig := parseIgnoreToolConfig(t)
	repoSettings := RepoSettings{DirectoryGrouping: "global"}
	directoryExists := func(string, CheckDirectoryExistsParameters) (bool, error) { return true, nil }
	dependabotConfig.UpdateConfig(map[string]string{"b/Dockerfile": "docker"}, toolConfig, repoSettings,
		LoadFileContentDummy, LoadFileContentParameters{}, directoryExists, CheckDirectoryExistsParameters{})

	if got := updateLocations(dependabotConfig.Updates); !reflect.DeepEqual(got, []string{"docker /a, /b"}) {
		t.Errorf("updates = %v, expected /b added to the existing entry, which keeps its own ignore items", got)
	}
	if got := dependabotConfig.Updates[0].Ignore; len(got) != 0 {
		t.Errorf("ignore = %+v, expected the entry to stay as the repository has it", got)
	}
}
