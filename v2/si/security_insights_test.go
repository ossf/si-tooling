package si

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	type testCase struct {
		name          string
		contents      []byte
		errorExpected bool
		want          *SecurityInsights
	}
	testCases := []testCase{
		{
			name:          "invalid YAML",
			contents:      []byte("invalid YAML"),
			errorExpected: true,
			want:          nil,
		},
		{
			name:          "empty header",
			contents:      []byte("header:\n"),
			errorExpected: true,
			want:          nil,
		},
		{
			name:          "invalid schema version",
			contents:      []byte("header:\n  schemaVersion: invalid"),
			errorExpected: true,
			want:          nil,
		},
		{
			name:          "minimal",
			contents:      minimalTestData(),
			errorExpected: false,
			want:          nil,
		},
		{
			name:          "minimal - v2.1.0",
			contents:      minimalV210TestData(),
			errorExpected: false,
			want:          nil,
		},
		{
			name:          "minimal - v2.2.0",
			contents:      minimalV220TestData(),
			errorExpected: false,
			want:          nil,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(tt.contents)
			assert.Equal(t, tt.errorExpected, err != nil)
		})
	}
}

func minimalTestData() []byte {
	data, err := os.ReadFile("test_data/minimal.yml")
	if err != nil {
		panic(fmt.Sprintf("failed to read test data: %v", err))
	}
	return data
}

func minimalV210TestData() []byte {
	data, err := os.ReadFile("test_data/minimal-v2.1.0.yml")
	if err != nil {
		panic(fmt.Sprintf("failed to read test data: %v", err))
	}
	return data
}

func minimalV220TestData() []byte {
	data, err := os.ReadFile("test_data/minimal-v2.2.0.yml")
	if err != nil {
		panic(fmt.Sprintf("failed to read test data: %v", err))
	}
	return data
}

func TestLoadV220Fields(t *testing.T) {
	si, err := Load(minimalV220TestData())
	assert.NoError(t, err)
	require.NotNil(t, si)
	require.NotNil(t, si.Project)
	require.NotNil(t, si.Project.Documentation)
	assert.NotNil(t, si.Project.Documentation.Design, "project.documentation.design should be set")
	assert.Equal(t, "https://example.com/design", si.Project.Documentation.Design.String())
	require.NotNil(t, &si.Project.VulnerabilityReporting)
	assert.NotNil(t, si.Project.VulnerabilityReporting.Policy, "vulnerability-reporting.policy should be set")
	assert.Equal(t, "https://example.com/SECURITY.md", si.Project.VulnerabilityReporting.Policy.String())
}

func TestNewURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected URL
	}{
		{
			name:     "valid URL",
			url:      "https://example.com",
			expected: URL("https://example.com"),
		},
		{
			name:     "empty URL",
			url:      "",
			expected: URL(""),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := NewURL(test.url)
			assert.Equal(t, test.expected, actual)
		})
	}
}

func TestSecurityInsightsFilenames(t *testing.T) {
	assert.Equal(t, []string{"security-insights.yml", "security-insights.yaml"}, SecurityInsightsFilenames())

	t.Run("returns a fresh slice", func(t *testing.T) {
		names := SecurityInsightsFilenames()
		names[0] = "changed"
		assert.Equal(t, "security-insights.yml", SecurityInsightsFilenames()[0])
	})
}

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		expected Email
	}{
		{
			name:     "valid email",
			email:    "foo@example.com",
			expected: Email("foo@example.com"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := NewEmail(test.email)
			assert.Equal(t, test.expected, actual)
		})
	}
}

func TestLoadParentUnavailable(t *testing.T) {
	status := http.StatusBadGateway
	parent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	t.Cleanup(parent.Close)
	contents := []byte("header:\n  schema-version: 2.0.0\n  project-si-source: " + parent.URL + "\n")

	_, err := Load(contents)
	assert.ErrorIs(t, err, ErrParentUnavailable, "a 5xx says nothing about either file")

	status = http.StatusNotFound
	_, err = Load(contents)
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrParentUnavailable, "a 404 means the reference is broken")
}

// TestProjectFieldStaysOptional guards against a regeneration of
// generated_types.go that loses the optional marker on the Project field.
// The schema makes `project` conditionally required via `project!` when
// `header.project-si-source` is absent, and `cue exp gengotypes` reads that
// as always required, which would emit a non-pointer field without an
// omitempty/omitzero option. Child files would then marshal a spurious
// `project` key (see ossf/si-tooling#80 and ossf/security-insights#236).
func TestProjectFieldStaysOptional(t *testing.T) {
	field, ok := reflect.TypeOf(SecurityInsights{}).FieldByName("Project")
	require.True(t, ok, "SecurityInsights.Project field not found")
	require.Equal(t, reflect.Ptr, field.Type.Kind(),
		"Project must be a pointer so child files can leave it unset")

	tag := field.Tag.Get("json")
	name, opts, _ := strings.Cut(tag, ",")
	require.Equal(t, "project", name)
	assert.True(t, strings.Contains(opts, "omitempty") || strings.Contains(opts, "omitzero"),
		"Project json tag %q must keep an omit option so child files do not marshal a spurious project key", tag)
}
