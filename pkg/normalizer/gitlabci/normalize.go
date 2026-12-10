package gitlabci

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/cidverse/normalizeci/pkg/ncispec/common"
	v1 "github.com/cidverse/normalizeci/pkg/ncispec/v1"
	"github.com/cidverse/normalizeci/pkg/nciutil"
	"github.com/cidverse/normalizeci/pkg/normalizer/api"
	"github.com/cidverse/normalizeci/pkg/projectdetails"
	"github.com/cidverse/normalizeci/pkg/vcsrepository"
	"github.com/gosimple/slug"
)

// Normalize normalizes the environment variables into the common format
func (n Normalizer) Normalize(env map[string]string) (v1.Spec, error) {
	nci := v1.Create(n.name, n.slug)

	// worker
	workerArch := nciutil.FirstNonEmpty([]string{env["CI_RUNNER_EXECUTABLE_ARCH"], runtime.GOOS + "/" + runtime.GOARCH})
	nci.Worker = v1.Worker{
		Id:      env["CI_RUNNER_ID"],
		Name:    env["CI_RUNNER_DESCRIPTION"],
		Type:    gitlabWorkerType(env["CI_RUNNER_DESCRIPTION"]),
		OS:      nciutil.FirstNonEmpty([]string{env["CI_JOB_IMAGE"], strings.SplitN(workerArch, "/", 2)[0]}),
		Version: env["CI_RUNNER_VERSION"],
		Arch:    workerArch,
	}

	// pipeline
	nci.Pipeline.Id = env["CI_PIPELINE_ID"]
	nci.Pipeline.Trigger = gitlabTriggerNormalize(env["CI_PIPELINE_SOURCE"])
	nci.Pipeline.StageName = env["CI_JOB_STAGE"]
	nci.Pipeline.StageSlug = slug.Make(env["CI_JOB_STAGE"])
	nci.Pipeline.JobId = env["CI_JOB_ID"]
	nci.Pipeline.JobName = env["CI_JOB_NAME"]
	nci.Pipeline.JobSlug = slug.Make(env["CI_JOB_NAME"])
	nci.Pipeline.JobStartedAt = env["CI_JOB_STARTED_AT"]
	nci.Pipeline.Attempt = gitlabAttempt(env["CI_JOB_RETRY_COUNT"])
	nci.Pipeline.ConfigFile = nciutil.FirstNonEmpty([]string{env["CI_CONFIG_PATH"], ".gitlab-ci.yml"})
	nci.Pipeline.Url = nciutil.FirstNonEmpty([]string{env["CI_PIPELINE_URL"], env["CI_JOB_URL"]})

	// merge request
	if mergeRequestId, isMergeRequest := env["CI_MERGE_REQUEST_IID"]; isMergeRequest {
		nci.MergeRequest.Id = mergeRequestId
		nci.MergeRequest.Title = env["CI_MERGE_REQUEST_TITLE"]
		nci.MergeRequest.SourceBranchName = env["CI_MERGE_REQUEST_SOURCE_BRANCH_NAME"]
		nci.MergeRequest.TargetBranchName = env["CI_MERGE_REQUEST_TARGET_BRANCH_NAME"]
		// the *_BRANCH_SHA variables are only set in merged results pipelines, detached merge request pipelines run on the source head (CI_COMMIT_SHA)
		nci.MergeRequest.SourceHash = nciutil.FirstNonEmpty([]string{env["CI_MERGE_REQUEST_SOURCE_BRANCH_SHA"], env["CI_COMMIT_SHA"]})
		// fallback is the merge base of source and target, which is the closest value available in detached merge request pipelines
		nci.MergeRequest.TargetHash = nciutil.FirstNonEmpty([]string{env["CI_MERGE_REQUEST_TARGET_BRANCH_SHA"], env["CI_MERGE_REQUEST_DIFF_BASE_SHA"]})
	} else if pullRequestId, isExternalPullRequest := env["CI_EXTERNAL_PULL_REQUEST_IID"]; isExternalPullRequest {
		// external pull requests (GitHub repositories connected via CI/CD for external repositories)
		nci.MergeRequest.Id = pullRequestId
		nci.MergeRequest.SourceBranchName = env["CI_EXTERNAL_PULL_REQUEST_SOURCE_BRANCH_NAME"]
		nci.MergeRequest.SourceHash = env["CI_EXTERNAL_PULL_REQUEST_SOURCE_BRANCH_SHA"]
		nci.MergeRequest.TargetBranchName = env["CI_EXTERNAL_PULL_REQUEST_TARGET_BRANCH_NAME"]
		nci.MergeRequest.TargetHash = env["CI_EXTERNAL_PULL_REQUEST_TARGET_BRANCH_SHA"]
	}

	// repository
	projectDir, err := api.ResolveProjectDir(n.projectDir)
	if err != nil {
		return nci, fmt.Errorf("failed to find project directory: %v", err)
	}
	vcsData, err := vcsrepository.GetVCSRepositoryInformation(projectDir)
	if err != nil {
		return nci, fmt.Errorf("failed to get repository details: %v", err)
	}
	nci.Repository = vcsData.Repository
	nci.Commit = vcsData.Commit
	if len(env["CI_COMMIT_TAG"]) > 0 {
		nci.Commit.RefType = "tag"
		nci.Commit.RefName = env["CI_COMMIT_TAG"]
		nci.Commit.RefPath = nci.Commit.RefType + "/" + env["CI_COMMIT_TAG"]
		nci.Commit.RefSlug = slug.Make(env["CI_COMMIT_TAG"])
		nci.Commit.RefVCS = "refs/tags/" + env["CI_COMMIT_TAG"]
	} else {
		nci.Commit.RefType = "branch"
		nci.Commit.RefName = env["CI_COMMIT_REF_NAME"]
		nci.Commit.RefPath = nci.Commit.RefType + "/" + env["CI_COMMIT_REF_NAME"]
		nci.Commit.RefSlug = slug.Make(env["CI_COMMIT_REF_NAME"])
		nci.Commit.RefVCS = "refs/heads/" + env["CI_COMMIT_REF_NAME"]
	}
	nci.Commit.RefRelease = vcsrepository.ToReleaseName(nci.Commit.RefName)
	if ts, tsErr := time.Parse(time.RFC3339, env["CI_COMMIT_TIMESTAMP"]); tsErr == nil {
		nci.Commit.Timestamp = ts.UTC().Format(time.RFC3339)
	}

	// project details
	projectData, err := projectdetails.GetProjectDetails(nci.Repository.Kind, nci.Repository.Remote, nci.Repository.HostType, nci.Repository.HostServer)
	if err != nil {
		// CI_JOB_TOKEN read_project access is pending for 8 years (https://gitlab.com/gitlab-org/gitlab/-/issues/17511)
	}
	nci.Project.ID = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_ID"), projectData.ID})
	nci.Project.Name = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_TITLE"), projectData.Name})
	nci.Project.NameSlug = nciutil.FirstNonEmpty([]string{slug.Make(nci.Project.Name), projectData.NameSlug})
	nci.Project.Namespace = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_NAMESPACE"), projectData.Namespace})
	nci.Project.NamespaceSlug = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_NAMESPACE_SLUG"), slug.Make(nci.Project.Namespace), projectData.NamespaceSlug})
	nci.Project.Path = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_PATH"), projectData.Path})
	nci.Project.PathSlug = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_PATH_SLUG"), projectData.PathSlug})
	nci.Project.Description = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_DESCRIPTION"), projectData.Description})
	nci.Project.Topics = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_TOPICS"), projectData.Topics})
	nci.Project.IssueUrl = nciutil.FirstNonEmpty([]string{projectData.IssueUrl})
	nci.Project.Stargazers = nciutil.FirstNonEmpty([]string{projectData.Stargazers})
	nci.Project.Forks = nciutil.FirstNonEmpty([]string{projectData.Forks})
	nci.Project.DefaultBranch = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_DEFAULT_BRANCH"), projectData.DefaultBranch})
	nci.Project.Url = nciutil.FirstNonEmpty([]string{nciutil.GetValueFromMap(env, "CI_PROJECT_URL"), projectData.Url})
	nci.Project.Dir = projectDir
	nci.Project.UID = api.GetProjectUID(nci.Repository, nci.Project)
	nci.Project.PagesUrl = api.GetPagesURL(env, nci.Repository, nci.Project)

	// flags
	if _, ok := env["CI_DEPLOY_FREEZE"]; ok {
		nci.Flags.DeployFreeze = env["CI_DEPLOY_FREEZE"]
	} else {
		nci.Flags.DeployFreeze = "false"
	}

	// custom input parameters
	if env["CI_JOB_TOKEN"] == "" {
		return nci, nil
	}
	variables, err := GetGitlabPipelineRun(nciutil.FirstNonEmpty([]string{env["CI_API_V4_URL"], env["CI_SERVER_URL"]}), env["CI_PROJECT_ID"], env["CI_PIPELINE_ID"], env["CI_JOB_TOKEN"])
	if err == nil {
		v := make(map[string]string)

		for _, variable := range variables {
			v[variable.Key] = variable.Value
		}

		nci.Pipeline.Input = v
	}

	return nci, nil
}

// gitlabTriggerNormalize maps CI_PIPELINE_SOURCE to the normalized trigger, see https://docs.gitlab.com/ci/jobs/job_rules/#ci_pipeline_source-predefined-variable
func gitlabTriggerNormalize(input string) string {
	switch input {
	case "push":
		return common.PipelineTriggerPush
	case "merge_request_event", "external_pull_request_event":
		return common.PipelineTriggerMergeRequest
	case "schedule", "security_orchestration_policy":
		return common.PipelineTriggerSchedule
	case "web", "webide", "ondemand_dast_scan", "ondemand_dast_validation":
		return common.PipelineTriggerManual
	case "api", "chat":
		return common.PipelineTriggerAPI
	case "trigger":
		return common.PipelineTriggerTrigger
	case "pipeline", "parent_pipeline":
		return common.PipelineTriggerBuild
	default:
		return common.PipelineTriggerUnknown
	}
}

// gitlabAttempt converts CI_JOB_RETRY_COUNT (GitLab 19.3+, 0 on the first run) into the attempt number
func gitlabAttempt(retryCount string) string {
	if count, err := strconv.Atoi(retryCount); err == nil && count >= 0 {
		return strconv.Itoa(count + 1)
	}

	return "1"
}

// gitlabWorkerType detects GitLab-hosted runners on GitLab.com based on the runner description (e.g. 3-green.saas-linux-small-amd64.runners-manager.gitlab.com/default)
func gitlabWorkerType(runnerDescription string) string {
	if strings.Contains(runnerDescription, ".runners-manager.gitlab.com") {
		return "gitlab_hosted_vm"
	}

	return "gitlab_self_hosted"
}
