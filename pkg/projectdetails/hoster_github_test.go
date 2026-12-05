package projectdetails

import (
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
)

func TestGetProjectDetailsGitHub(t *testing.T) {
	githubMockClient = &http.Client{}
	httpmock.ActivateNonDefault(githubMockClient)
	defer httpmock.DeactivateAndReset()
	httpmock.RegisterResponder("GET", "https://api.github.com/repos/cidverse/normalizeci", httpmock.NewStringResponder(200, `{"id":205438004,"node_id":"MDEwOlJlcG9zaXRvcnkyMDU0MzgwMDQ=","name":"normalizeci","full_name":"cidverse/normalizeci","private":false,"owner":{"login":"cidverse","id":84687161,"node_id":"MDEyOk9yZ2FuaXphdGlvbjg0Njg3MTYx","avatar_url":"https://avatars.githubusercontent.com/u/84687161?v=4","gravatar_id":"","url":"https://api.github.com/users/cidverse","html_url":"https://github.com/cidverse","followers_url":"https://api.github.com/users/cidverse/followers","following_url":"https://api.github.com/users/cidverse/following{/other_user}","gists_url":"https://api.github.com/users/cidverse/gists{/gist_id}","starred_url":"https://api.github.com/users/cidverse/starred{/owner}{/repo}","subscriptions_url":"https://api.github.com/users/cidverse/subscriptions","organizations_url":"https://api.github.com/users/cidverse/orgs","repos_url":"https://api.github.com/users/cidverse/repos","events_url":"https://api.github.com/users/cidverse/events{/privacy}","received_events_url":"https://api.github.com/users/cidverse/received_events","type":"Organization","site_admin":false},"html_url":"https://github.com/cidverse/normalizeci","description":"A tool to turn the continuous integration / deployment variables into a common format for generally usable scripts without any dependencies.","fork":false,"url":"https://api.github.com/repos/cidverse/normalizeci","forks_url":"https://api.github.com/repos/cidverse/normalizeci/forks","keys_url":"https://api.github.com/repos/cidverse/normalizeci/keys{/key_id}","collaborators_url":"https://api.github.com/repos/cidverse/normalizeci/collaborators{/collaborator}","teams_url":"https://api.github.com/repos/cidverse/normalizeci/teams","hooks_url":"https://api.github.com/repos/cidverse/normalizeci/hooks","issue_events_url":"https://api.github.com/repos/cidverse/normalizeci/issues/events{/number}","events_url":"https://api.github.com/repos/cidverse/normalizeci/events","assignees_url":"https://api.github.com/repos/cidverse/normalizeci/assignees{/user}","branches_url":"https://api.github.com/repos/cidverse/normalizeci/branches{/branch}","tags_url":"https://api.github.com/repos/cidverse/normalizeci/tags","blobs_url":"https://api.github.com/repos/cidverse/normalizeci/git/blobs{/sha}","git_tags_url":"https://api.github.com/repos/cidverse/normalizeci/git/tags{/sha}","git_refs_url":"https://api.github.com/repos/cidverse/normalizeci/git/refs{/sha}","trees_url":"https://api.github.com/repos/cidverse/normalizeci/git/trees{/sha}","statuses_url":"https://api.github.com/repos/cidverse/normalizeci/statuses/{sha}","languages_url":"https://api.github.com/repos/cidverse/normalizeci/languages","stargazers_url":"https://api.github.com/repos/cidverse/normalizeci/stargazers","contributors_url":"https://api.github.com/repos/cidverse/normalizeci/contributors","subscribers_url":"https://api.github.com/repos/cidverse/normalizeci/subscribers","subscription_url":"https://api.github.com/repos/cidverse/normalizeci/subscription","commits_url":"https://api.github.com/repos/cidverse/normalizeci/commits{/sha}","git_commits_url":"https://api.github.com/repos/cidverse/normalizeci/git/commits{/sha}","comments_url":"https://api.github.com/repos/cidverse/normalizeci/comments{/number}","issue_comment_url":"https://api.github.com/repos/cidverse/normalizeci/issues/comments{/number}","contents_url":"https://api.github.com/repos/cidverse/normalizeci/contents/{+path}","compare_url":"https://api.github.com/repos/cidverse/normalizeci/compare/{base}...{head}","merges_url":"https://api.github.com/repos/cidverse/normalizeci/merges","archive_url":"https://api.github.com/repos/cidverse/normalizeci/{archive_format}{/ref}","downloads_url":"https://api.github.com/repos/cidverse/normalizeci/downloads","issues_url":"https://api.github.com/repos/cidverse/normalizeci/issues{/number}","pulls_url":"https://api.github.com/repos/cidverse/normalizeci/pulls{/number}","milestones_url":"https://api.github.com/repos/cidverse/normalizeci/milestones{/number}","notifications_url":"https://api.github.com/repos/cidverse/normalizeci/notifications{?since,all,participating}","labels_url":"https://api.github.com/repos/cidverse/normalizeci/labels{/name}","releases_url":"https://api.github.com/repos/cidverse/normalizeci/releases{/id}","deployments_url":"https://api.github.com/repos/cidverse/normalizeci/deployments","created_at":"2019-08-30T18:38:10Z","updated_at":"2023-01-31T17:32:08Z","pushed_at":"2023-02-22T19:38:05Z","git_url":"git://github.com/cidverse/normalizeci.git","ssh_url":"git@github.com:cidverse/normalizeci.git","clone_url":"https://github.com/cidverse/normalizeci.git","svn_url":"https://github.com/cidverse/normalizeci","homepage":"","size":374,"stargazers_count":4,"watchers_count":4,"language":"Go","has_issues":true,"has_projects":true,"has_downloads":true,"has_wiki":true,"has_pages":false,"has_discussions":true,"forks_count":0,"mirror_url":null,"archived":false,"disabled":false,"open_issues_count":0,"license":{"key":"mit","name":"MIT License","spdx_id":"MIT","url":"https://api.github.com/licenses/mit","node_id":"MDc6TGljZW5zZTEz"},"allow_forking":true,"is_template":false,"web_commit_signoff_required":false,"topics":["cicd","normalization"],"visibility":"public","forks":0,"open_issues":0,"watchers":4,"default_branch":"main","temp_clone_token":null,"organization":{"login":"cidverse","id":84687161,"node_id":"MDEyOk9yZ2FuaXphdGlvbjg0Njg3MTYx","avatar_url":"https://avatars.githubusercontent.com/u/84687161?v=4","gravatar_id":"","url":"https://api.github.com/users/cidverse","html_url":"https://github.com/cidverse","followers_url":"https://api.github.com/users/cidverse/followers","following_url":"https://api.github.com/users/cidverse/following{/other_user}","gists_url":"https://api.github.com/users/cidverse/gists{/gist_id}","starred_url":"https://api.github.com/users/cidverse/starred{/owner}{/repo}","subscriptions_url":"https://api.github.com/users/cidverse/subscriptions","organizations_url":"https://api.github.com/users/cidverse/orgs","repos_url":"https://api.github.com/users/cidverse/repos","events_url":"https://api.github.com/users/cidverse/events{/privacy}","received_events_url":"https://api.github.com/users/cidverse/received_events","type":"Organization","site_admin":false},"network_count":0,"subscribers_count":1}`))

	details, _ := GetProjectDetailsGitHub("github.com", "https://github.com/cidverse/normalizeci.git")

	assert.Equal(t, "205438004", details.ID)
	assert.Equal(t, "normalizeci", details.Name)
	assert.Equal(t, "normalizeci", details.NameSlug)
	assert.Equal(t, "cidverse/normalizeci", details.Path)
	assert.Equal(t, "cidverse-normalizeci", details.PathSlug)
	assert.Equal(t, "cidverse", details.Namespace)
	assert.Equal(t, "cidverse", details.NamespaceSlug)
	assert.Equal(t, "A tool to turn the continuous integration / deployment variables into a common format for generally usable scripts without any dependencies.", details.Description)
	assert.Equal(t, "cicd,normalization", details.Topics)
	assert.Equal(t, "https://api.github.com/repos/cidverse/normalizeci/issues/{ID}", details.IssueUrl)
	assert.NotEmpty(t, details.Stargazers)
	assert.NotEmpty(t, details.Forks)
	assert.Equal(t, "https://github.com/cidverse/normalizeci", details.Url)
	assert.Equal(t, "main", details.DefaultBranch)
}

func TestGetGitHubAPIURL(t *testing.T) {
	t.Setenv("GITHUB_SERVER_URL", "https://ghes.example.com")
	t.Setenv("GITHUB_API_URL", "https://ghes.example.com/api/v3")

	assert.Equal(t, "https://ghes.example.com/api/v3", GetGitHubAPIURL("ghes.example.com"))
	assert.Equal(t, "", GetGitHubAPIURL("github.com"))
	assert.Equal(t, "https://other.example.com/api/v3", GetGitHubAPIURL("other.example.com"))
}

func TestGetGitHubToken(t *testing.T) {
	t.Setenv("GITHUB_COM_TOKEN", "")
	t.Setenv("GHES_EXAMPLE_COM_TOKEN", "")
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_TOKEN", "workflow-token")
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")

	assert.Equal(t, "workflow-token", GetGitHubToken("github.com"))
	// workflow token must not be sent to other hosts
	assert.Equal(t, "", GetGitHubToken("ghes.example.com"))
}

func TestNewGitHubClientEnterprise(t *testing.T) {
	client, err := NewGitHubClient("https://ghes.example.com/api/v3", "", nil)
	assert.NoError(t, err)
	assert.Equal(t, "https://ghes.example.com/api/v3/", client.BaseURL())
	assert.Equal(t, "https://ghes.example.com/api/uploads/", client.UploadURL())
}
