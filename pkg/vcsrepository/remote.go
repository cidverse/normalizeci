package vcsrepository

import (
	"net/url"
	"strings"
)

// StripRemoteCredentials removes the user info (username / password / token) from URL-style remotes,
// e.g. https://gitlab-ci-token:<token>@gitlab.com/a/b.git -> https://gitlab.com/a/b.git.
//
// scp-like ssh remotes (git@github.com:a/b.git) and non-URL values (e.g. "local") are returned unchanged,
// since the user there is the ssh login and not a secret.
func StripRemoteCredentials(remote string) string {
	if !strings.Contains(remote, "://") {
		return remote
	}

	u, err := url.Parse(remote)
	if err != nil || u.User == nil {
		return remote
	}

	u.User = nil
	return u.String()
}
