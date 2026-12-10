package api

import (
	"testing"

	v1 "github.com/cidverse/normalizeci/pkg/ncispec/v1"
	"github.com/stretchr/testify/assert"
)

func TestGetHostFromURL(t *testing.T) {
	host, err := GetHostFromURL("http://github.com/user/repository")
	assert.NoError(t, err)
	assert.Equal(t, "github.com", host)
}

func TestGetDirectoryNameFromPath(t *testing.T) {
	var dirName string

	dirName = GetDirectoryNameFromPath("/home/arnie/amelia.jpg")
	if dirName != "arnie" {
		t.Errorf("%s should be arnie!", dirName)
	}

	dirName = GetDirectoryNameFromPath("/mnt/photos/")
	if dirName != "photos" {
		t.Errorf("%s should be photos!", dirName)
	}

	dirName = GetDirectoryNameFromPath("/usr/local//go")
	if dirName != "local" {
		t.Errorf("%s should be local!", dirName)
	}
}

func TestGetPagesURL(t *testing.T) {
	gh := v1.Repository{HostServer: "github.com"}
	gl := v1.Repository{HostServer: "gitlab.com"}

	tests := []struct {
		name string
		env  map[string]string
		repo v1.Repository
		path string
		want string
	}{
		{"explicit override", map[string]string{"NCI_PROJECT_PAGES_URL": "https://docs.example.com/", "CI_PAGES_URL": "https://x.gitlab.io/y"}, gl, "x/y", "https://docs.example.com/"},
		{"gitlab ci_pages_url", map[string]string{"CI_PAGES_URL": "https://group.gitlab.io/project"}, gl, "group/project", "https://group.gitlab.io/project"},
		{"gitlab without ci_pages_url", map[string]string{}, gl, "group/project", ""},
		{"github project", map[string]string{}, gh, "CIDVerse/normalizeci", "https://cidverse.github.io/normalizeci/"},
		{"github user site", map[string]string{}, gh, "Octocat/octocat.github.io", "https://octocat.github.io/"},
		{"github invalid path", map[string]string{}, gh, "octocat", ""},
		{"github enterprise", map[string]string{}, v1.Repository{HostServer: "github.example.com"}, "a/b", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, GetPagesURL(tt.env, tt.repo, v1.Project{Path: tt.path}))
		})
	}
}
