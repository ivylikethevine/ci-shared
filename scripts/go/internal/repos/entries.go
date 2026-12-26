package repos

// Entry is what a target and this repository both print.
type Entry struct {
	Name              string   `json:"name"`
	TokenSecret       string   `json:"token_secret"`
	Repository        string   `json:"repository"`
	ImmutableReleases bool     `json:"immutable_releases"`
	Rulesets          rulesets `json:"rulesets"`
}

// Target is one repos/<name>.toml, its base groups merged into Files.
type Target struct {
	Entry

	SyncBranch string                       `json:"sync_branch"`
	Files      []string                     `json:"files"`
	Values     map[string]string            `json:"values"`
	Templates  map[string]map[string]string `json:"templates"`
	Canary     []string                     `json:"canary"`
}

// rulesets are a repository's own values in the shared rulesets.
type rulesets struct {
	Main mainRuleset `json:"main"`
}

// mainRuleset is a repository's own values in rulesets/main.json.
type mainRuleset struct {
	RequiredStatusChecks []statusCheck `json:"required_status_checks"`
	CodeScanningTools    []string      `json:"code_scanning_tools"`
	CodeQuality          bool          `json:"code_quality"`
	// CodeCoverage prints null where it is unset.
	CodeCoverage *codeCoverage `json:"code_coverage"`
}

// statusCheck is a required status check and the app that reports it.
type statusCheck struct {
	Context       string `json:"context"`
	IntegrationID int64  `json:"integration_id"`
}

// codeCoverage is the coverage rule's two bounds.
type codeCoverage struct {
	MinimumCoverage int64 `json:"minimum_coverage"`
	MaxCoverageDrop int64 `json:"max_coverage_drop"`
}
