package si

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each directory in test_data/spec-vX.Y.Z holds unmodified copies of the
// examples published with that Security Insights release. Run
// `make check-spec-examples` to confirm the latest set still matches; the
// older sets stay to show that files written for them still load.
var specExampleVersions = []string{"v2.2.0", "v2.3.0"}

const latestSpecExamples = "v2.3.0"

// specParentURL is the project-si-source in the reuse example.
const specParentURL = "https://raw.githubusercontent.com/example/repo/refs/heads/main/security-insights.yml"

func specExample(t *testing.T, version, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("test_data/spec-" + version + "/" + name)
	require.NoError(t, err)
	return data
}

func TestLoadSpecExamples(t *testing.T) {
	for _, version := range specExampleVersions {
		t.Run(version, func(t *testing.T) { testLoadSpecExamples(t, version) })
	}
}

func testLoadSpecExamples(t *testing.T, version string) {
	t.Run("minimum", func(t *testing.T) {
		si, err := Load(specExample(t, version, "example-minimum.yml"))
		require.NoError(t, err)
		require.NotNil(t, si.Project)
		require.NotNil(t, si.Repository)
		assert.Equal(t, "FooBar", si.Project.Name)
		assert.Len(t, si.Project.Repositories, 1)
		assert.Equal(t, "active", si.Repository.Status)
	})

	t.Run("full", func(t *testing.T) {
		si, err := Load(specExample(t, version, "example-full.yml"))
		require.NoError(t, err)
		require.NotNil(t, si.Project)
		require.NotNil(t, si.Repository)
		assert.Equal(t, "FooBar", si.Project.Name)
		assert.Len(t, si.Project.Repositories, 2)
		assert.Equal(t, []string{"broken access control", "other"}, si.Project.VulnerabilityReporting.InScope)
		assert.Equal(t, []string{"other"}, si.Project.VulnerabilityReporting.OutOfScope)
	})

	t.Run("multi-repository project", func(t *testing.T) {
		si, err := Load(specExample(t, version, "example-multi-repository-project.yml"))
		require.NoError(t, err)
		require.NotNil(t, si.Project)
		assert.Equal(t, "FooBar", si.Project.Name)
		assert.Len(t, si.Project.Repositories, 2)
	})

	t.Run("multi-repository project reuse", func(t *testing.T) {
		parent := specExample(t, version, "example-multi-repository-project.yml")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/yaml")
			_, _ = w.Write(parent)
		}))
		defer server.Close()

		child := string(specExample(t, version, "example-multi-repository-project-reuse.yml"))
		require.Contains(t, child, specParentURL)
		child = strings.Replace(child, specParentURL, server.URL, 1)

		si, err := Load([]byte(child))
		require.NoError(t, err)
		require.NotNil(t, si.Project, "project should be inherited from project-si-source")
		require.NotNil(t, si.Repository)
		assert.Equal(t, "FooBar", si.Project.Name)
		assert.Equal(t, "https://example.com/foobar/bar", si.Repository.Url.String())
	})
}

func TestLoadV230Fields(t *testing.T) {
	si, err := Load(specExample(t, latestSpecExamples, "example-full.yml"))
	require.NoError(t, err)

	steward := si.Project.Steward
	require.NotNil(t, steward)
	require.NotNil(t, steward.Identifier)
	assert.Equal(t, EntityIdentifier("LEI:XXXXXXXXXXXXXXXXXXXX"), *steward.Identifier)
	require.NotNil(t, steward.Declaration)
	require.NotNil(t, steward.CybersecurityPolicy)
	require.NotNil(t, steward.CSIRT)
	assert.Equal(t, "https://csirt.example.com", steward.CSIRT.Uri)
	require.NotNil(t, steward.MarketSurveillanceAuthority)

	require.NotNil(t, si.Project.Documentation.AIContributionPolicy)
	assert.Equal(t, "https://example.com/ai-contribution-policy", si.Project.Documentation.AIContributionPolicy.String())

	advisories := si.Project.VulnerabilityReporting.Advisories
	require.Len(t, advisories, 2)
	assert.Equal(t, "https://example.com/.well-known/csaf/provider-metadata.json", advisories[0].Location.String())

	release := si.Repository.ReleaseDetails
	require.NotNil(t, release)
	require.NotEmpty(t, release.Attestations)
	require.NotNil(t, release.Attestations[0].PURL)
	assert.Equal(t, PackageURL("pkg:npm/foobar"), *release.Attestations[0].PURL)
	require.Len(t, release.Lifecycle, 1)
	assert.Equal(t, "https://tc54.org/schemas/cle/cle-1.0.0.schema.json", release.Lifecycle[0].PredicateURI)
}

// A child file has no project of its own. Writing `project: null` would make
// the file invalid against the schema, so the key must be left out.
func TestMarshalChildOmitsProject(t *testing.T) {
	child := &SecurityInsights{}
	require.NoError(t, yaml.Unmarshal(specExample(t, latestSpecExamples, "example-multi-repository-project-reuse.yml"), child))
	require.Nil(t, child.Project)

	out, err := yaml.Marshal(child)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "project:")
	assert.NotContains(t, string(out), "null")
	assert.Contains(t, string(out), "repository:")
}
