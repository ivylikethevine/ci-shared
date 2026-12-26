package repos

import (
	"encoding/json"
	"fmt"
)

// actionsApp is the GitHub Actions app, which reports a required status check
// unless the check names another integration.
const actionsApp = 15368

// entryOf is what the file prints under name: its repository and the
// repository settings scripts/go/rulesets compares, the main ruleset's own
// values and whether releases are immutable.
func (f file) entryOf(name, repository string, data table) Entry {
	immutable := f.boolAt("immutable_releases", data, "immutable_releases")
	sets := f.tableAt("rulesets", data, "rulesets")
	f.checkKeys("rulesets: ", sets, "main")

	return Entry{
		Name:              name,
		TokenSecret:       tokenSecret(name),
		Repository:        repository,
		ImmutableReleases: immutable,
		Rulesets:          rulesets{f.mainRuleset(f.tableAt("rulesets.main", sets, "main"))},
	}
}

func (f file) mainRuleset(data table) mainRuleset {
	f.checkKeys("rulesets.main: ", data,
		"required_status_checks", "code_scanning_tools", "code_quality", "code_coverage")

	return mainRuleset{
		RequiredStatusChecks: f.statusChecks(data),
		CodeScanningTools: f.wordsAt(data, "code_scanning_tools",
			"rulesets.main.code_scanning_tools must be a list of names"),
		CodeQuality:  f.boolAt("rulesets.main.code_quality", data, "code_quality"),
		CodeCoverage: f.coverage(data),
	}
}

func (f file) statusChecks(data table) []statusCheck {
	checks := []statusCheck{}

	switch list := data["required_status_checks"].(type) {
	case nil:
	case []any:
		for _, item := range list {
			checks = append(checks, f.statusCheck(item))
		}
	case []table:
		for _, item := range list {
			checks = append(checks, f.statusCheck(item))
		}
	default:
		f.problemf("rulesets.main.required_status_checks must be a list")
	}

	return checks
}

func (f file) statusCheck(item any) statusCheck {
	fields := orZero[table](item)
	context, named := fields["context"].(string)
	integration, numbered := int64(actionsApp), true

	if value, present := fields["integration_id"]; present {
		integration, numbered = value.(int64)
	}

	unknown := without(sortedKeys(fields), []string{"context", "integration_id"})
	if !named || !numbered || len(unknown) > none {
		f.problemf("each required status check is {context, integration_id}, not %s", shown(item))
	}

	return statusCheck{Context: context, IntegrationID: integration}
}

// coverage is the coverage rule, nil when unset.
func (f file) coverage(data table) *codeCoverage {
	value, present := data["code_coverage"]
	if !present {
		return nil
	}

	fields := orZero[table](value)
	minimum, hasMinimum := fields["minimum_coverage"].(int64)
	drop, hasDrop := fields["max_coverage_drop"].(int64)

	const known = 2
	if !hasMinimum || !hasDrop || len(fields) != known {
		f.problemf(
			"rulesets.main.code_coverage must set minimum_coverage and max_coverage_drop")
	}

	return &codeCoverage{MinimumCoverage: minimum, MaxCoverageDrop: drop}
}

// shown is a TOML value as a problem's line spells it: JSON, or Go's own
// spelling of what JSON has none for (inf, nan).
func shown(value any) string {
	text, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}

	return string(text)
}
