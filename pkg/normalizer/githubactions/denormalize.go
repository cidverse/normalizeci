package githubactions

import (
	v1 "github.com/cidverse/normalizeci/pkg/ncispec/v1"
)

func (n Normalizer) Denormalize(spec v1.Spec) (map[string]string, error) {
	data := make(map[string]string)

	data["GITHUB_ACTIONS"] = "true"

	return data, nil
}
