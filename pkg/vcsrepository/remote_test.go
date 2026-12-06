package vcsrepository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStripRemoteCredentials(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"https://gitlab-ci-token:abc@gitlab.com/a/b.git", "https://gitlab.com/a/b.git"},
		{"https://x-access-token:abc@github.com/a/b.git", "https://github.com/a/b.git"},
		{"https://user@host/a/b.git", "https://host/a/b.git"},
		{"https://gitlab.example.com:8443/group/sub/b.git", "https://gitlab.example.com:8443/group/sub/b.git"},
		{"https://user:pw@gitlab.example.com:8443/group/sub/b.git", "https://gitlab.example.com:8443/group/sub/b.git"},
		{"ssh://git@github.com/a/b.git", "ssh://github.com/a/b.git"},
		{"git@github.com:a/b.git", "git@github.com:a/b.git"},
		{"local", "local"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			assert.Equal(t, tt.want, StripRemoteCredentials(tt.in))
		})
	}
}
