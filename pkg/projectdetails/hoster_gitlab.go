package projectdetails

import (
	"net/http"
	"os"
	"strconv"
	"strings"

	v1 "github.com/cidverse/normalizeci/pkg/ncispec/v1"
	"github.com/cidverse/normalizeci/pkg/normalizer/api"
	"github.com/gosimple/slug"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

var gitlabMockClient *http.Client

func GetGitLabToken(host string) string {
	token, _ := GetGitLabAuth(host)
	return token
}

// GetGitLabAuth returns the token to access the gitlab api of the given host and whether it is a CI job token (needs to be sent as Job-Token header)
func GetGitLabAuth(host string) (token string, isJobToken bool) {
	if len(os.Getenv(api.ToEnvName(host)+"_TOKEN")) > 0 {
		return os.Getenv(api.ToEnvName(host) + "_TOKEN"), false
	} else if len(os.Getenv("GITLAB_TOKEN")) > 0 {
		return os.Getenv("GITLAB_TOKEN"), false
	} else if os.Getenv("CI") == "true" && len(os.Getenv("CI_JOB_TOKEN")) > 0 && IsGitLabCIServerHost(host) {
		return os.Getenv("CI_JOB_TOKEN"), true
	}

	return "", false
}

// IsGitLabCIServerHost checks if the host is the gitlab instance running the current CI job
func IsGitLabCIServerHost(host string) bool {
	return host != "" && (host == os.Getenv("CI_SERVER_HOST") || host == os.Getenv("CI_SERVER_FQDN"))
}

// GetGitLabBaseURL returns the api base url for the given host, the CI_API_V4_URL / CI_SERVER_URL are preferred if the host is the CI server (supports http, custom ports and relative url roots)
func GetGitLabBaseURL(host string) string {
	if IsGitLabCIServerHost(host) {
		if v := os.Getenv("CI_API_V4_URL"); v != "" {
			return v
		}
		if v := os.Getenv("CI_SERVER_URL"); v != "" {
			return v
		}
	}

	return "https://" + host
}

// NewGitLabClient creates a gitlab api client, job tokens are sent using the Job-Token header
func NewGitLabClient(baseURL string, token string, isJobToken bool, httpClient *http.Client) (*gitlab.Client, error) {
	opts := []gitlab.ClientOptionFunc{gitlab.WithBaseURL(baseURL)}
	if httpClient != nil {
		opts = append(opts, gitlab.WithHTTPClient(httpClient))
	}

	if isJobToken {
		return gitlab.NewJobClient(token, opts...)
	}
	return gitlab.NewClient(token, opts...)
}

func GetProjectDetailsGitLab(host string, repoRemote string) (v1.Project, error) {
	result := v1.Project{}
	repoPath, err := repoPathFromRemote(repoRemote, host)
	if err != nil {
		return result, err
	}
	glToken, isJobToken := GetGitLabAuth(host)

	// client
	gitlabClient, gitlabClientErr := NewGitLabClient(GetGitLabBaseURL(host), glToken, isJobToken, gitlabMockClient)
	if gitlabClientErr != nil {
		return result, gitlabClientErr
	}

	// query project
	project, _, projectErr := gitlabClient.Projects.GetProject(repoPath, &gitlab.GetProjectOptions{})
	if projectErr != nil {
		return result, projectErr
	}

	result.ID = strconv.Itoa(int(project.ID))
	result.Name = project.Name
	result.NameSlug = slug.Make(project.Name)
	result.Path = project.PathWithNamespace
	result.PathSlug = slug.Make(project.PathWithNamespace)
	result.Namespace = project.Namespace.Path
	result.NamespaceSlug = slug.Make(project.Namespace.Path)
	result.Description = project.Description
	result.Topics = strings.Join(project.TagList, ",")
	result.IssueUrl = project.WebURL + "/-/issues/{ID}"
	result.Stargazers = strconv.Itoa(int(project.StarCount))
	result.Forks = strconv.Itoa(int(project.ForksCount))
	result.DefaultBranch = project.DefaultBranch
	result.Url = project.WebURL

	return result, nil
}
