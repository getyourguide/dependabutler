// Package config contains functions related to config files
package config

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/getyourguide/dependabutler/internal/pkg/util"
	"go.yaml.in/yaml/v4"
)

var (
	manifestFilePatterns      map[string]*regexp.Regexp
	manifestIgnoreFilePattern *regexp.Regexp
)

// InitializePatterns pre-compiles manifest file name patterns
func (config *ToolConfig) InitializePatterns() {
	manifestFilePatterns = map[string]*regexp.Regexp{}
	for key, pattern := range config.ManifestPatterns {
		manifestFilePatterns[key] = util.CompileRePattern(pattern)
	}
	manifestIgnoreFilePattern = nil
	if config.ManifestIgnorePattern != "" {
		manifestIgnoreFilePattern = util.CompileRePattern(config.ManifestIgnorePattern)
	}
}

// ToolConfig holds the tool's configuration defined in config.yml
type ToolConfig struct {
	UpdateDefaults                UpdateDefaults               `yaml:"update-defaults"`
	UpdateOverrides               map[string]UpdateDefaults    `yaml:"update-overrides"`
	Registries                    map[string]DefaultRegistries `yaml:"registries"`
	ManifestPatterns              map[string]string            `yaml:"manifest-patterns"`
	ManifestIgnorePattern         string                       `yaml:"manifest-ignore-pattern"`
	PullRequestParameters         PullRequestParameters        `yaml:"pull-request-parameters"`
	StableGroupPrefixes           *bool                        `yaml:"stable-group-prefixes,omitempty"`
	UpdateMissingCooldownSettings *bool                        `yaml:"update-missing-cooldown-settings,omitempty"`
	ScheduleSlots                 *ScheduleSlots               `yaml:"schedule-slots,omitempty"`
	Enforce                       *Enforce                     `yaml:"enforce,omitempty"`
	DirectoryGrouping             *DirectoryGrouping           `yaml:"directory-grouping,omitempty"`
}

// DefaultRegistries holds the default registries for new update definitions
type DefaultRegistries map[string]DefaultRegistry

// PullRequestParameters holds the parameters for PRs created by dependabutler
type PullRequestParameters struct {
	AuthorName             string   `yaml:"author-name"`
	AuthorEmail            string   `yaml:"author-email"`
	CommitMessage          string   `yaml:"commit-message"`
	PRTitle                string   `yaml:"pr-title"`
	BranchName             string   `yaml:"branch-name"`
	BranchNameRandomSuffix bool     `yaml:"branch-name-random-suffix"`
	SleepAfterPRAction     int      `yaml:"sleep-after-pr-action"`
	PRLabels               []string `yaml:"pr-labels,omitempty"`
	EnforceCommitMessage   string   `yaml:"enforce-commit-message,omitempty"`
	EnforcePRTitle         string   `yaml:"enforce-pr-title,omitempty"`
	EnforcePRNote          string   `yaml:"enforce-pr-note,omitempty"`
	PRDescriptionNote      string   `yaml:"pr-description-note,omitempty"`
	CloseStalePRs          bool     `yaml:"close-stale-prs,omitempty"`
}

// DefaultRegistry holds the config items of a default registry
type DefaultRegistry struct {
	Type                    string   `yaml:"type"`
	URL                     string   `yaml:"url"`
	Username                string   `yaml:"username,omitempty"`
	Password                string   `yaml:"password,omitempty"`
	URLMatchRequired        bool     `yaml:"url-match-required,omitempty"`
	URLMatchAdditionalFiles []string `yaml:"url-match-additional-files,omitempty"`
}

// UpdateDefaults holds the default config for new update definitions
type UpdateDefaults struct {
	Schedule                      Schedule      `yaml:"schedule"`
	CommitMessage                 CommitMessage `yaml:"commit-message"`
	OpenPullRequestsLimit         *int          `yaml:"open-pull-requests-limit,omitempty"`
	InsecureExternalCodeExecution string        `yaml:"insecure-external-code-execution"`
	RebaseStrategy                string        `yaml:"rebase-strategy"`
	Cooldown                      Cooldown      `yaml:"cooldown"`
	Groups                        Groups        `yaml:"groups,omitempty"`
	Ignore                        []Ignore      `yaml:"ignore,omitempty"`
}

// DependabotConfig holds the configuration defined in dependabot.yml
type DependabotConfig struct {
	Version              int                 `yaml:"version"`
	Registries           map[string]Registry `yaml:"registries,omitempty"`
	Updates              []Update            `yaml:"updates"`
	EnableBetaEcoSystems bool                `yaml:"enable-beta-ecosystems,omitempty"`
	Unknown              map[string]any      `yaml:",inline"`
}

// Allow holds the config items of an allow definition
type Allow struct {
	DependencyName string         `yaml:"dependency-name,omitempty"`
	DependencyType string         `yaml:"dependency-type,omitempty"`
	Unknown        map[string]any `yaml:",inline"`
}

// Ignore holds the config items of an ignore definition
type Ignore struct {
	DependencyName string         `yaml:"dependency-name"`
	Versions       []string       `yaml:"versions,omitempty"`
	UpdateTypes    []string       `yaml:"update-types,omitempty"`
	Unknown        map[string]any `yaml:",inline"`
}

// Update holds the config items of an update definition
type Update struct {
	PackageEcosystem              string        `yaml:"package-ecosystem"`
	Directory                     string        `yaml:"directory,omitempty"`
	Directories                   []string      `yaml:"directories,omitempty"`
	Schedule                      Schedule      `yaml:"schedule,omitempty"`
	Registries                    []string      `yaml:"registries,omitempty"`
	CommitMessage                 CommitMessage `yaml:"commit-message,omitempty"`
	OpenPullRequestsLimit         *int          `yaml:"open-pull-requests-limit,omitempty"`
	Assignees                     []string      `yaml:"assignees,omitempty"`
	Allow                         []Allow       `yaml:"allow,omitempty"`
	Ignore                        []Ignore      `yaml:"ignore,omitempty"`
	Groups                        Groups        `yaml:"groups,omitempty"`
	InsecureExternalCodeExecution string        `yaml:"insecure-external-code-execution,omitempty"`
	Labels                        []string      `yaml:"labels,omitempty"`
	Milestone                     int           `yaml:"milestone,omitempty"`
	PullRequestBranchName         struct {
		Separator string         `yaml:"separator"`
		Unknown   map[string]any `yaml:",inline"`
	} `yaml:"pull-request-branch-name,omitempty"`
	RebaseStrategy     string         `yaml:"rebase-strategy,omitempty"`
	Reviewers          []string       `yaml:"reviewers,omitempty"`
	TargetBranch       string         `yaml:"target-branch,omitempty"`
	Vendor             bool           `yaml:"vendor,omitempty"`
	VersioningStrategy string         `yaml:"versioning-strategy,omitempty"`
	Cooldown           Cooldown       `yaml:"cooldown,omitempty"`
	Unknown            map[string]any `yaml:",inline"`
}

// Group holds the config items of a group definition
type Group struct {
	DependencyType  string         `yaml:"dependency-type,omitempty"`
	Patterns        []string       `yaml:"patterns,omitempty"`
	ExcludePatterns []string       `yaml:"exclude-patterns,omitempty"`
	UpdateTypes     []string       `yaml:"update-types,omitempty"`
	AppliesTo       string         `yaml:"applies-to,omitempty"`
	GroupBy         string         `yaml:"group-by,omitempty"`
	OnlyIfUsed      bool           `yaml:"only-if-used,omitempty"`
	Unknown         map[string]any `yaml:",inline"`
}

// Registry holds the config items of a registry definition
type Registry struct {
	Type         string         `yaml:"type"`
	URL          string         `yaml:"url"`
	Username     string         `yaml:"username,omitempty"`
	Password     string         `yaml:"password,omitempty"`
	Key          string         `yaml:"key,omitempty"`
	Token        string         `yaml:"token,omitempty"`
	ReplacesBase *LenientBool   `yaml:"replaces-base,omitempty"`
	Unknown      map[string]any `yaml:",inline"`
}

// LenientBool is a boolean that is also read from a string, as dependabutler up to v0.10.0 wrote replaces-base: "true".
type LenientBool bool

// UnmarshalYAML reads a boolean or a string holding one.
func (value *LenientBool) UnmarshalYAML(node *yaml.Node) error {
	var parsed bool
	if node.Decode(&parsed) == nil {
		*value = LenientBool(parsed)
		return nil
	}

	parsed, err := strconv.ParseBool(node.Value)
	if err != nil {
		return fmt.Errorf("%q is not a boolean", node.Value)
	}

	*value = LenientBool(parsed)
	return nil
}

// Schedule holds the config items of a schedule
type Schedule struct {
	Interval string         `yaml:"interval"`
	Cronjob  string         `yaml:"cronjob,omitempty"`
	Day      string         `yaml:"day,omitempty"`
	Time     string         `yaml:"time,omitempty"`
	Timezone string         `yaml:"timezone,omitempty"`
	Unknown  map[string]any `yaml:",inline"`
}

// CommitMessage holds the config items for the commit message
type CommitMessage struct {
	Prefix            string         `yaml:"prefix,omitempty"`
	PrefixDevelopment string         `yaml:"prefix-development,omitempty"`
	Include           string         `yaml:"include,omitempty"`
	Unknown           map[string]any `yaml:",inline"`
}

// Cooldown holds the cooldown configuration for different semver update types
type Cooldown struct {
	SemverMajorDays int            `yaml:"semver-major-days,omitempty"`
	SemverMinorDays int            `yaml:"semver-minor-days,omitempty"`
	SemverPatchDays int            `yaml:"semver-patch-days,omitempty"`
	DefaultDays     int            `yaml:"default-days,omitempty"`
	Include         []string       `yaml:"include,omitempty"`
	Exclude         []string       `yaml:"exclude,omitempty"`
	Unknown         map[string]any `yaml:",inline"`
}

// RepoSettings holds the settings that depend on the repository being processed.
type RepoSettings struct {
	SlotSchedule      *Schedule
	EnforcedFields    []string
	DirectoryGrouping string
	Dependencies      Dependencies
}

// ChangeInfo holds the changes applied to a config.
type ChangeInfo struct {
	NewRegistries     []RegistryInfo
	RemovedRegistries []RegistryInfo
	NewUpdates        []UpdateInfo
	FixedUpdates      []UpdateInfo
	RemovedUpdates    []UpdateInfo
	EnforcedUpdates   []EnforcedUpdateInfo
}

// RegistryInfo holds the properties of a registry, for the change message.
type RegistryInfo struct {
	Type string
	Name string
}

// EnforcedUpdateInfo holds the fields of an existing update that were set to the configured values, for the change message.
type EnforcedUpdateInfo struct {
	Type      string
	Directory string
	Fields    []string
}

// UpdateInfo holds the properties of an update, for the change message.
type UpdateInfo struct {
	Type      string
	Directory string
	File      string
}

// RemoteClient is the GitHub API client used by the remote LoadFileContent and
// CheckDirectoryExists implementations. It is declared here, as the interface
// this package needs, so that this package does not have to import the package
// implementing it - which imports this one.
type RemoteClient interface {
	GetFileContent(org string, repo string, path string, branchName string) ([]byte, error)
	CheckDirectoryExists(org string, repo string, directory string, branchName string) (bool, error)
}

// LoadFileContentParameters holds all parameters needed for the LoadFileContent function implementations.
type LoadFileContentParameters struct {
	Client    RemoteClient
	Org       string
	Repo      string
	Directory string
}

// CheckDirectoryExistsParameters holds all parameters needed for the CheckDirectoryExists function implementations.
type CheckDirectoryExistsParameters struct {
	Client    RemoteClient
	Org       string
	Repo      string
	Directory string
}

// KeyValue holds a key/value pair of strings. Used as a sortable key/value map.
type KeyValue struct {
	Key   string
	Value string
}

// LoadFileContent is a function type for loading the content of a file.
type LoadFileContent func(file string, params LoadFileContentParameters) string

// CheckDirectoryExists is a function type for checking if a folder exists. It returns an error when it cannot tell.
type CheckDirectoryExists func(directory string, params CheckDirectoryExistsParameters) (bool, error)

// Parse parses the config.yml format
func (config *ToolConfig) Parse(data []byte) error {
	if err := yaml.Unmarshal(data, config); err != nil {
		return err
	}

	config.dropUnknownUpdateKeys()

	if err := config.validateGroups(); err != nil {
		return err
	}

	if err := config.validateIgnore(); err != nil {
		return err
	}

	if config.ScheduleSlots != nil {
		if err := config.ScheduleSlots.validate(); err != nil {
			return err
		}
	}

	if config.DirectoryGrouping != nil {
		if err := config.DirectoryGrouping.validate(); err != nil {
			return err
		}
	}

	if config.Enforce != nil {
		return config.validateEnforce()
	}

	return nil
}

func (config *ToolConfig) validateEnforce() error {
	if err := config.Enforce.validate(); err != nil {
		return err
	}

	defaults := config.UpdateDefaults
	fields := config.Enforce.Fields
	if util.Contains(fields, EnforceSchedule) && config.ScheduleSlots == nil && !hasScheduleConfig(defaults.Schedule) {
		return errors.New("enforcing the schedule needs schedule-slots or a schedule in update-defaults")
	}
	if util.Contains(fields, EnforceCooldown) && !hasCooldownConfig(defaults.Cooldown) {
		return errors.New("enforcing the cooldown needs a cooldown in update-defaults")
	}
	if util.Contains(fields, EnforceOpenPullRequestsLimit) && defaults.OpenPullRequestsLimit == nil {
		return errors.New("enforcing the open-pull-requests-limit needs one in update-defaults")
	}
	if util.Contains(fields, EnforceGroups) && len(defaults.Groups) == 0 {
		return errors.New("enforcing the groups needs groups in update-defaults")
	}
	if util.Contains(fields, EnforceIgnore) && !config.hasIgnoreConfig() {
		return errors.New("enforcing the ignore needs ignore items in update-defaults or in update-overrides, or remove ignore from the enforced fields")
	}
	if util.Contains(fields, EnforceDirectoryGrouping) && config.DirectoryGrouping == nil {
		return errors.New("enforcing directory-grouping needs the directory-grouping block")
	}

	return nil
}

// dropUnknownUpdateKeys keeps typos in the tool config out of the generated update entries.
func (config *ToolConfig) dropUnknownUpdateKeys() {
	dropUnknownKeysOf("update-defaults", &config.UpdateDefaults)

	for ecosystem, overrides := range config.UpdateOverrides {
		dropUnknownKeysOf("update-overrides."+ecosystem, &overrides)
		config.UpdateOverrides[ecosystem] = overrides
	}
}

func dropUnknownKeysOf(section string, defaults *UpdateDefaults) {
	dropUnknownKeys(section+".schedule", &defaults.Schedule.Unknown)
	dropUnknownKeys(section+".commit-message", &defaults.CommitMessage.Unknown)
	dropUnknownKeys(section+".cooldown", &defaults.Cooldown.Unknown)

	for i := range defaults.Groups {
		dropUnknownKeys(section+".groups."+defaults.Groups[i].Name, &defaults.Groups[i].Group.Unknown)
	}

	for i := range defaults.Ignore {
		dropUnknownKeys(fmt.Sprintf("%s.ignore.%d", section, i+1), &defaults.Ignore[i].Unknown)
	}
}

func dropUnknownKeys(section string, unknown *map[string]any) {
	keys := make([]string, 0, len(*unknown))
	for key := range *unknown {
		keys = append(keys, key)
	}

	sort.Strings(keys)
	for _, key := range keys {
		log.Printf("WARN  Ignoring unknown key %q in %s of the tool config", key, section)
	}

	*unknown = nil
}

// Parse parses the dependabot.yml format
func (config *DependabotConfig) Parse(data []byte) error {
	if err := yaml.Unmarshal(data, config); err != nil {
		return err
	}
	// Ensure version is set (if empty data was unmarshaled, it might be 0)
	if config.Version == 0 {
		config.Version = 2
	}
	for i, update := range config.Updates {
		if update.Directory != "/" && strings.HasSuffix(update.Directory, "/") {
			config.Updates[i].Directory = strings.TrimSuffix(update.Directory, "/")
		}
		if update.Directories != nil {
			for j, directory := range update.Directories {
				if directory != "/" && strings.HasSuffix(directory, "/") {
					config.Updates[i].Directories[j] = strings.TrimSuffix(directory, "/")
				}
			}
		}
	}
	return nil
}

// ParseToolConfig parses the config file
func ParseToolConfig(fileContent []byte) (*ToolConfig, error) {
	if fileContent == nil {
		return nil, nil
	}
	var config ToolConfig
	err := config.Parse(fileContent)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// ParseDependabotConfig parses the config file
func ParseDependabotConfig(fileContent []byte) (*DependabotConfig, error) {
	config := DependabotConfig{Version: 2}
	err := config.Parse(fileContent)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// IsManifestCovered returns if a manifest file is covered within a dependabot.yml config
func (config *DependabotConfig) IsManifestCovered(manifestFile string, manifestType string, updateRegistries []string) bool {
	if len(config.Updates) == 0 {
		return false
	}
	for i, update := range config.Updates {
		ecosystem := update.PackageEcosystem
		if ecosystem == "" || !hasDirectorySet(&update) {
			log.Printf("WARN  Invalid dependabot config: %v", update)
			continue
		}
		if ecosystem != manifestType {
			continue
		}
		manifestPath := PathWithEndingSlash(GetManifestPath(manifestFile, manifestType))
		if isPathCovered(manifestPath, manifestType, update.Directory, update.Directories) {
			// update entry is covering the one being checked
			// in case the latter is using registries, these must be referenced by this entry
			for _, name := range updateRegistries {
				// check if name in update -> []registries
				if !util.Contains(update.Registries, name) {
					config.Updates[i].Registries = append(config.Updates[i].Registries, name)
				}
			}
			return true
		}
	}
	return false
}

// isEnvVarReference returns true if the string is a GitHub Actions secret or environment variable reference
func isEnvVarReference(value string) bool {
	secretPattern := regexp.MustCompile(`\$\{\{[^}]+\}\}`)
	return secretPattern.MatchString(value)
}

// IsRegistryUsed returns if a registry is used by a manifest file
func IsRegistryUsed(manifestFile string, manifestPath string, defaultRegistry DefaultRegistry,
	loadFileFn LoadFileContent, loadFileParams LoadFileContentParameters,
) bool {
	// If the URL is an environment variable reference, we can't validate it or extract hostname
	// In this case, we include the registry (returning true)
	if isEnvVarReference(defaultRegistry.URL) {
		log.Printf("INFO  registry URL is an environment variable reference, including registry without URL match check")
		return true
	}

	// check if registry is used for this manifest file - only add it if so
	registryURL, err := url.Parse(defaultRegistry.URL)
	if err != nil || registryURL.Hostname() == "" {
		log.Printf("ERROR default registry has invalid URL %v", defaultRegistry.URL)
		return false
	}
	// search the manifest file itself and - if defined - additional files
	searchFiles := []string{manifestFile}
	for _, additionalFile := range defaultRegistry.URLMatchAdditionalFiles {
		searchFiles = append(searchFiles, filepath.Join(manifestPath, additionalFile))
	}
	for _, searchFile := range searchFiles {
		fileContent := loadFileFn(searchFile, loadFileParams)
		if strings.Contains(fileContent, registryURL.Hostname()) {
			return true
		}
	}
	return false
}

// PathWithEndingSlash returns a path with an added slash, if needed
func PathWithEndingSlash(path string) string {
	if path == "/" || path == "" {
		return "/"
	}
	if strings.HasSuffix(path, "/") {
		return path
	}
	return path + "/"
}

// GetManifestPath returns the path of the absolute path of a manifest file
func GetManifestPath(manifestFile string, manifestType string) string {
	if manifestType == "github-actions" {
		// special case for GitHub Actions
		return "/"
	}
	manifestPath, _ := filepath.Split("/" + manifestFile)
	if manifestPath == "/" {
		return "/"
	}
	return strings.TrimSuffix(manifestPath, "/")
}

// ProcessManifest adds config for a new manifest file to dependabot.yml if necessary
func (config *DependabotConfig) ProcessManifest(manifestFile string, manifestType string, toolConfig ToolConfig,
	repoSettings RepoSettings, changeInfo *ChangeInfo, loadFileFn LoadFileContent, loadFileParams LoadFileContentParameters,
) {
	if manifestFile == "" || manifestType == "" {
		return
	}
	if config.Updates == nil {
		config.Updates = []Update{}
	}
	if config.Registries == nil {
		config.Registries = map[string]Registry{}
	}
	manifestPath := GetManifestPath(manifestFile, manifestType)
	updateRegistries := make([]string, 0)

	// check if the default registries of the manifest's type are covered, and add them if necessary
	if defaultRegistries, containsRegistry := toolConfig.Registries[manifestType]; containsRegistry {
		for name, defaultRegistry := range defaultRegistries {
			if defaultRegistry.URLMatchRequired {
				// check if registry is used for this manifest file - only add it if so
				found := IsRegistryUsed(manifestFile, manifestPath, defaultRegistry, loadFileFn, loadFileParams)
				if !found {
					continue
				}
			}
			updateRegistries = append(updateRegistries, name)
			if _, contains := config.Registries[name]; !contains {
				// registry not yet in config -> add it
				config.Registries[name] = Registry{
					Type:     defaultRegistry.Type,
					URL:      defaultRegistry.URL,
					Username: defaultRegistry.Username,
					Password: defaultRegistry.Password,
				}
				changeInfo.NewRegistries = append(changeInfo.NewRegistries, RegistryInfo{Type: defaultRegistry.Type, Name: name})
			}
		}
	}

	// check if the manifest itself is covered, and add it if necessary
	if !config.IsManifestCovered(manifestFile, manifestType, updateRegistries) {
		// create the new update section using the default properties
		update := createUpdateEntry(manifestType, manifestPath, toolConfig, repoSettings)
		// add new registries if required
		if len(updateRegistries) > 0 {
			update.Registries = updateRegistries
		}

		// in global mode, add the directory to an update that can take it
		if repoSettings.DirectoryGrouping == DirectoriesGlobal {
			if i := compatibleNewUpdate(config.Updates, update); i >= 0 {
				config.Updates[i].addDirectories(update.directories(), update.Registries)
				changeInfo.NewUpdates = append(changeInfo.NewUpdates, UpdateInfo{Type: manifestType, Directory: manifestPath, File: manifestFile})
				return
			}
		}

		// add the update block, to the config
		config.Updates = append(config.Updates, update)
		changeInfo.NewUpdates = append(changeInfo.NewUpdates, UpdateInfo{Type: manifestType, Directory: manifestPath, File: manifestFile})
	}
}

// createUpdateEntry creates a new update entry for a manifest file. A slot schedule, if set, replaces any other schedule.
func createUpdateEntry(manifestType string, manifestPath string, toolConfig ToolConfig, repoSettings RepoSettings) Update {
	update := Update{
		PackageEcosystem:              manifestType,
		Directory:                     manifestPath,
		Schedule:                      toolConfig.UpdateDefaults.Schedule,
		CommitMessage:                 toolConfig.UpdateDefaults.CommitMessage,
		OpenPullRequestsLimit:         toolConfig.UpdateDefaults.OpenPullRequestsLimit,
		RebaseStrategy:                toolConfig.UpdateDefaults.RebaseStrategy,
		InsecureExternalCodeExecution: toolConfig.UpdateDefaults.InsecureExternalCodeExecution,
		Cooldown:                      toolConfig.UpdateDefaults.Cooldown,
		Groups:                        toolConfig.UpdateDefaults.Groups,
		Ignore:                        cloneIgnore(toolConfig.UpdateDefaults.Ignore),
	}
	// apply override properties, if defined
	overrides, hasOverrides := toolConfig.UpdateOverrides[manifestType]
	if hasOverrides {
		applyOverrides(&update, overrides)
	}

	if repoSettings.SlotSchedule != nil {
		if hasOverrides && hasScheduleConfig(overrides.Schedule) {
			log.Printf("WARN  The schedule override for %v is ignored, schedule-slots sets the schedule.", manifestType)
		}

		update.Schedule = *repoSettings.SlotSchedule
	}

	if toolConfig.stableGroupPrefixes() {
		ensureStableGroupPrefixes(&update)
	}

	// After the prefixes, so a group keeps its prefix whether or not the groups before it are used: a renamed group
	// makes Dependabot close and reopen its pull requests.
	update.Groups = usedGroups(update.Groups, manifestType, repoSettings.Dependencies)

	fixNewUpdateConfig(&update, manifestType)
	return update
}

// GetManifestType returns the type of manifest file, if any.
func GetManifestType(fullPath string) string {
	if manifestIgnoreFilePattern != nil && manifestIgnoreFilePattern.MatchString(fullPath) {
		return ""
	}
	for manifestType, re := range manifestFilePatterns {
		if re.MatchString(fullPath) {
			return manifestType
		}
	}
	return ""
}

// ScanFileList looks for manifest files, in a list of file names (incl. path)
func ScanFileList(files []string, manifests map[string]string) {
	for _, fullPath := range files {
		manifestType := GetManifestType(fullPath)
		if manifestType != "" {
			manifests[fullPath] = manifestType
		}
	}
}

// ScanLocalDirectory lists all files in a directory, recursively
func ScanLocalDirectory(baseDirectory string, directory string, manifests map[string]string) {
	files, err := os.ReadDir(filepath.Join(baseDirectory, directory))
	if err != nil {
		log.Printf("ERROR Could not read directory %v: %v\n", directory, err)
		return
	}
	for _, file := range files {
		fullPath := filepath.Join(directory, file.Name())
		if file.IsDir() {
			ScanLocalDirectory(baseDirectory, fullPath, manifests)
		} else {
			manifestType := GetManifestType(fullPath)
			if manifestType != "" {
				manifests[fullPath] = manifestType
			}
		}
	}
}

// ToYaml returns a YAML representation of a dependabot config.
func (config *DependabotConfig) ToYaml() []byte {
	return config.ToYamlKeepingQuotes(nil)
}

// ToYamlKeepingQuotes returns the config as YAML. Values quoted in original keep their quotes, so a rewrite does not
// fight the style a repository's formatter chose; other values that need quotes get double quotes.
func (config *DependabotConfig) ToYamlKeepingQuotes(original []byte) []byte {
	// sort entries in update list, to avoid commits due to changed order only
	// nothing to be done for registries, as yaml marshals maps sorted by key
	if len(config.Updates) > 1 {
		sort.Slice(config.Updates, func(i, j int) bool {
			a := config.Updates[i]
			b := config.Updates[j]
			if a.PackageEcosystem != b.PackageEcosystem {
				return a.PackageEcosystem < b.PackageEcosystem
			}
			if a.Directory != b.Directory {
				return a.Directory < b.Directory
			}
			if updateDirectories(&a) != updateDirectories(&b) {
				return updateDirectories(&a) < updateDirectories(&b)
			}

			return a.TargetBranch < b.TargetBranch
		})
	}

	buf := new(bytes.Buffer)
	if err := encodeKeepingQuotes(buf, config, writtenQuoteStyles(original), readComments(original)); err != nil {
		log.Printf("ERROR Could not encode yml: %v", err)
		return nil
	}

	// Un-escape Unicode sequences for emojis and other characters
	// go.yaml.in/yaml/v4 escapes Unicode as \U0001F527, we want the actual emoji 🔧
	// Replace the escape sequences inline without touching the quotes
	rawString := buf.String()
	unicodeRe := regexp.MustCompile(`\\U([0-9A-Fa-f]{8})`)
	rawString = unicodeRe.ReplaceAllStringFunc(rawString, func(match string) string {
		// Extract hex code and convert to rune using strconv
		hexStr := match[2:] // Skip \U prefix
		codePoint, err := strconv.ParseUint(hexStr, 16, 32)
		if err == nil && codePoint <= 0x10FFFF {
			// Valid Unicode code point range is 0 to 0x10FFFF (max 21 bits)
			return string(rune(codePoint))
		}
		return match
	})

	return []byte(rawString)
}

// UpdateConfig updates a dependabot config with a list of manifests found and the tool's config.
func (config *DependabotConfig) UpdateConfig(manifests map[string]string, toolConfig ToolConfig, repoSettings RepoSettings,
	loadFileFn LoadFileContent, loadFileParams LoadFileContentParameters, checkDirectoryExists CheckDirectoryExists,
	checkDirectoryExistsParams CheckDirectoryExistsParameters,
) (ChangeInfo, error) {
	changeInfo := ChangeInfo{
		NewRegistries:     []RegistryInfo{},
		RemovedRegistries: []RegistryInfo{},
		NewUpdates:        []UpdateInfo{},
		FixedUpdates:      []UpdateInfo{},
		RemovedUpdates:    []UpdateInfo{},
		EnforcedUpdates:   []EnforcedUpdateInfo{},
	}

	// Base directories must be processed before subdirectories (/ before /app).
	// Sort by length of path we must.
	manifestsSorted := make([]KeyValue, 0, len(manifests))
	for k, v := range manifests {
		manifestsSorted = append(manifestsSorted, KeyValue{k, v})
	}
	sort.SliceStable(manifestsSorted, func(i, j int) bool {
		path1, _ := filepath.Split("/" + manifestsSorted[i].Key)
		path2, _ := filepath.Split("/" + manifestsSorted[j].Key)
		return len(path1) < len(path2) || len(path1) == len(path2) && path1 < path2
	})

	if err := config.removeMissingDirectories(checkDirectoryExists, checkDirectoryExistsParams, &changeInfo); err != nil {
		return ChangeInfo{}, err
	}

	// Fix existing updates, if necessary
	config.fixExistingUpdates(toolConfig, repoSettings, &changeInfo)

	if util.Contains(repoSettings.EnforcedFields, EnforceDirectoryGrouping) {
		config.groupDirectories(repoSettings.DirectoryGrouping, &changeInfo)
	}

	// Handle stable group prefixes if enabled, before new manifests are compared with the existing updates
	if toolConfig.stableGroupPrefixes() {
		for i := range config.Updates {
			if len(config.Updates[i].Groups) > 0 {
				ensureStableGroupPrefixes(&config.Updates[i])
			}
		}
	}

	// Iterate manifest files and check if they are covered by the current config file
	for _, manifest := range manifestsSorted {
		config.ProcessManifest(manifest.Key, manifest.Value, toolConfig, repoSettings, &changeInfo, loadFileFn, loadFileParams)
	}

	// Check if there are unused registries to be removed
	for name, registry := range config.Registries {
		found := false
		for _, update := range config.Updates {
			if util.Contains(update.Registries, name) {
				found = true
				break
			}
		}
		if !found {
			delete(config.Registries, name)
			changeInfo.RemovedRegistries = append(changeInfo.RemovedRegistries, RegistryInfo{Type: registry.Type, Name: name})
		}
	}

	return changeInfo, nil
}

// fixExistingUpdates fixes existing updates and sets their enforced fields, and records the changes.
func (config *DependabotConfig) fixExistingUpdates(toolConfig ToolConfig, repoSettings RepoSettings, changeInfo *ChangeInfo) {
	cooldownEnforced := util.Contains(repoSettings.EnforcedFields, EnforceCooldown)
	for i := range config.Updates {
		update := &config.Updates[i]
		if fixExistingUpdateConfig(update) || (!cooldownEnforced && addCooldownToExistingUpdate(update, toolConfig)) {
			changeInfo.FixedUpdates = append(changeInfo.FixedUpdates, UpdateInfo{Type: update.PackageEcosystem, Directory: update.Directory, File: ""})
		}

		if fields := enforceUpdateConfig(update, toolConfig, repoSettings); len(fields) > 0 {
			changeInfo.EnforcedUpdates = append(changeInfo.EnforcedUpdates, EnforcedUpdateInfo{Type: update.PackageEcosystem, Directory: updateDirectories(update), Fields: fields})
		}
	}
}

// updateDirectories returns the directory of an update, or its directories separated by commas.
func updateDirectories(update *Update) string {
	if update.Directory != "" {
		return update.Directory
	}

	return strings.Join(update.Directories, ", ")
}

// applyOverrides updates a config for an Update, using overridden values
func applyOverrides(update *Update, overrides UpdateDefaults) {
	if hasScheduleConfig(overrides.Schedule) {
		update.Schedule = overrides.Schedule
	}
	if hasCommitMessageConfig(overrides.CommitMessage) {
		update.CommitMessage = overrides.CommitMessage
	}
	if overrides.OpenPullRequestsLimit != nil {
		update.OpenPullRequestsLimit = overrides.OpenPullRequestsLimit
	}
	if overrides.RebaseStrategy != "" {
		update.RebaseStrategy = overrides.RebaseStrategy
	}
	if overrides.InsecureExternalCodeExecution != "" {
		update.InsecureExternalCodeExecution = overrides.InsecureExternalCodeExecution
	}
	if hasCooldownConfig(overrides.Cooldown) {
		update.Cooldown = overrides.Cooldown
	}
	if len(overrides.Groups) > 0 {
		update.Groups = overrides.Groups
	}
	if len(overrides.Ignore) > 0 {
		update.Ignore = cloneIgnore(overrides.Ignore)
	}
}

// fixNewUpdateConfig fixes the config for a newly created Update, if necessary
func fixNewUpdateConfig(update *Update, manifestType string) {
	// remove "insecure-external-code-execution" if it is not allowed
	if update.InsecureExternalCodeExecution != "" && manifestType != "bundler" && manifestType != "mix" && manifestType != "pip" {
		update.InsecureExternalCodeExecution = ""
	}

	// Warn about deprecated reviewers field
	if len(update.Reviewers) > 0 {
		log.Printf("WARNING: The 'reviewers' field is deprecated and will be removed by GitHub in May 2025. Use a CODEOWNERS file instead.")
	}
}

// isPathCovered returns if a manifest file is covered within a dependabot.yml config
// special case for Dockerfiles, every subdirectory needs to be listed individually
func isPathCovered(manifestPath string, manifestType string, directory string, directories []string) bool {
	cmpFunc := strings.HasPrefix
	if manifestType == "docker" {
		// special case for Dockerfiles, every subdirectory needs to be listed individually
		cmpFunc = func(a, b string) bool { return a == b }
	}
	if directory != "" {
		return cmpFunc(PathWithEndingSlash(manifestPath), PathWithEndingSlash(directory))
	}
	if len(directories) > 0 {
		for _, directory := range directories {
			if cmpFunc(PathWithEndingSlash(manifestPath), PathWithEndingSlash(directory)) {
				return true
			}
		}
	}
	return false
}

// hasDirectorySet checks if a directory is set in an Update
func hasDirectorySet(update *Update) bool {
	if update.Directory != "" {
		return true
	}
	if len(update.Directories) > 0 {
		for _, directory := range update.Directories {
			if directory != "" {
				return true
			}
		}
	}
	return false
}

// fixExistingUpdateConfig fixes the config for an existing Update, if necessary
func fixExistingUpdateConfig(update *Update) bool {
	modified := false

	// change path "" to "/"
	if !hasDirectorySet(update) {
		log.Printf("INFO  fixed empty directory in config for %v", update.PackageEcosystem)
		update.Directory = "/"
		update.Directories = nil
		modified = true
	}

	// Remove deprecated reviewers field
	if len(update.Reviewers) > 0 {
		log.Printf("INFO: Removing deprecated 'reviewers' field from update %s", update.PackageEcosystem)
		update.Reviewers = nil
		modified = true
	}

	return modified
}

// ensureStableGroupPrefixes ensures all group names have a unique numeric prefix (01_, 02_, 03_, etc.)
// If a group doesn't have a prefix, it adds one. Groups are numbered in the order they are written, which is the order
// Dependabot matches them in.
func ensureStableGroupPrefixes(update *Update) {
	if len(update.Groups) == 0 {
		return
	}

	// First collect all group names and check if they follow the pattern
	prefixRegex := regexp.MustCompile(`^(\d{2})_(.+)$`)

	// First check if we need to rename any groups
	needsRenaming := false
	existingPrefixes := make(map[string]bool)
	baseNameToOrigName := make(map[string]string)
	origNames := make([]string, 0, len(update.Groups))

	for _, named := range update.Groups {
		name := named.Name
		// Check if name already has a numeric prefix
		matches := prefixRegex.FindStringSubmatch(name)
		var baseName string

		if matches != nil {
			// Has a prefix, extract the base name and prefix
			prefix := matches[1]
			baseName = matches[2]

			if existingPrefixes[prefix] {
				// Duplicate prefix found, need to rename
				needsRenaming = true
			}
			existingPrefixes[prefix] = true
		} else {
			// No prefix found, need to rename
			baseName = name
			needsRenaming = true
		}

		baseNameToOrigName[baseName] = name
		origNames = append(origNames, name)
	}

	// If all groups already have unique prefixes, no need to change
	if !needsRenaming {
		return
	}

	// Create new groups with proper prefixes, in the order they are written
	newGroups := make(Groups, 0, len(origNames))
	for i, origName := range origNames {
		baseName := origName
		// If it has a prefix, extract the base name
		matches := prefixRegex.FindStringSubmatch(origName)
		if matches != nil {
			baseName = matches[2]
		}
		newName := fmt.Sprintf("%02d_%s", i+1, baseName)
		group, _ := update.Groups.Get(origName)
		newGroups = append(newGroups, NamedGroup{Name: newName, Group: group})
	}

	// Replace the groups with the new prefixed ones
	update.Groups = newGroups
}

// Adds cooldown configuration to existing updates that don't have it
func addCooldownToExistingUpdate(update *Update, toolConfig ToolConfig) bool {
	if toolConfig.UpdateMissingCooldownSettings == nil || !*toolConfig.UpdateMissingCooldownSettings {
		return false
	}

	// get cooldown default settings
	configCooldown := toolConfig.UpdateDefaults.Cooldown
	// get override settings, if defined
	if overrides, hasOverrides := toolConfig.UpdateOverrides[update.PackageEcosystem]; hasOverrides {
		if hasCooldownConfig(overrides.Cooldown) {
			configCooldown = overrides.Cooldown
		}
	}

	if !hasCooldownConfig(configCooldown) {
		return false
	}

	modified := false

	// Add missing timing fields
	modified = addMissingNumberField(&update.Cooldown.SemverMajorDays, configCooldown.SemverMajorDays) || modified
	modified = addMissingNumberField(&update.Cooldown.SemverMinorDays, configCooldown.SemverMinorDays) || modified
	modified = addMissingNumberField(&update.Cooldown.SemverPatchDays, configCooldown.SemverPatchDays) || modified
	modified = addMissingNumberField(&update.Cooldown.DefaultDays, configCooldown.DefaultDays) || modified

	// Extend include/exclude lists (merge, don't replace)
	modified = mergeStringLists(&update.Cooldown.Include, configCooldown.Include) || modified
	modified = mergeStringLists(&update.Cooldown.Exclude, configCooldown.Exclude) || modified

	return modified
}

func addMissingNumberField(target *int, configValue int) bool {
	if configValue != 0 && *target == 0 {
		*target = configValue
		return true
	}
	return false
}

func mergeStringLists(target *[]string, source []string) bool {
	modified := false
	for _, item := range source {
		if !util.Contains(*target, item) {
			*target = append(*target, item)
			modified = true
		}
	}
	return modified
}

func hasCooldownConfig(cooldown Cooldown) bool {
	return cooldown.SemverMajorDays != 0 || cooldown.SemverMinorDays != 0 ||
		cooldown.SemverPatchDays != 0 || cooldown.DefaultDays != 0 ||
		len(cooldown.Include) > 0 || len(cooldown.Exclude) > 0
}

func hasScheduleConfig(schedule Schedule) bool {
	return schedule.Interval != "" || schedule.Cronjob != "" || schedule.Day != "" ||
		schedule.Time != "" || schedule.Timezone != ""
}

func hasCommitMessageConfig(commitMessage CommitMessage) bool {
	return commitMessage.Prefix != "" || commitMessage.PrefixDevelopment != "" ||
		commitMessage.Include != ""
}
