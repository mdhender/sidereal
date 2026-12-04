package feature_test

import (
	"testing"

	"app/handlers/about"
	"app/tests"
)

func TestTheAboutPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/about").
		AssertOK().
		AssertInertia("About").
		AssertProp("repositoryUrl", about.RepositoryURL)
}
