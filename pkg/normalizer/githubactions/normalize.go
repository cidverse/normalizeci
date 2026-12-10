package githubactions

import (
	"encoding/json"
	"fmt"
	"log/slog"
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
	"github.com/google/go-github/v93/github"
	"github.com/gosimple/slug"
)

// Normalize normalizes the environment variables into the common format
func (n Normalizer) Normalize(env map[string]string) (v1.Spec, error) {
	nci := v1.Create(n.name, n.slug)
	eventName := env["GITHUB_EVENT_NAME"]

	// worker
	nci.Worker = v1.Worker{
		Id:      nciutil.FirstNonEmpty([]string{env["RUNNER_TRACKING_ID"], env["RUNNER_NAME"]}),
		Name:    nciutil.FirstNonEmpty([]string{env["RUNNER_NAME"], env["RUNNER_TRACKING_ID"]}),
		Type:    githubWorkerType(env["RUNNER_ENVIRONMENT"]),
		OS:      githubWorkerOS(env),
		Version: "latest", // the runner version is not exposed as environment variable
		Arch:    githubWorkerArch(env["RUNNER_OS"], env["RUNNER_ARCH"]),
	}

	// pipeline
	nci.Pipeline.Id = env["GITHUB_RUN_ID"]
	nci.Pipeline.Trigger = githubTriggerNormalize(eventName)
	nci.Pipeline.StageName = env["GITHUB_WORKFLOW"]
	nci.Pipeline.StageSlug = slug.Make(env["GITHUB_WORKFLOW"])
	nci.Pipeline.JobId = fmt.Sprintf("%s-%s", env["GITHUB_RUN_ID"], env["GITHUB_JOB"])
	nci.Pipeline.JobName = env["GITHUB_JOB"]
	nci.Pipeline.JobSlug = slug.Make(env["GITHUB_JOB"])
	nci.Pipeline.JobStartedAt = time.Now().UTC().Format(time.RFC3339)
	nci.Pipeline.Attempt = env["GITHUB_RUN_ATTEMPT"]
	nci.Pipeline.ConfigFile = githubWorkflowPath(env["GITHUB_WORKFLOW_REF"], env["GITHUB_REPOSITORY"])
	nci.Pipeline.Url = fmt.Sprintf("%s/%s/actions/runs/%s", env["GITHUB_SERVER_URL"], env["GITHUB_REPOSITORY"], env["GITHUB_RUN_ID"])

	// pull request (fallback in case there are issues with the event json)
	if eventName == "pull_request" {
		// GITHUB_REF = refs/pull/<id>/merge
		if splitRef := strings.Split(env["GITHUB_REF"], "/"); len(splitRef) >= 3 && splitRef[1] == "pull" {
			nci.MergeRequest.Id = splitRef[2]
		}
	}
	if eventName == "pull_request" || eventName == "pull_request_target" {
		nci.MergeRequest.SourceBranchName = env["GITHUB_HEAD_REF"]
		nci.MergeRequest.TargetBranchName = env["GITHUB_BASE_REF"]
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
	githubCommitRef(&nci.Commit, env)

	// event payload
	var githubEvent interface{}
	var eventRepository *githubEventRepository
	eventPayload, err := readGithubEventFile(env["GITHUB_EVENT_PATH"])
	if err == nil {
		eventRepository = parseGithubEventRepository(eventPayload)
		githubEvent, err = parseGithubEventPayload(eventName, eventPayload)
		if err != nil {
			slog.With("err", err).With("event", eventName).Debug("failed to parse github event payload")
		}
	}

	// project
	projectData, err := projectdetails.GetProjectDetails(nci.Repository.Kind, nci.Repository.Remote, nci.Repository.HostType, nci.Repository.HostServer)
	if err != nil {
		slog.With("err", err).Warn("failed to get project details from api, using environment and event data")
	}
	nci.Project = githubProject(projectData, env, eventRepository)
	nci.Project.Dir = projectDir
	nci.Project.UID = api.GetProjectUID(nci.Repository, nci.Project)
	nci.Project.PagesUrl = api.GetPagesURL(env, nci.Repository, nci.Project)

	// flags
	nci.Flags.DeployFreeze = "false"

	// query workflow and workflow run
	apiURL := env["GITHUB_API_URL"]
	token := env["GITHUB_TOKEN"]
	wfRun, wf, err := GetGithubWorkflowRun(apiURL, token, env["GITHUB_REPOSITORY"], env["GITHUB_RUN_ID"])
	if err == nil {
		nci.Pipeline.JobStartedAt = wfRun.GetRunStartedAt().UTC().Format(time.RFC3339)
		if nci.Pipeline.ConfigFile == "" {
			nci.Pipeline.ConfigFile = wf.GetPath()
		}

		// the jobs api is only queried if the run api is accessible, RUNNER_NAME is not guaranteed to be unique within a run (same name on repository / organization level runners)
		if env["RUNNER_NAME"] != "" {
			if startedAt, jobErr := GetGithubJobStartedAt(apiURL, token, env["GITHUB_REPOSITORY"], env["GITHUB_RUN_ID"], env["RUNNER_NAME"]); jobErr == nil {
				nci.Pipeline.JobStartedAt = startedAt.UTC().Format(time.RFC3339)
			}
		}
	}

	// event context
	if githubEvent != nil {
		variables := make(map[string]string)

		switch event := githubEvent.(type) {
		case *github.PullRequestEvent:
			nci.MergeRequest = githubMergeRequest(event.GetPullRequest())
		case *github.PullRequestTargetEvent:
			nci.MergeRequest = githubMergeRequest(event.GetPullRequest())
		case *github.MergeGroupEvent:
			mergeGroup := event.GetMergeGroup()
			nci.MergeRequest = v1.MergeRequest{
				SourceBranchName: strings.TrimPrefix(mergeGroup.GetHeadRef(), "refs/heads/"),
				SourceHash:       mergeGroup.GetHeadSHA(),
				TargetBranchName: strings.TrimPrefix(mergeGroup.GetBaseRef(), "refs/heads/"),
				TargetHash:       mergeGroup.GetBaseSHA(),
			}
		case *github.WorkflowDispatchEvent:
			// workflow dispatch event can have custom input parameters
			if event.Inputs != nil {
				var inputs map[string]interface{}
				if err = json.Unmarshal(event.Inputs, &inputs); err != nil {
					slog.With("err", err).Error("failed to unmarshal github workflow dispatch event")
				}

				for key, value := range inputs {
					variables[key] = fmt.Sprintf("%v", value)
				}
			}
		}

		nci.Pipeline.Input = variables
	}

	return nci, nil
}

// githubTriggerNormalize maps GITHUB_EVENT_NAME to the normalized trigger, see https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
func githubTriggerNormalize(eventName string) string {
	switch eventName {
	case "push":
		return common.PipelineTriggerPush
	case "pull_request", "pull_request_target", "merge_group":
		return common.PipelineTriggerMergeRequest
	case "schedule":
		return common.PipelineTriggerSchedule
	case "workflow_dispatch":
		return common.PipelineTriggerManual
	case "repository_dispatch":
		return common.PipelineTriggerAPI
	case "workflow_run":
		return common.PipelineTriggerBuild
	default:
		return common.PipelineTriggerUnknown
	}
}

// githubCommitRef overrides the ref with the values provided by GitHub, as actions/checkout uses a detached HEAD for tags and pull requests
func githubCommitRef(commit *v1.Commit, env map[string]string) {
	refType, refName, refVCS := "", "", ""

	if env["GITHUB_EVENT_NAME"] == "pull_request" && env["GITHUB_HEAD_REF"] != "" {
		// GITHUB_REF is refs/pull/<id>/merge, use the source branch like GitLab merge request pipelines (CI_COMMIT_REF_NAME)
		// the commit hash remains the merge commit created by GitHub, as that is what actions/checkout checks out
		refType, refName, refVCS = "branch", env["GITHUB_HEAD_REF"], "refs/heads/"+env["GITHUB_HEAD_REF"]
	} else if (env["GITHUB_REF_TYPE"] == "branch" || env["GITHUB_REF_TYPE"] == "tag") && env["GITHUB_REF_NAME"] != "" {
		refType, refName, refVCS = env["GITHUB_REF_TYPE"], env["GITHUB_REF_NAME"], env["GITHUB_REF"]
	} else {
		return
	}

	commit.RefType = refType
	commit.RefName = refName
	commit.RefPath = refType + "/" + refName
	commit.RefSlug = slug.Make(refName)
	commit.RefVCS = refVCS
	commit.RefRelease = vcsrepository.ToReleaseName(refName)
}

// githubProject uses the api data if available, missing values are filled with the environment and event payload data
func githubProject(projectData v1.Project, env map[string]string, repo *githubEventRepository) v1.Project {
	p := projectData
	repositoryPath := env["GITHUB_REPOSITORY"]
	_, repositoryName, _ := strings.Cut(repositoryPath, "/")
	hasRepo := repo != nil
	if !hasRepo {
		repo = &githubEventRepository{}
	}

	repoID := ""
	if repo.ID != 0 {
		repoID = strconv.FormatInt(repo.ID, 10)
	}
	p.ID = nciutil.FirstNonEmpty([]string{p.ID, env["GITHUB_REPOSITORY_ID"], repoID})
	p.Name = nciutil.FirstNonEmpty([]string{p.Name, repo.Name, repositoryName})
	p.NameSlug = nciutil.FirstNonEmpty([]string{p.NameSlug, slug.Make(p.Name)})
	p.Path = nciutil.FirstNonEmpty([]string{p.Path, repositoryPath, repo.FullName})
	p.PathSlug = nciutil.FirstNonEmpty([]string{p.PathSlug, slug.Make(p.Path)})
	p.Namespace = nciutil.FirstNonEmpty([]string{p.Namespace, env["GITHUB_REPOSITORY_OWNER"], repo.Owner.Login})
	p.NamespaceSlug = nciutil.FirstNonEmpty([]string{p.NamespaceSlug, slug.Make(p.Namespace)})
	p.DefaultBranch = nciutil.FirstNonEmpty([]string{p.DefaultBranch, repo.DefaultBranch})
	p.Description = nciutil.FirstNonEmpty([]string{p.Description, repo.Description})
	p.Topics = nciutil.FirstNonEmpty([]string{p.Topics, strings.Join(repo.Topics, ",")})
	p.IssueUrl = nciutil.FirstNonEmpty([]string{p.IssueUrl, strings.Replace(repo.IssuesURL, "{/number}", "/{ID}", 1)})
	if hasRepo {
		p.Stargazers = nciutil.FirstNonEmpty([]string{p.Stargazers, strconv.Itoa(repo.StargazersCount)})
		p.Forks = nciutil.FirstNonEmpty([]string{p.Forks, strconv.Itoa(repo.ForksCount)})
	}
	if env["GITHUB_SERVER_URL"] != "" && repositoryPath != "" {
		p.Url = env["GITHUB_SERVER_URL"] + "/" + repositoryPath
	}

	return p
}

func githubMergeRequest(pr *github.PullRequest) v1.MergeRequest {
	return v1.MergeRequest{
		Id:               strconv.Itoa(pr.GetNumber()),
		Title:            pr.GetTitle(),
		SourceBranchName: pr.GetHead().GetRef(),
		SourceHash:       pr.GetHead().GetSHA(),
		TargetBranchName: pr.GetBase().GetRef(),
		TargetHash:       pr.GetBase().GetSHA(),
	}
}

// githubWorkflowPath extracts the workflow file path from GITHUB_WORKFLOW_REF (e.g. octocat/hello-world/.github/workflows/my-workflow.yml@refs/heads/my_branch)
func githubWorkflowPath(workflowRef string, repository string) string {
	if workflowRef == "" {
		return ""
	}
	if idx := strings.LastIndex(workflowRef, "@"); idx >= 0 {
		workflowRef = workflowRef[:idx]
	}
	if repository != "" {
		workflowRef = strings.TrimPrefix(workflowRef, repository+"/")
	}

	return workflowRef
}

// githubWorkerType maps RUNNER_ENVIRONMENT (github-hosted / self-hosted)
func githubWorkerType(runnerEnvironment string) string {
	if runnerEnvironment == "self-hosted" {
		return "github_self_hosted"
	}

	return "github_hosted_vm"
}

// githubWorkerOS returns the runner image (GitHub-hosted only) or the runner os
func githubWorkerOS(env map[string]string) string {
	if env["ImageOS"] != "" {
		return env["ImageOS"] + ":" + env["ImageVersion"]
	}

	return strings.ToLower(env["RUNNER_OS"])
}

// githubWorkerArch maps RUNNER_OS (Linux, Windows, macOS) and RUNNER_ARCH (X86, X64, ARM, ARM64) to the go os/arch format
func githubWorkerArch(runnerOS string, runnerArch string) string {
	osMap := map[string]string{"Linux": "linux", "Windows": "windows", "macOS": "darwin"}
	archMap := map[string]string{"X86": "386", "X64": "amd64", "ARM": "arm", "ARM64": "arm64"}

	goos, osOk := osMap[runnerOS]
	goarch, archOk := archMap[runnerArch]
	if !osOk || !archOk {
		return runtime.GOOS + "/" + runtime.GOARCH
	}

	return goos + "/" + goarch
}
