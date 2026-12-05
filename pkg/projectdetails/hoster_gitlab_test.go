package projectdetails

import (
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
)

func TestGetProjectDetailsGitLab(t *testing.T) {
	// http mock
	gitlabMockClient = &http.Client{}
	httpmock.ActivateNonDefault(gitlabMockClient)
	defer httpmock.DeactivateAndReset()
	httpmock.RegisterResponder("GET", "https://gitlab.com/api/v4/projects/PhilippHeuer%2Fevents4j", httpmock.NewStringResponder(200, `{"id":6364957,"description":"Java Event Dispatcher / Consumer","name":"Events4J","name_with_namespace":"Philipp Heuer / Events4J","path":"events4j","path_with_namespace":"PhilippHeuer/events4j","created_at":"2018-05-13T20:14:54.777Z","default_branch":"master","tag_list":[],"topics":[],"ssh_url_to_repo":"git@gitlab.com:PhilippHeuer/events4j.git","http_url_to_repo":"https://gitlab.com/PhilippHeuer/events4j.git","web_url":"https://gitlab.com/PhilippHeuer/events4j","readme_url":"https://gitlab.com/PhilippHeuer/events4j/-/blob/master/README.md","forks_count":0,"avatar_url":null,"star_count":0,"last_activity_at":"2022-12-04T19:25:24.947Z","namespace":{"id":1423465,"name":"Philipp Heuer","path":"PhilippHeuer","kind":"user","full_path":"PhilippHeuer","parent_id":null,"avatar_url":"https://secure.gravatar.com/avatar/06a6a5b8addc909ff8139c369d1c0d7c?s=80&d=identicon","web_url":"https://gitlab.com/PhilippHeuer"}}`))

	details, _ := GetProjectDetailsGitLab("gitlab.com", "https://gitlab.com/PhilippHeuer/events4j.git")

	assert.Equal(t, "6364957", details.ID)
	assert.Equal(t, "Events4J", details.Name)
	assert.Equal(t, "events4j", details.NameSlug)
	assert.Equal(t, "PhilippHeuer/events4j", details.Path)
	assert.Equal(t, "philippheuer-events4j", details.PathSlug)
	assert.Equal(t, "PhilippHeuer", details.Namespace)
	assert.Equal(t, "philippheuer", details.NamespaceSlug)
	assert.Equal(t, "Java Event Dispatcher / Consumer", details.Description)
	assert.Equal(t, "", details.Topics)
	assert.Equal(t, "https://gitlab.com/PhilippHeuer/events4j/-/issues/{ID}", details.IssueUrl)
	assert.NotEmpty(t, details.Stargazers)
	assert.NotEmpty(t, details.Forks)
	assert.Equal(t, "https://gitlab.com/PhilippHeuer/events4j", details.Url)
	assert.Equal(t, "master", details.DefaultBranch)
}

func TestGetGitLabBaseURL(t *testing.T) {
	t.Setenv("CI_SERVER_HOST", "gitlab.example.com")
	t.Setenv("CI_SERVER_FQDN", "gitlab.example.com:8443")
	t.Setenv("CI_SERVER_URL", "https://gitlab.example.com:8443/gitlab")
	t.Setenv("CI_API_V4_URL", "https://gitlab.example.com:8443/gitlab/api/v4")

	assert.Equal(t, "https://gitlab.example.com:8443/gitlab/api/v4", GetGitLabBaseURL("gitlab.example.com"))
	assert.Equal(t, "https://gitlab.example.com:8443/gitlab/api/v4", GetGitLabBaseURL("gitlab.example.com:8443"))
	assert.Equal(t, "https://gitlab.com", GetGitLabBaseURL("gitlab.com"))
}

func TestGetGitLabAuth(t *testing.T) {
	t.Setenv("GITLAB_COM_TOKEN", "")
	t.Setenv("GITLAB_TOKEN", "")
	t.Setenv("CI", "true")
	t.Setenv("CI_JOB_TOKEN", "job-token")
	t.Setenv("CI_SERVER_HOST", "gitlab.com")
	t.Setenv("CI_SERVER_FQDN", "gitlab.com")

	token, isJobToken := GetGitLabAuth("gitlab.com")
	assert.Equal(t, "job-token", token)
	assert.True(t, isJobToken)

	// job token must not be sent to other instances
	token, isJobToken = GetGitLabAuth("gitlab.example.com")
	assert.Equal(t, "", token)
	assert.False(t, isJobToken)

	t.Setenv("GITLAB_TOKEN", "personal-token")
	token, isJobToken = GetGitLabAuth("gitlab.com")
	assert.Equal(t, "personal-token", token)
	assert.False(t, isJobToken)
}
