package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"ci-shared/scripts/go/internal/repos"
)

const (
	// the rulesets render takes.
	kindMain   = "main"
	kindDev    = "dev"
	kindStable = "stable"
	// statusChecks is the rule, and its parameter, a target's checks fill.
	statusChecks = "required_status_checks"
	// indent is jq's, so a rendering reads as the files do.
	indent = "  "
)

var errUnknownKind = errors.New("main, dev or stable")

// ruleset is rulesets/main.json: what the rendering keeps in the file's own
// order, its rules' parameters as they are, and a key it does not know an
// error, so no rule is dropped unseen.
type ruleset struct {
	Name         string          `json:"name"`
	Target       string          `json:"target"`
	Enforcement  string          `json:"enforcement"`
	BypassActors json.RawMessage `json:"bypass_actors,omitempty"`
	Conditions   json.RawMessage `json:"conditions,omitempty"`
	Rules        []rule          `json:"rules"`
}

type rule struct {
	Type       string `json:"type"`
	Parameters any    `json:"parameters,omitempty"`
}

// scanningTool is a code scanning rule's tool, in the order GitHub lists
// its fields.
type scanningTool struct {
	Tool                    string `json:"tool"`
	AlertsThreshold         string `json:"alerts_threshold"`
	SecurityAlertsThreshold string `json:"security_alerts_threshold"`
}

type scanningParameters struct {
	CodeScanningTools []scanningTool `json:"code_scanning_tools"`
}

type qualityParameters struct {
	Severity string `json:"severity"`
}

// pretty is the value as jq prints it, two spaces deep and no HTML escaped;
// a value JSON cannot hold, which none read from JSON is, prints its error.
func pretty(value any) string {
	var out bytes.Buffer

	encoder := json.NewEncoder(&out)
	encoder.SetIndent("", indent)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(value)

	return cmp.Or(out.String(), fmt.Sprint(err))
}

// render is the ruleset of that kind for the entry: dev's and stable's as
// their files hold them, and main's with the entry's own values.
func render(root string, entry *repos.Entry, kind string) ([]byte, error) {
	path := filepath.Join(root, "rulesets", kind+".json")

	switch kind {
	case kindDev, kindStable:
		data, err := os.ReadFile(path) //nolint:gosec // a ruleset of the tree
		if err != nil {
			return nil, fmt.Errorf("rulesets: %w", err)
		}

		return data, nil
	case kindMain:
		return renderMain(path, entry)
	default:
		return nil, fmt.Errorf("unknown ruleset %s: %w", kind, errUnknownKind)
	}
}

// renderMain is rulesets/main.json with the entry's checks, and its code
// scanning, coverage and quality rules where it gives them.
func renderMain(path string, entry *repos.Entry) ([]byte, error) {
	if entry == nil {
		return nil, repos.ErrNoTarget
	}

	data, err := os.ReadFile(path) //nolint:gosec // a ruleset of the tree
	if err == nil {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		decoder.UseNumber()

		var doc ruleset

		err = decoder.Decode(&doc)
		data = []byte(pretty(withValues(&doc, entry)))
	}

	if err != nil {
		return nil, fmt.Errorf("rulesets: %w", err)
	}

	return data, nil
}

// scanning is the code scanning rule's parameters for the tools.
func scanning(names []string) scanningParameters {
	tools := make([]scanningTool, none, len(names))
	for _, tool := range names {
		tools = append(tools, scanningTool{
			Tool: tool, AlertsThreshold: "errors", SecurityAlertsThreshold: "high_or_higher",
		})
	}

	return scanningParameters{CodeScanningTools: tools}
}

// withValues is the ruleset with the entry's own rules and checks.
func withValues(doc *ruleset, entry *repos.Entry) *ruleset {
	values := &entry.Rulesets.Main

	for i := range doc.Rules {
		parameters, isTable := doc.Rules[i].Parameters.(map[string]any)
		if doc.Rules[i].Type == statusChecks && isTable {
			parameters[statusChecks] = values.RequiredStatusChecks
		}
	}

	if len(values.CodeScanningTools) > none {
		doc.Rules = append(doc.Rules,
			rule{Type: "code_scanning", Parameters: scanning(values.CodeScanningTools)})
	}

	if values.CodeCoverage != nil {
		doc.Rules = append(doc.Rules, rule{Type: "code_coverage", Parameters: values.CodeCoverage})
	}

	if values.CodeQuality {
		doc.Rules = append(doc.Rules,
			rule{Type: "code_quality", Parameters: qualityParameters{Severity: "errors"}})
	}

	return doc
}
