package githubactions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cidverse/normalizeci/pkg/projectdetails"
	"github.com/google/go-github/v93/github"
)

var githubMockClient *http.Client

// GetGithubWorkflowRun retrieves a GitHub workflow run and its associated workflow for a given repository path
// and run ID. It returns the resulting GitHub workflow run and workflow objects, along with an error, if any.
//
// Parameters:
//   - apiURL: The GitHub api url (GITHUB_API_URL), empty defaults to api.github.com
//   - token: The GitHub token (GITHUB_TOKEN), needs actions:read permission for private repositories
//   - repositoryPath: The repository path should be in the format "owner/repo"
//   - runId: a string representation of the numeric run ID for the workflow
//
// Returns:
//   - *github.WorkflowRun: A pointer to the retrieved GitHub workflow run object.
//   - *github.Workflow: A pointer to the retrieved GitHub workflow object associated with the workflow run.
//   - error: An error value, if any.
func GetGithubWorkflowRun(apiURL string, token string, repositoryPath string, runId string) (*github.WorkflowRun, *github.Workflow, error) {
	owner, name, err := splitRepositoryPath(repositoryPath)
	if err != nil {
		return nil, nil, err
	}

	runID, err := strconv.ParseInt(runId, 10, 64)
	if err != nil {
		return nil, nil, fmt.Errorf("parsing run ID %q: %w", runId, err)
	}

	client, err := projectdetails.NewGitHubClient(apiURL, token, githubMockClient)
	if err != nil {
		return nil, nil, fmt.Errorf("creating github client: %w", err)
	}

	// query run
	ctx := context.Background()
	workflowRun, _, err := client.Actions.GetWorkflowRunByID(ctx, owner, name, runID)
	if err != nil {
		return nil, nil, fmt.Errorf("getting workflow run: %w", err)
	}

	// query workflow
	workflow, _, err := client.Actions.GetWorkflowByID(ctx, owner, name, workflowRun.GetWorkflowID())
	if err != nil {
		return nil, nil, fmt.Errorf("getting workflow: %w", err)
	}

	return workflowRun, workflow, nil
}

// GetGithubJobStartedAt finds the start time of the current job, by looking for the in-progress job of the run that is executed by the given runner.
// A runner only executes one job at a time, so the runner name identifies the current job.
func GetGithubJobStartedAt(apiURL string, token string, repositoryPath string, runId string, runnerName string) (time.Time, error) {
	owner, name, err := splitRepositoryPath(repositoryPath)
	if err != nil {
		return time.Time{}, err
	}
	if runnerName == "" {
		return time.Time{}, fmt.Errorf("no runner name provided")
	}

	runID, err := strconv.ParseInt(runId, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("parsing run ID %q: %w", runId, err)
	}

	client, err := projectdetails.NewGitHubClient(apiURL, token, githubMockClient)
	if err != nil {
		return time.Time{}, fmt.Errorf("creating github client: %w", err)
	}

	ctx := context.Background()
	opts := &github.ListWorkflowJobsOptions{Filter: "latest", ListOptions: github.ListOptions{PerPage: 100}}
	for {
		jobs, resp, err := client.Actions.ListWorkflowJobs(ctx, owner, name, runID, opts)
		if err != nil {
			return time.Time{}, fmt.Errorf("listing workflow jobs: %w", err)
		}

		for _, job := range jobs.Jobs {
			if job.GetRunnerName() == runnerName && job.GetStatus() == "in_progress" && !job.GetStartedAt().IsZero() {
				return job.GetStartedAt().Time, nil
			}
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return time.Time{}, fmt.Errorf("no in-progress job found for runner %s", runnerName)
}

// ParseGithubEvent reads a JSON file containing a GitHub event
//
// Parameters:
//   - eventType: the GitHub event name (GITHUB_EVENT_NAME), e.g. push, pull_request, workflow_dispatch
//   - eventFile: the GitHub event json file (GITHUB_EVENT_PATH)
//
// Returns:
//   - interface{}: the parsed event, e.g. *github.PushEvent or *github.PullRequestEvent
//   - error: An error value, if any. If an error occurs while reading or parsing the file, it will be returned along with an informative error message.
func ParseGithubEvent(eventType string, eventFile string) (interface{}, error) {
	payload, err := readGithubEventFile(eventFile)
	if err != nil {
		return nil, err
	}

	return parseGithubEventPayload(eventType, payload)
}

func readGithubEventFile(eventFile string) ([]byte, error) {
	if eventFile == "" {
		return nil, fmt.Errorf("GITHUB_EVENT_PATH is not set")
	}

	payload, err := os.ReadFile(eventFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read GITHUB_EVENT_PATH file: %w", err)
	}

	return payload, nil
}

// parseGithubEventPayload parses the payload, GITHUB_EVENT_NAME matches the webhook event names
func parseGithubEventPayload(eventType string, payload []byte) (interface{}, error) {
	event, err := github.ParseWebHook(eventType, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to parse event payload: %w", err)
	}

	return event, nil
}

// githubEventRepository contains the repository fields of the event payload used for normalization.
// github.Repository can't be used, as the payload shape differs between events (e.g. organization is a string in push events)
type githubEventRepository struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Owner    struct {
		Login string `json:"login"`
	} `json:"owner"`
	Description     string   `json:"description"`
	Topics          []string `json:"topics"`
	IssuesURL       string   `json:"issues_url"`
	StargazersCount int      `json:"stargazers_count"`
	ForksCount      int      `json:"forks_count"`
	DefaultBranch   string   `json:"default_branch"`
}

// parseGithubEventRepository extracts the repository object, which is included in the payload of most events
func parseGithubEventRepository(payload []byte) *githubEventRepository {
	var event struct {
		Repository *githubEventRepository `json:"repository"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil
	}

	return event.Repository
}

func splitRepositoryPath(repositoryPath string) (string, string, error) {
	if repositoryPath == "" {
		return "", "", fmt.Errorf("no repositoryPath provided")
	}

	rPath := strings.SplitN(repositoryPath, "/", 2)
	if len(rPath) != 2 || rPath[0] == "" || rPath[1] == "" {
		return "", "", fmt.Errorf("invalid repositoryPath provided: %s", repositoryPath)
	}

	return rPath[0], rPath[1], nil
}
