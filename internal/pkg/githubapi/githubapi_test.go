package githubapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/getyourguide/dependabutler/internal/pkg/config"
	"github.com/google/go-github/v90/github"
)

func TestCreatePRDescriptionListsEnforcedSettings(t *testing.T) {
	changeInfo := config.ChangeInfo{EnforcedUpdates: []config.EnforcedUpdateInfo{
		{Type: "npm", Directory: "/web", Fields: []string{"schedule", "cooldown"}},
	}}

	description := CreatePRDescription(changeInfo, config.PullRequestParameters{EnforcePRNote: "Ask for an exception in the exceptions file."})

	for _, expected := range []string{"| npm | `/web` | schedule, cooldown |", "Ask for an exception in the exceptions file."} {
		if !strings.Contains(description, expected) {
			t.Errorf("description does not contain %q:\n%v", expected, description)
		}
	}
}

func TestCreatePRDescriptionSaysThatIgnoreItemsAreAdded(t *testing.T) {
	changeInfo := config.ChangeInfo{EnforcedUpdates: []config.EnforcedUpdateInfo{
		{Type: "docker", Directory: "/", Fields: []string{"ignore", "cooldown"}},
	}}

	description := CreatePRDescription(changeInfo, config.PullRequestParameters{})

	if expected := "| docker | `/` | ignore (items added), cooldown |"; !strings.Contains(description, expected) {
		t.Errorf("description does not contain %q:\n%v", expected, description)
	}
}

func TestCreatePRDescriptionHeadingDoesNotSayThatSettingsWereReset(t *testing.T) {
	changeInfo := config.ChangeInfo{EnforcedUpdates: []config.EnforcedUpdateInfo{
		{Type: "docker", Directory: "/", Fields: []string{"ignore"}},
		{Type: "npm", Directory: "/", Fields: []string{"cooldown"}},
	}}

	description := CreatePRDescription(changeInfo, config.PullRequestParameters{})

	if expected := "#### 📏 settings brought in line with the configured values"; !strings.Contains(description, expected) {
		t.Errorf("description does not contain the heading %q:\n%v", expected, description)
	}
	if strings.Contains(description, "reset") {
		t.Errorf("description says that settings were reset, but ignore items are added:\n%v", description)
	}
}

func TestCreatePRDescriptionWithoutEnforcementHasNoNote(t *testing.T) {
	changeInfo := config.ChangeInfo{NewUpdates: []config.UpdateInfo{{Type: "gomod", Directory: "/", File: "go.mod"}}}

	description := CreatePRDescription(changeInfo, config.PullRequestParameters{EnforcePRNote: "Ask for an exception in the exceptions file."})

	if strings.Contains(description, "exception") {
		t.Errorf("description of a PR without enforcement contains the enforce note:\n%v", description)
	}
}

func TestCreatePRDescriptionWithEnforcementDoesNotInviteChanges(t *testing.T) {
	changeInfo := config.ChangeInfo{EnforcedUpdates: []config.EnforcedUpdateInfo{{Type: "npm", Directory: "/", Fields: []string{"schedule"}}}}

	description := CreatePRDescription(changeInfo, config.PullRequestParameters{})

	if strings.Contains(description, "change if required") {
		t.Errorf("description of an enforcement PR invites changing the settings:\n%v", description)
	}
}

func TestCreatePRDescriptionEndsWithTheDescriptionNote(t *testing.T) {
	prParams := config.PullRequestParameters{PRDescriptionNote: "Set up auto-merge for the Dependabot PRs.\n"}

	for name, changeInfo := range map[string]config.ChangeInfo{
		"that adds updates": {NewUpdates: []config.UpdateInfo{{Type: "npm", Directory: "/", File: "package.json"}}},
		"that only enforces settings": {EnforcedUpdates: []config.EnforcedUpdateInfo{
			{Type: "npm", Directory: "/web", Fields: []string{"schedule"}},
		}},
	} {
		description := CreatePRDescription(changeInfo, prParams)

		if !strings.HasSuffix(description, "\n\nSet up auto-merge for the Dependabot PRs.") {
			t.Errorf("description of a PR %v does not end with the description note:\n%v", name, description)
		}
	}
}

func TestCreatePRDescriptionWithoutDescriptionNoteIsUnchanged(t *testing.T) {
	changeInfo := config.ChangeInfo{NewUpdates: []config.UpdateInfo{{Type: "npm", Directory: "/", File: "package.json"}}}

	description := CreatePRDescription(changeInfo, config.PullRequestParameters{})

	if !strings.HasSuffix(description, "and change if required.") {
		t.Errorf("description of a PR without a description note does not end with the default note:\n%v", description)
	}
}

func TestCheckDirectoryExistsTellsMissingFromFailed(t *testing.T) {
	for _, tt := range []struct {
		name    string
		status  int
		body    string
		exists  bool
		failure bool
	}{
		{"directory", http.StatusOK, `[{"type": "file", "name": "Dockerfile", "path": "app/Dockerfile"}]`, true, false},
		{"missing", http.StatusNotFound, `{"message": "Not Found"}`, false, false},
		{"server error", http.StatusBadGateway, `{"message": "Bad Gateway"}`, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			baseURL := server.URL + "/"
			gh, err := github.NewClient(github.WithURLs(&baseURL, &baseURL))
			if err != nil {
				t.Fatal(err)
			}

			exists, err := (&Client{gh: gh}).CheckDirectoryExists("acme", "app", "app", "")

			if exists != tt.exists || (err != nil) != tt.failure {
				t.Errorf("CheckDirectoryExists() = %v, %v, expected %v and an error: %v", exists, err, tt.exists, tt.failure)
			}
		})
	}
}

// stalePRServer serves an open dependabutler PR number 7, which reports total commits and lists one commit per given
// email: "author", or "author|committer" when they differ. With no emails, the repo has no open dependabutler PR. It records the requests that change the PR.
func stalePRServer(t *testing.T, emails []string, total int, changes *[]string) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/app/issues":
			if len(emails) == 0 {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			_, _ = w.Write([]byte(`[{"number": 7, "pull_request": {"url": "x"}}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/app/pulls/7":
			_, _ = w.Write([]byte(`{"number": 7, "html_url": "https://github.com/acme/app/pull/7", "head": {"ref": "dependabutler-update-0123456789abcdef0123456789abcdef"}, "commits": ` + strconv.Itoa(total) + `}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/app/pulls/7/commits":
			commits := make([]string, 0, len(emails))
			for _, email := range emails {
				author, committer, found := strings.Cut(email, "|")
				if !found {
					committer = author
				}
				commits = append(commits, `{"commit": {"author": {"email": "`+author+`"}, "committer": {"email": "`+committer+`"}}}`)
			}
			_, _ = w.Write([]byte("[" + strings.Join(commits, ",") + "]"))
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/app/issues/7/comments":
			*changes = append(*changes, "comment")
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/repos/acme/app/pulls/7":
			body, _ := io.ReadAll(r.Body)
			*changes = append(*changes, "edit "+strings.TrimSpace(string(body)))
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected request %v %v", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	baseURL := server.URL + "/"
	gh, err := github.NewClient(github.WithURLs(&baseURL, &baseURL))
	if err != nil {
		t.Fatal(err)
	}
	return &Client{gh: gh}
}

func TestGetStalePullRequest(t *testing.T) {
	for _, tt := range []struct {
		name   string
		branch string
		emails []string
		total  int
		stale  bool
	}{
		{"no open PR", "dependabutler-update", nil, 0, false},
		{"only dependabutler commits", "dependabutler-update", []string{"dependabutler@example.com", "Dependabutler@Example.com"}, 2, true},
		{"commit by someone else", "dependabutler-update", []string{"dependabutler@example.com", "dev@example.com"}, 2, false},
		{"commit amended by someone else", "dependabutler-update", []string{"dependabutler@example.com|dev@example.com"}, 1, false},
		{"more commits than listed", "dependabutler-update", []string{"dependabutler@example.com"}, 251, false},
		{"other branch", "config-sync", []string{"dependabutler@example.com"}, 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var changes []string
			client := stalePRServer(t, tt.emails, tt.total, &changes)

			pr, err := client.GetStalePullRequest("acme", "app", config.PullRequestParameters{BranchName: tt.branch, BranchNameRandomSuffix: true, AuthorEmail: "dependabutler@example.com"})

			if err != nil || (pr != nil) != tt.stale {
				t.Errorf("GetStalePullRequest() = %v, %v, expected a stale PR: %v", pr, err, tt.stale)
			}
			if len(changes) > 0 {
				t.Errorf("GetStalePullRequest() changed the PR: %v", changes)
			}
		})
	}
}

func TestIsDependabutlerBranch(t *testing.T) {
	for _, tt := range []struct {
		branch     string
		branchName string
		random     bool
		expected   bool
	}{
		{"dependabutler-update", "dependabutler-update", false, true},
		{"dependabutler-update-0123456789abcdef0123456789abcdef", "dependabutler-update", false, false},
		{"dependabutler-update-enforcement", "dependabutler-update", false, false},
		{"dependabutler-update-0123456789abcdef0123456789abcdef", "dependabutler-update", true, true},
		{"dependabutler-update", "dependabutler-update", true, false},
		{"dependabutler-update-enforcement", "dependabutler-update", true, false},
		{"dependabutler-update-0123456789abcdef0123456789abcd", "dependabutler-update", true, false},
		{"dependabutler-update-0123456789abcdef0123456789abcdzz", "dependabutler-update", true, false},
		{"feature", "", false, false},
	} {
		prParams := config.PullRequestParameters{BranchName: tt.branchName, BranchNameRandomSuffix: tt.random}
		if got := isDependabutlerBranch(tt.branch, prParams); got != tt.expected {
			t.Errorf("isDependabutlerBranch(%q, %q, random suffix %v) = %v, expected %v", tt.branch, tt.branchName, tt.random, got, tt.expected)
		}
	}
}

func TestCloseStalePullRequestCommentsThenCloses(t *testing.T) {
	var changes []string
	client := stalePRServer(t, []string{"dependabutler@example.com"}, 1, &changes)

	err := client.CloseStalePullRequest("acme", "app", &github.PullRequest{Number: github.Ptr(7)}, 0)

	expected := []string{"comment", `edit {"state":"closed"}`}
	if err != nil || !reflect.DeepEqual(changes, expected) {
		t.Errorf("CloseStalePullRequest() = %v with changes %q, expected no error and %q", err, changes, expected)
	}
}
