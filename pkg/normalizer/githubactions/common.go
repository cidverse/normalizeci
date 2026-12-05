package githubactions

// Normalizer is the implementation of the normalizer
type Normalizer struct {
	version string
	name    string
	slug    string

	projectDir string
}

// GetName returns the name of the normalizer
func (n Normalizer) GetName() string {
	return n.name
}

// GetSlug returns the slug of the normalizer
func (n Normalizer) GetSlug() string {
	return n.slug
}

// Check if this package can handle the current environment
func (n Normalizer) Check(env map[string]string) bool {
	return env["GITHUB_ACTIONS"] == "true"
}

// WithProjectDir returns a copy of the normalizer using the given project directory, an empty value will detect the project directory from the working directory
func (n Normalizer) WithProjectDir(projectDir string) Normalizer {
	n.projectDir = projectDir
	return n
}

// NewNormalizer gets a instance of the normalizer
func NewNormalizer() Normalizer {
	entity := Normalizer{
		version: "0.3.0",
		name:    "GitHub Actions",
		slug:    "github-actions",
	}

	return entity
}
