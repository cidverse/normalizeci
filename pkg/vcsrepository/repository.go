package vcsrepository

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/cidverse/go-vcs"
	v1 "github.com/cidverse/normalizeci/pkg/ncispec/v1"
	"github.com/gosimple/slug"
)

type RepositoryInformation struct {
	Repository v1.Repository
	Commit     v1.Commit
}

// GetVCSRepositoryInformation detects the repository type and gathers normalized information from the repository
func GetVCSRepositoryInformation(dir string) (RepositoryInformation, error) {
	// init with default values
	result := RepositoryInformation{
		Repository: v1.Repository{
			Kind:   "none",
			Remote: "local",
			Status: "clean",
		},
		Commit: v1.Commit{
			RefType: "unknown",
			RefName: "unknown",
		},
	}

	// supported repository type
	client, clientErr := vcs.GetVCSClient(dir)
	if clientErr != nil {
		return result, fmt.Errorf("failed to initialize vcs client: %w", clientErr)
	}

	// repository type and remote
	result.Repository.Kind = client.VCSType()
	// strip credentials (e.g. GitLab CI sets origin to CI_REPOSITORY_URL, which embeds the job token)
	result.Repository.Remote = StripRemoteCredentials(client.VCSRemote())
	result.Repository.HostServer = client.VCSHostServer(result.Repository.Remote)
	result.Repository.HostServerSlug = slug.Make(result.Repository.HostServer)
	result.Repository.HostType = client.VCSHostType(result.Repository.HostServer)

	// repository head
	head, headErr := client.VCSHead()
	if headErr != nil {
		return result, fmt.Errorf("failed to get repository head: %w", headErr)
	}
	refName := head.Value
	if head.Type == "tag" {
		refName = strings.TrimPrefix(strings.TrimPrefix(refName, "tags/"), "refs/tags/")
	}
	result.Commit.RefType = head.Type
	result.Commit.RefName = refName
	result.Commit.RefSlug = slug.Make(refName)
	result.Commit.RefPath = head.Type + "/" + refName
	result.Commit.RefVCS = client.VCSRefToInternalRef(head)

	// release name (=name, but without leading v, without slash)
	result.Commit.RefRelease = ToReleaseName(result.Commit.RefName)

	// repository status (data[ncispec.NCI_REPOSITORY_STATUS])
	// TODO: current isClean by go-git detects newlines as change, see https://github.com/go-git/go-git/issues/436
	/*
		workTree, workTreeErr := repository.Worktree()
		if workTreeErr == nil {
			workTreeStatus, workTreeStatusErr := workTree.Status()
			if workTreeStatusErr == nil {
				for file, fileStatus := range workTreeStatus {
					if ignoreMatcher.MatchesPath(file) {
						continue
					}

					// check for "dirty" files in the local repository
					if fileStatus.Worktree != git.Unmodified || fileStatus.Staging != git.Unmodified {
						// data[ncispec.NCI_REPOSITORY_STATUS] = "dirty"
						// break
					}
				}
			}
		}
	*/

	// commit info
	commit, commitErr := client.FindCommitByHash(head.Hash, false)
	if commitErr != nil {
		return result, fmt.Errorf("commit hash [%s] in repo [%s] not found: %w", dir, head.Hash, commitErr)
	}

	result.Commit.Hash = commit.Hash
	result.Commit.HashShort = commit.ShortHash
	result.Commit.Title = commit.Message
	result.Commit.Description = commit.Description
	result.Commit.AuthorName = commit.Author.Name
	result.Commit.AuthorEmail = commit.Author.Email
	result.Commit.CommitterName = commit.Committer.Name
	result.Commit.CommitterEmail = commit.Committer.Email
	result.Commit.Count = strconv.Itoa(0)
	if !commit.CommittedAt.IsZero() {
		result.Commit.Timestamp = commit.CommittedAt.UTC().Format(time.RFC3339)
	}

	// TODO: commit count (only if clone is not shallow)

	return result, nil
}

func ToReleaseName(input string) string {
	input = slug.Substitute(input, map[string]string{
		"/": "-",
	})

	return strings.TrimLeft(input, "v")
}
