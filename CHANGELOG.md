# Changelog

## v2.4.0

This release adds support for Security Insights v2.3.0. Files written for v2.0.0 through v2.2.0 still load.

The version numbers of si-tooling and the specification no longer match; see the [compatibility table](v2/README.md#schema-version-support).

### Features

- `Project.Steward` carries the new steward fields: `Identifier`, `Declaration`, `CybersecurityPolicy`, `CSIRT` and `MarketSurveillanceAuthority`
- `ProjectDocumentation.AIContributionPolicy` for `project.documentation.ai-contribution-policy`
- `VulnerabilityReporting.Advisories` and `ReleaseDetails.Lifecycle`, both lists of the new `DocumentReference` type
- Release attestations and release scan results accept `purl`
- New types: `Steward`, `ReleaseAttestation`, `DocumentReference`, `PackageURL`, `EntityIdentifier`

### Breaking changes

These break at compile time only. Code that reads the existing fields (`Uri`, `Comment`, `Name`, `Location`, `PredicateURI`) needs no change.

- `Project.Steward` is `*Steward`, formerly `*Link`
- `ReleaseDetails.Attestations` is `[]ReleaseAttestation`, formerly `[]Attestation`
- `SecurityToolResults.Release` is `*ReleaseAttestation`, formerly `*Attestation`
- `VulnerabilityReporting.SecurityPolicy` is removed. Read `Policy` instead; `si.Load` still fills it from the old `security-policy` key
- Optional fields are tagged `omitzero`, formerly `omitempty`. Marshalling them with `encoding/json` needs Go 1.24, and with `github.com/goccy/go-yaml` needs v1.19.2. Older versions write `null` for every unset field
- The module requires Go 1.24

### Quality

- `v2/si/generated_types.go` is the unedited output of `cue exp gengotypes`. `make gen-types` rebuilds it from the published schema and CI fails when the two differ
- Handling of the old `security-policy` key moved out of the generated file into `v2/si/legacy.go`

## v2.3.0

This release expands on the Security Insights v2.2.0 specification by adding a new micro-CLI for non-library use cases. It also contains discovery and fetching improvements to the library.

### Features

- `si.Discover` finds a repository's Security Insights file among the known filename and location variants using at most two GitHub API calls
- `si.Fetch` returns the raw bytes of a file in a public GitHub repository; `si.ErrNotFound` identifies a missing file
- `si fetch` command (`v2/cmd/si`) runs discovery and parsing over many targets and prints machine-readable JSON, for catalogues and dashboards built on Security Insights data. Each result carries a status of `ok`, `not-found`, `invalid` or `error`; the command exits 2 when any target hit a transport `error`, so an incomplete batch is never mistaken for a clean one
- `si.Load` returns `si.ErrParentUnavailable` when the parent named in `project-si-source` cannot be fetched for a reason unrelated to its content; `si fetch` reports that as `error`, not `invalid`
- All GitHub API calls, including the existing `si.Read`, now authenticate with `GITHUB_TOKEN` when set and honour `GITHUB_API_URL`; all requests time out after 30 seconds
- `SecurityInsightsFilenames()` returns both accepted names, `security-insights.yml` and `security-insights.yaml`, matching the spec

### Deprecations

- `SecurityInsightsFilename` names only the `.yml` file. Use `SecurityInsightsFilenames()` instead

### Bug Fixes

- `in-scope` and `out-of-scope` load as string lists. Files that set either field no longer fail to load ([#68](https://github.com/ossf/si-tooling/issues/68))

## v2.1.0

This release is made in concert with the v2.1.0 release of [Security Insights](https://github.com/ossf/security-insights-spec)

### Features

- Adds support for the `project.steward` field introduced in Insights v2.1.0
- `const SecurityInsightsFilename = "security-insights.yml"` now exported by `v2/si` for use by consuming applications
- `si.Read` now relies on `github.com/google/go-github/v71` for reading `security-insights.yml` files from public GitHub repositories

### Quality

- Added GitHub Actions CI workflow to lint all `go`
- Improved project documentation

### Security

- Replaced unmaintained dependency `gopkg.in/yaml.v3` with `github.com/goccy/go-yaml`
- Added `.github/security-insights.yml` to communicate the project's security posture
