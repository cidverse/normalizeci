package projectdetails

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/cidverse/go-ptr"
	v1 "github.com/cidverse/normalizeci/pkg/ncispec/v1"
	"github.com/cidverse/normalizeci/pkg/normalizer/api"
	"github.com/google/go-github/v93/github"
	"github.com/gosimple/slug"
)

var githubMockClient *http.Client

// GetGitHubToken returns the token to access the github api of the given host
func GetGitHubToken(host string) string {
	if len(os.Getenv(api.ToEnvName(host)+"_TOKEN")) > 0 {
		return os.Getenv(api.ToEnvName(host) + "_TOKEN")
	} else if os.Getenv("GITHUB_ACTIONS") == "true" && len(os.Getenv("GITHUB_TOKEN")) > 0 && IsGitHubActionsServerHost(host) {
		return os.Getenv("GITHUB_TOKEN")
	} else if len(os.Getenv("GH_TOKEN")) > 0 {
		return os.Getenv("GH_TOKEN")
	}

	return ""
}

// IsGitHubActionsServerHost checks if the host is the github server running the current workflow (GITHUB_SERVER_URL)
func IsGitHubActionsServerHost(host string) bool {
	serverHost, err := api.GetHostFromURL(os.Getenv("GITHUB_SERVER_URL"))
	if err != nil || serverHost == "" {
		return host == "github.com" // GITHUB_SERVER_URL is always set in GitHub Actions, default to github.com
	}

	return host == serverHost
}

// GetGitHubAPIURL returns the api url for the given host, GITHUB_API_URL is preferred if the host is the server running the current workflow
func GetGitHubAPIURL(host string) string {
	if os.Getenv("GITHUB_API_URL") != "" && os.Getenv("GITHUB_SERVER_URL") != "" && IsGitHubActionsServerHost(host) {
		return os.Getenv("GITHUB_API_URL")
	}
	if host == "" || host == "github.com" {
		return ""
	}

	return "https://" + host + "/api/v3" // GitHub Enterprise Server
}

// NewGitHubClient creates a github api client, an empty or default apiURL will use api.github.com
func NewGitHubClient(apiURL string, token string, httpClient *http.Client) (*github.Client, error) {
	var opts []github.ClientOptionsFunc
	if httpClient != nil {
		opts = append(opts, github.WithHTTPClient(httpClient))
	} else if token != "" {
		opts = append(opts, github.WithAuthToken(token))
	}

	apiURL = strings.TrimSuffix(apiURL, "/")
	if apiURL != "" && apiURL != "https://api.github.com" {
		uploadURL := strings.TrimSuffix(apiURL, "/api/v3") + "/api/uploads/"
		opts = append(opts, github.WithEnterpriseURLs(apiURL, uploadURL))
	}

	return github.NewClient(opts...)
}

func GetProjectDetailsGitHub(host string, repoRemote string) (v1.Project, error) {
	result := v1.Project{}
	repoPath, err := repoPathFromRemote(repoRemote, host)
	if err != nil {
		return result, err
	}
	repoPathSplit := strings.SplitN(repoPath, "/", 2)

	if len(repoPathSplit) != 2 {
		return result, fmt.Errorf("invalid repository path: %s", repoPath)
	}

	ctx := context.Background()
	client, err := NewGitHubClient(GetGitHubAPIURL(host), GetGitHubToken(host), githubMockClient)
	if err != nil {
		return result, fmt.Errorf("creating github client: %w", err)
	}

	repo, _, repoErr := client.Repositories.Get(ctx, repoPathSplit[0], repoPathSplit[1])
	if repoErr != nil {
		return result, repoErr
	}

	result.ID = strconv.FormatInt(ptr.Value(repo.ID), 10)
	result.Name = ptr.Value(repo.Name)
	result.NameSlug = slug.Make(ptr.Value(repo.Name))
	result.Path = ptr.Value(repo.FullName)
	result.PathSlug = slug.Make(ptr.Value(repo.FullName))
	result.Namespace = ptr.Value(repo.Owner.Login)
	result.NamespaceSlug = slug.Make(ptr.Value(repo.Owner.Login))
	result.Description = ptr.Value(repo.Description)
	result.Topics = strings.Join(repo.Topics, ",")
	result.IssueUrl = strings.Replace(ptr.Value(repo.IssuesURL), "{/number}", "/{ID}", 1)
	result.Stargazers = strconv.Itoa(ptr.Value(repo.StargazersCount))
	result.Forks = strconv.Itoa(ptr.Value(repo.ForksCount))
	result.DefaultBranch = ptr.Value(repo.DefaultBranch)
	result.Url = strings.TrimSuffix(ptr.Value(repo.CloneURL), ".git")

	return result, nil
}
