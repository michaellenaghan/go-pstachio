package pstachio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFileLoader(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"main":        "  {{> sub/partial }}",
		"sub/partial": "* {{> deeper }}",
		"sub/deeper":  "one\ntwo",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	engine := NewEngine(WithFileLoader(dir))

	var output strings.Builder

	err := engine.Execute(&output, "main", map[string]any{})
	if err != nil {
		t.Fatalf("Template execution failed: %v", err)
	}

	wanted := "  * one\n  * two"
	if got := output.String(); got != wanted {
		t.Errorf("Template output mismatch\nWanted: %q\nGot: %q", wanted, got)
	}
}

func TestPartials_Simple(t *testing.T) {
	tests := []struct {
		name      string
		templates map[string]string
		vals      map[string]any
		wanted    string
	}{
		{
			name: "empty",
			templates: map[string]string{
				"main": "",
			},
			vals:   map[string]any{},
			wanted: "",
		},
		// Single-line partial
		{
			name: "single-line partial with whitespace prefix",
			templates: map[string]string{
				"main":    "   {{> partial}}",
				"partial": "***",
			},
			vals:   map[string]any{},
			wanted: "   ***",
		},
		{
			name: "single-line partial with literal prefix",
			templates: map[string]string{
				"main":    " * {{> partial}}",
				"partial": "***",
			},
			vals:   map[string]any{},
			wanted: " * ***",
		},
		{
			name: "single-line partial with var prefix",
			templates: map[string]string{
				"main":    " {{ bullet }} {{> partial}}",
				"partial": "***",
			},
			vals: map[string]any{
				"bullet": "*",
			},
			wanted: " * ***",
		},
		{
			name: "single-line partial with partial prefix",
			templates: map[string]string{
				"main":    " {{> bullet }} {{> partial}}",
				"partial": "***",
				"bullet":  "*",
			},
			vals:   map[string]any{},
			wanted: " * ***",
		},
		// Multi-line partial
		{
			name: "multi-line partial with whitespace prefix",
			templates: map[string]string{
				"main":    "   {{> partial}}",
				"partial": "***\n***",
			},
			vals:   map[string]any{},
			wanted: "   ***\n   ***",
		},
		{
			name: "multi-line partial with literal prefix",
			templates: map[string]string{
				"main":    " * {{> partial}}",
				"partial": "***\n***",
			},
			vals:   map[string]any{},
			wanted: " * ***\n * ***",
		},
		{
			name: "multi-line partial with var prefix",
			templates: map[string]string{
				"main":    " {{ bullet }} {{> partial}}",
				"partial": "***\n***",
			},
			vals: map[string]any{
				"bullet": "*",
			},
			wanted: " * ***\n * ***",
		},
		{
			name: "multi-line partial with partial prefix",
			templates: map[string]string{
				"main":    " {{> bullet }} {{> partial}}",
				"partial": "***\n***",
				"bullet":  "*",
			},
			vals:   map[string]any{},
			wanted: " * ***\n * ***",
		},
	}

	for i, test := range tests {
		t.Run(strconv.Itoa(i+1)+"_"+test.name, func(t *testing.T) {
			// Create engine with memory loader
			engine := NewEngine(WithMemoryLoader(test.templates))

			// Execute the template
			var output strings.Builder

			err := engine.Execute(&output, "main", test.vals)
			if err != nil {
				t.Fatalf("Template execution failed: %v", err)
			}

			// Compare result with expected output
			got := output.String()
			if got != test.wanted {
				t.Errorf("Template output mismatch\nTemplates: %q\nVals: %q\nWanted: %q\nGot: %q",
					test.templates, test.vals, test.wanted, got)
			}
		})
	}
}

func TestPartials_Section(t *testing.T) {
	tests := []struct {
		name      string
		templates map[string]string
		vals      map[string]any
		wanted    string
	}{
		// No iteration
		{
			name: "no iteration with whitespace prefix",
			templates: map[string]string{
				"main":    "   {{# bullets }}   {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
			},
			vals:   map[string]any{},
			wanted: "   ",
		},
		{
			name: "no iteration with literal prefix",
			templates: map[string]string{
				"main":    " * {{# bullets }} * {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
			},
			vals:   map[string]any{},
			wanted: " * ",
		},
		{
			name: "no iteration with var prefix",
			templates: map[string]string{
				"main":    " {{ bullet }} {{# bullets }} {{ bullet }} {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
			},
			vals: map[string]any{
				"bullet": "*",
			},
			wanted: " * ",
		},
		{
			name: "no iteration with partial prefix",
			templates: map[string]string{
				"main":    " {{> bullet }} {{# bullets }} {{> bullet }} {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
				"bullet":  "*",
			},
			vals:   map[string]any{},
			wanted: " * ",
		},
		// Iteration
		{
			name: "iteration with whitespace prefix",
			templates: map[string]string{
				"main":    "   {{# bullets }}   {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
			},
			vals: map[string]any{
				"bullets": []string{"*"},
			},
			wanted: "      ***\n      ***\n",
		},
		{
			name: "iteration with literal prefix",
			templates: map[string]string{
				"main":    " * {{# bullets }} * {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
			},
			vals: map[string]any{
				"bullets": []string{"*"},
			},
			wanted: " *  * ***\n *  * ***\n",
		},
		{
			name: "iteration with var prefix",
			templates: map[string]string{
				"main":    " {{ bullet }} {{# bullets }} {{ bullet }} {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
			},
			vals: map[string]any{
				"bullet":  "*",
				"bullets": []string{"*"},
			},
			wanted: " *  * ***\n *  * ***\n",
		},
		{
			name: "iteration with partial prefix",
			templates: map[string]string{
				"main":    " {{> bullet }} {{# bullets }} {{> bullet }} {{> partial}}\n{{/ bullets }}",
				"partial": "***\n***",
				"bullet":  "*",
			},
			vals: map[string]any{
				"bullets": []string{"*"},
			},
			wanted: " *  * ***\n *  * ***\n",
		},
	}

	for i, test := range tests {
		t.Run(strconv.Itoa(i+1)+"_"+test.name, func(t *testing.T) {
			// Create engine with memory loader
			engine := NewEngine(WithMemoryLoader(test.templates))

			// Execute the template
			var output strings.Builder

			err := engine.Execute(&output, "main", test.vals)
			if err != nil {
				t.Fatalf("Template execution failed: %v", err)
			}

			// Compare result with expected output
			got := output.String()
			if got != test.wanted {
				t.Errorf("Template output mismatch\nTemplates: %q\nVals: %q\nWanted: %q\nGot: %q",
					test.templates, test.vals, test.wanted, got)
			}
		})
	}
}

// MustacheSpec represents the structure of a Mustache spec JSON file
type MustacheSpec struct {
	Overview string         `json:"overview"`
	Tests    []MustacheTest `json:"tests"`
}

// MustacheTest represents a single test case from the Mustache spec
type MustacheTest struct {
	Name     string      `json:"name"`
	Desc     string      `json:"desc"`
	Data     interface{} `json:"data"`
	Template string      `json:"template"`
	Expected string      `json:"expected"`
	// Optional fields that we might not use
	Partials map[string]string `json:"partials,omitempty"`
}

// loadMustacheSpec loads a Mustache spec JSON file
func loadMustacheSpec(filename string) (*MustacheSpec, error) {
	data, err := os.ReadFile(filepath.Join("spec", filename))
	if err != nil {
		return nil, err
	}

	var spec MustacheSpec
	err = json.Unmarshal(data, &spec)
	if err != nil {
		return nil, err
	}

	return &spec, nil
}

// shouldSkipMustacheTest determines if a test should be skipped based on go-pstachio's features
func shouldSkipMustacheTest(test MustacheTest) (bool, string) {

	// -- test.Name

	// Skip partials tests with complex indentation rules
	// - in pstachio, inline (non-standalone) partials *do* prefix each line
	if test.Name == "Inline Indentation" {
		return true, "different indentation/standalone behavior than Mustache spec"
	}
	// - suffix difference
	if test.Name == "Standalone Line Endings" {
		return true, "different indentation/standalone behavior than Mustache spec"
	}
	// - prefix difference
	if test.Name == "Standalone Without Previous Line" ||
		test.Name == "Standalone Without Newline" {
		return true, "different indentation/standalone behavior than Mustache spec"
	}

	// -- test.Template/test.Partials

	// Helper function to check a single template string
	checkTemplate := func(template string) (bool, string) {
		// Skip tests that use ampersand {{&...}} since we don't support unescaped output
		if strings.Contains(template, "{{&") {
			return true, "`{{&` not supported (plain text only)"
		}

		// Skip tests that use triple mustache {{{...}}} since we don't support unescaped output
		if strings.Contains(template, "{{{") || strings.Contains(template, "}}}") {
			return true, "`{{{` not supported (plain text only)"
		}

		return false, ""
	}

	// Check the main template
	if skip, reason := checkTemplate(test.Template); skip {
		return skip, reason
	}

	// Check all partials
	for partialName, partialContent := range test.Partials {
		if skip, reason := checkTemplate(partialContent); skip {
			return skip, reason + " (in partial: " + partialName + ")"
		}
	}

	// -- test.Expected

	// Skip tests that expect HTML escaping since we output plain text
	if strings.Contains(test.Expected, "&amp;") || strings.Contains(test.Expected, "&gt;") ||
		strings.Contains(test.Expected, "&lt;") || strings.Contains(test.Expected, "&quot;") {
		return true, "HTML escaping not supported (plain text only)"
	}

	return false, ""
}

// runMustacheSpecTest runs a single Mustache spec test
func runMustacheSpecTest(t *testing.T, mustacheSpecFile string) {
	t.Helper()

	spec, err := loadMustacheSpec(mustacheSpecFile)
	if err != nil {
		t.Fatalf("Failed to load comments spec: %v", err)
	}

	for i, test := range spec.Tests {
		t.Run(strconv.Itoa(i+1)+"_"+test.Name, func(t *testing.T) {
			// Check if we should skip this test
			if skip, reason := shouldSkipMustacheTest(test); skip {
				t.Skipf("Skipping: %s", reason)
				return
			}

			// Create templates map for memory loader
			templates := map[string]string{
				"main": test.Template,
			}

			// Add any partials to the templates map
			for name, content := range test.Partials {
				templates[name] = content
			}

			// Create engine with memory loader
			engine := NewEngine(WithMemoryLoader(templates))

			// Execute the template
			var output strings.Builder
			err := engine.Execute(&output, "main", test.Data)
			if err != nil {
				t.Fatalf("Template execution failed: %v", err)
			}

			// Compare result with expected output
			got := output.String()
			if got != test.Expected {
				t.Errorf("Template output mismatch\nTemplate: %q\nPartials: %q\nData: %q\nExpected: %q\nGot: %q",
					test.Template, test.Partials, test.Data, test.Expected, got)
			}
		})
	}
}

// Test functions for each spec file

func TestMustacheSpec_Comments(t *testing.T) {
	runMustacheSpecTest(t, "comments.json")
}

func TestMustacheSpec_Interpolation(t *testing.T) {
	runMustacheSpecTest(t, "interpolation.json")
}

func TestMustacheSpec_Sections(t *testing.T) {
	runMustacheSpecTest(t, "sections.json")
}

func TestMustacheSpec_Inverted(t *testing.T) {
	runMustacheSpecTest(t, "inverted.json")
}

func TestMustacheSpec_Partials(t *testing.T) {
	runMustacheSpecTest(t, "partials.json")
}
