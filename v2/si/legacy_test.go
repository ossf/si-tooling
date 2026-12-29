package si

import (
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// vulnerabilityReportingWith returns the minimal test file with extra lines
// added inside project.vulnerability-reporting.
func vulnerabilityReportingWith(t *testing.T, lines ...string) []byte {
	t.Helper()
	const anchor = "    reports-accepted: true\n"
	base := string(minimalTestData())
	require.Contains(t, base, anchor)
	require.NotContains(t, base, "policy:")
	return []byte(strings.Replace(base, anchor, anchor+"    "+strings.Join(lines, "\n    ")+"\n", 1))
}

func TestLoadLegacySecurityPolicy(t *testing.T) {
	const oldKey = "security-policy: https://example.com/old"
	const newKey = "policy: https://example.com/new"

	tests := []struct {
		name  string
		lines []string
		want  string
	}{
		{"old key", []string{oldKey}, "https://example.com/old"},
		{"new key", []string{newKey}, "https://example.com/new"},
		{"both keys, new wins", []string{oldKey, newKey}, "https://example.com/new"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			si, err := Load(vulnerabilityReportingWith(t, test.lines...))
			require.NoError(t, err)
			vr := si.Project.VulnerabilityReporting
			require.NotNil(t, vr.Policy)
			assert.Equal(t, test.want, vr.Policy.String())
			assert.True(t, vr.ReportsAccepted, "the other fields must still load")

			out, err := yaml.Marshal(si)
			require.NoError(t, err)
			assert.NotContains(t, string(out), "security-policy")
			assert.Contains(t, string(out), "policy: "+test.want)
		})
	}

	t.Run("neither key", func(t *testing.T) {
		si, err := Load(minimalTestData())
		require.NoError(t, err)
		assert.Nil(t, si.Project.VulnerabilityReporting.Policy)
	})

	t.Run("unknown key still fails", func(t *testing.T) {
		_, err := Load(vulnerabilityReportingWith(t, "not-a-field: true"))
		assert.ErrorContains(t, err, "not-a-field")
	})
}
