package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// validateIgnore rejects ignore items that would do harm in update-defaults and in the update-overrides, in a fixed
// order, so the first error does not depend on the order of a map.
func (config *ToolConfig) validateIgnore() error {
	if err := validateIgnoreItems("update-defaults", config.UpdateDefaults.Ignore); err != nil {
		return err
	}

	for _, ecosystem := range slices.Sorted(maps.Keys(config.UpdateOverrides)) {
		if err := validateIgnoreItems("update-overrides."+ecosystem, config.UpdateOverrides[ecosystem].Ignore); err != nil {
			return err
		}
	}

	return nil
}

// validateIgnoreItems rejects an item without a dependency-name, an item that names every dependency and says nothing
// else, and an item that repeats an earlier one. The tool config reaches every repository, so a mistake there does too.
func validateIgnoreItems(section string, items []Ignore) error {
	for i, item := range items {
		if item.DependencyName == "" {
			return fmt.Errorf("%v.ignore item %d needs a dependency-name", section, i+1)
		}

		if strings.Trim(item.DependencyName, "*") == "" && len(item.Versions) == 0 && len(item.UpdateTypes) == 0 {
			return fmt.Errorf("%v.ignore item %d would ignore every dependency, name the dependencies or narrow it with versions or update-types", section, i+1)
		}

		if first := slices.IndexFunc(items[:i], func(other Ignore) bool { return sameYaml(other, item) }); first >= 0 {
			return fmt.Errorf("%v.ignore item %d repeats item %d", section, i+1, first+1)
		}
	}

	return nil
}

// hasIgnoreConfig returns whether update-defaults or any update-override has ignore items.
func (config *ToolConfig) hasIgnoreConfig() bool {
	if len(config.UpdateDefaults.Ignore) > 0 {
		return true
	}

	for _, overrides := range config.UpdateOverrides {
		if len(overrides.Ignore) > 0 {
			return true
		}
	}

	return false
}

// cloneIgnore copies ignore items together with their lists, so entries made from the same tool config share nothing.
func cloneIgnore(items []Ignore) []Ignore {
	if len(items) == 0 {
		return nil
	}

	cloned := make([]Ignore, len(items))
	for i, item := range items {
		cloned[i] = cloneIgnoreItem(item)
	}

	return cloned
}

func cloneIgnoreItem(item Ignore) Ignore {
	item.Versions = slices.Clone(item.Versions)
	item.UpdateTypes = slices.Clone(item.UpdateTypes)
	item.Unknown = maps.Clone(item.Unknown)

	return item
}

// mergeIgnore adds the source items that the target lacks and returns whether it added any. An item is missing unless
// an item of the target is written the same way. Items of the target stay: a repository adds ignore items of its own,
// so ignore is added to and not replaced as a whole, unlike other fields. The list is clipped before it grows, so an
// entry that shares its list with another one, as split entries do, cannot write into the other's spare room.
func mergeIgnore(target *[]Ignore, source []Ignore) bool {
	added := false

	for _, item := range source {
		if slices.ContainsFunc(*target, func(other Ignore) bool { return sameYaml(other, item) }) {
			continue
		}

		*target = append(slices.Clip(*target), cloneIgnoreItem(item))
		added = true
	}

	return added
}
