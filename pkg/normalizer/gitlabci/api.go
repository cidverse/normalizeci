package gitlabci

import (
	"net/http"
	"strconv"

	"github.com/cidverse/normalizeci/pkg/projectdetails"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

var gitlabMockClient *http.Client

// GetGitlabPipelineRun queries the variables passed to the pipeline (e.g. via web, api or trigger) using the CI job token
//
// Parameters:
//   - server: CI_API_V4_URL or CI_SERVER_URL
//   - project: CI_PROJECT_ID
//   - pipelineIdText: CI_PIPELINE_ID
//   - jobToken: CI_JOB_TOKEN, sent as Job-Token header
func GetGitlabPipelineRun(server string, project string, pipelineIdText string, jobToken string) ([]*gitlab.PipelineVariable, error) {
	pipelineId, err := strconv.ParseInt(pipelineIdText, 10, 64)
	if err != nil {
		return nil, err
	}

	client, err := projectdetails.NewGitLabClient(server, jobToken, true, gitlabMockClient)
	if err != nil {
		return nil, err
	}

	variables, _, err := client.Pipelines.GetPipelineVariables(project, pipelineId)
	if err != nil {
		return nil, err
	}

	return variables, nil
}
