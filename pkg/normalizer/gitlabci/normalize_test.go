package gitlabci

import (
	_ "embed"
	"runtime"
	"testing"

	"github.com/cidverse/normalizeci/pkg/nciutil"
	"github.com/stretchr/testify/assert"
)

func TestNormalizer_Normalize_Common(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{})

	assert.NoError(t, err)
	assert.Equal(t, "true", normalized.Found)
	assert.Equal(t, "1.0.0", normalized.Version)
	assert.Equal(t, normalizer.name, normalized.ServiceName)
	assert.Equal(t, normalizer.slug, normalized.ServiceSlug)
}

func TestNormalizer_Normalize_Worker(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_RUNNER_ID":          "12270837",
		"CI_RUNNER_DESCRIPTION": "4-blue.shared.runners-manager.gitlab.com/default",
		"CI_RUNNER_VERSION":     "14.10.0~beta.50.g1f2fe53e",
	})

	assert.NoError(t, err)
	assert.Equal(t, "12270837", normalized.Worker.Id)
	assert.Equal(t, "4-blue.shared.runners-manager.gitlab.com/default", normalized.Worker.Name)
	assert.Equal(t, "gitlab_hosted_vm", normalized.Worker.Type)
	assert.Equal(t, runtime.GOOS, normalized.Worker.OS)
	assert.Equal(t, "14.10.0~beta.50.g1f2fe53e", normalized.Worker.Version)
	assert.Equal(t, runtime.GOOS+"/"+runtime.GOARCH, normalized.Worker.Arch)
}

func TestNormalizer_Normalize_WorkerSelfHosted(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_RUNNER_ID":              "42",
		"CI_RUNNER_DESCRIPTION":     "my-runner",
		"CI_RUNNER_VERSION":         "18.6.0",
		"CI_RUNNER_EXECUTABLE_ARCH": "linux/arm64",
		"CI_JOB_IMAGE":              "golang:1.25",
	})

	assert.NoError(t, err)
	assert.Equal(t, "gitlab_self_hosted", normalized.Worker.Type)
	assert.Equal(t, "golang:1.25", normalized.Worker.OS)
	assert.Equal(t, "linux/arm64", normalized.Worker.Arch)
}

func TestNormalizer_Normalize_Pipeline(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_PIPELINE_ID":     "535898514",
		"CI_PIPELINE_SOURCE": "push",
		"CI_JOB_STAGE":       "build",
		"CI_JOB_ID":          "build",
		"CI_JOB_NAME":        "build",
		"CI_JOB_STARTED_AT":  "2022-05-10T20:20:01Z",
		"CI_JOB_URL":         "https://gitlab.com/cidverse/cienvsamples/-/jobs/2438765887",
	})

	assert.NoError(t, err)
	assert.Equal(t, "535898514", normalized.Pipeline.Id)
	assert.Equal(t, "push", normalized.Pipeline.Trigger)
	assert.Equal(t, "build", normalized.Pipeline.StageName)
	assert.Equal(t, "build", normalized.Pipeline.StageSlug)
	assert.Equal(t, "build", normalized.Pipeline.JobName)
	assert.Equal(t, "build", normalized.Pipeline.JobSlug)
	assert.Equal(t, "2022-05-10T20:20:01Z", normalized.Pipeline.JobStartedAt)
	assert.Equal(t, "1", normalized.Pipeline.Attempt)
	assert.Equal(t, ".gitlab-ci.yml", normalized.Pipeline.ConfigFile)
	assert.Equal(t, "https://gitlab.com/cidverse/cienvsamples/-/jobs/2438765887", normalized.Pipeline.Url)
}

func TestNormalizer_Normalize_PipelineExtended(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_PIPELINE_ID":      "535898514",
		"CI_PIPELINE_SOURCE":  "web",
		"CI_PIPELINE_URL":     "https://gitlab.com/cidverse/cienvsamples/-/pipelines/535898514",
		"CI_JOB_URL":          "https://gitlab.com/cidverse/cienvsamples/-/jobs/2438765887",
		"CI_JOB_RETRY_COUNT":  "2",
		"CI_CONFIG_PATH":      "ci/custom.yml",
		"CI_COMMIT_TIMESTAMP": "2022-05-10T22:20:01+02:00",
	})

	assert.NoError(t, err)
	assert.Equal(t, "manual", normalized.Pipeline.Trigger)
	assert.Equal(t, "3", normalized.Pipeline.Attempt)
	assert.Equal(t, "ci/custom.yml", normalized.Pipeline.ConfigFile)
	assert.Equal(t, "https://gitlab.com/cidverse/cienvsamples/-/pipelines/535898514", normalized.Pipeline.Url)
	assert.Equal(t, "2022-05-10T20:20:01Z", normalized.Commit.Timestamp)
}

func TestGitlabTriggerNormalize(t *testing.T) {
	cases := map[string]string{
		"push":                          "push",
		"merge_request_event":           "merge_request",
		"external_pull_request_event":   "merge_request",
		"schedule":                      "schedule",
		"security_orchestration_policy": "schedule",
		"web":                           "manual",
		"webide":                        "manual",
		"ondemand_dast_scan":            "manual",
		"api":                           "api",
		"chat":                          "api",
		"trigger":                       "trigger",
		"pipeline":                      "build",
		"parent_pipeline":               "build",
		"external":                      "unknown",
		"":                              "unknown",
	}
	for input, expected := range cases {
		assert.Equal(t, expected, gitlabTriggerNormalize(input), "input: %q", input)
	}
}

func TestGitlabAttempt(t *testing.T) {
	assert.Equal(t, "1", gitlabAttempt(""))
	assert.Equal(t, "1", gitlabAttempt("0"))
	assert.Equal(t, "4", gitlabAttempt("3"))
	assert.Equal(t, "1", gitlabAttempt("invalid"))
	assert.Equal(t, "1", gitlabAttempt("-1"))
}

func TestNormalizer_Normalize_MergeRequest(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_MERGE_REQUEST_IID":                "153",
		"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "feat/new-feature",
		"CI_MERGE_REQUEST_TARGET_BRANCH_NAME": "main",
	})

	assert.NoError(t, err)
	assert.Equal(t, "153", normalized.MergeRequest.Id)
	assert.Equal(t, "feat/new-feature", normalized.MergeRequest.SourceBranchName)
	assert.Equal(t, "main", normalized.MergeRequest.TargetBranchName)
}

func TestNormalizer_Normalize_MergeRequestMergedResult(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_COMMIT_SHA":                       "cccccccccccccccccccccccccccccccccccccccc",
		"CI_MERGE_REQUEST_IID":                "153",
		"CI_MERGE_REQUEST_TITLE":              "feat: new feature",
		"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "feat/new-feature",
		"CI_MERGE_REQUEST_SOURCE_BRANCH_SHA":  "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"CI_MERGE_REQUEST_TARGET_BRANCH_NAME": "main",
		"CI_MERGE_REQUEST_TARGET_BRANCH_SHA":  "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"CI_MERGE_REQUEST_DIFF_BASE_SHA":      "dddddddddddddddddddddddddddddddddddddddd",
	})

	assert.NoError(t, err)
	assert.Equal(t, "feat: new feature", normalized.MergeRequest.Title)
	assert.Equal(t, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", normalized.MergeRequest.SourceHash)
	assert.Equal(t, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", normalized.MergeRequest.TargetHash)
}

func TestNormalizer_Normalize_MergeRequestDetached(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_COMMIT_SHA":                  "cccccccccccccccccccccccccccccccccccccccc",
		"CI_MERGE_REQUEST_IID":           "153",
		"CI_MERGE_REQUEST_DIFF_BASE_SHA": "dddddddddddddddddddddddddddddddddddddddd",
	})

	assert.NoError(t, err)
	assert.Equal(t, "cccccccccccccccccccccccccccccccccccccccc", normalized.MergeRequest.SourceHash)
	assert.Equal(t, "dddddddddddddddddddddddddddddddddddddddd", normalized.MergeRequest.TargetHash)
}

func TestNormalizer_Normalize_ExternalPullRequest(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_PIPELINE_SOURCE":                          "external_pull_request_event",
		"CI_EXTERNAL_PULL_REQUEST_IID":                "12",
		"CI_EXTERNAL_PULL_REQUEST_SOURCE_BRANCH_NAME": "feat/new-feature",
		"CI_EXTERNAL_PULL_REQUEST_SOURCE_BRANCH_SHA":  "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"CI_EXTERNAL_PULL_REQUEST_TARGET_BRANCH_NAME": "main",
		"CI_EXTERNAL_PULL_REQUEST_TARGET_BRANCH_SHA":  "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	})

	assert.NoError(t, err)
	assert.Equal(t, "merge_request", normalized.Pipeline.Trigger)
	assert.Equal(t, "12", normalized.MergeRequest.Id)
	assert.Equal(t, "feat/new-feature", normalized.MergeRequest.SourceBranchName)
	assert.Equal(t, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", normalized.MergeRequest.SourceHash)
	assert.Equal(t, "main", normalized.MergeRequest.TargetBranchName)
	assert.Equal(t, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", normalized.MergeRequest.TargetHash)
}

func TestNormalizer_Normalize_Project(t *testing.T) {
	nciutil.MockVCSClient(t)

	var normalizer = NewNormalizer()
	var normalized, err = normalizer.Normalize(map[string]string{
		"CI_PROJECT_ID":          "35974876",
		"CI_PROJECT_TITLE":       "cienvsamples",
		"CI_PROJECT_NAME":        "cienvsamples",
		"CI_PROJECT_PATH":        "cidverse/cienvsamples",
		"CI_PROJECT_PATH_SLUG":   "cidverse-cienvsamples",
		"CI_PROJECT_NAMESPACE":   "cidverse",
		"CI_PROJECT_TOPICS":      "ci,golang",
		"CI_PROJECT_DESCRIPTION": "A tool to turn the continuous integration / deployment variables into a common format for generally usable scripts without any dependencies.",
		"CI_DEFAULT_BRANCH":      "main",
		"CI_PROJECT_URL":         "https://gitlab.com/cidverse/cienvsamples",
	})

	assert.NoError(t, err)
	assert.Equal(t, "35974876", normalized.Project.ID)
	assert.Equal(t, "cienvsamples", normalized.Project.Name)
	assert.Equal(t, "cidverse/cienvsamples", normalized.Project.Path)
	assert.Equal(t, "cidverse-cienvsamples", normalized.Project.PathSlug)
	assert.Equal(t, "cienvsamples", normalized.Project.NameSlug)
	assert.Equal(t, "cidverse", normalized.Project.Namespace)
	assert.Equal(t, "cidverse", normalized.Project.NamespaceSlug)
	assert.Equal(t, "ci,golang", normalized.Project.Topics)
	assert.Equal(t, "A tool to turn the continuous integration / deployment variables into a common format for generally usable scripts without any dependencies.", normalized.Project.Description)
	assert.Equal(t, "main", normalized.Project.DefaultBranch)
	assert.Equal(t, "https://gitlab.com/cidverse/cienvsamples", normalized.Project.Url)
}

func TestNormalizer_Normalize_WorkflowAPI(t *testing.T) {

}
