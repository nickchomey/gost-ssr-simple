package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// =============================================================================
// Shared test infrastructure for template rendering tests
// =============================================================================

// templateTestCase defines a test case for template rendering
type templateTestCase struct {
	name     string
	file     string
	dataJSON string
	expected []string // strings that must appear in output
}

// templateTestCases contains all test cases shared between Sobek and Browser tests
var templateTestCases = []templateTestCase{
	{
		name: "simple",
		file: "templates/simple.mjs",
		dataJSON: `{
			"title": "Simple Page",
			"heading": "Hello from template!",
			"message": "This uses tagged template literals."
		}`,
		expected: []string{"Hello from template!", "tagged template literals"},
	},
	{
		name: "list",
		file: "templates/list.mjs",
		dataJSON: `{
			"title": "Shopping List",
			"heading": "My Items",
			"items": ["Apples", "Bananas", "Cherries"]
		}`,
		expected: []string{"My Items", "Apples", "Bananas", "Cherries"},
	},
	{
		name: "conditional",
		file: "templates/conditional.mjs",
		dataJSON: `{
			"title": "User Dashboard",
			"user": {"name": "Alice Admin", "isAdmin": true},
			"notifications": 3
		}`,
		expected: []string{"Alice Admin", "Administrator", "Admin Access", "3 new notifications"},
	},
	{
		name: "nested",
		file: "templates/nested.mjs",
		dataJSON: `{
			"title": "My Blog",
			"heading": "Recent Posts",
			"posts": [{
				"title": "First Post",
				"author": "John Doe",
				"date": "2024-01-15",
				"content": "This is my first blog post!",
				"comments": [{"author": "Jane", "text": "Great post!", "date": "2024-01-16"}]
			}]
		}`,
		expected: []string{"Recent Posts", "First Post", "John Doe", "Great post!", "Jane"},
	},
	// {
	// 	name:     "base",
	// 	file:     "templates/base.js",
	// 	dataJSON: `{"title": "Custom Title", "header": "Custom Header Content"}`,
	// 	expected: []string{"Custom Title", "Custom Header Content", "Default Left Content", "Default Footer"},
	// },
	// {
	// 	name:     "child",
	// 	file:     "templates/child.js",
	// 	dataJSON: `{}`,
	// 	// Note: "escape" is double-escaped differently in Sobek (raw HTML) vs Browser (textContent)
	// 	expected: []string{"Child Page", "Child Left Sidebar", "left-divider", "Child Right", "escape"},
	// },
	// {
	// 	name:     "header",
	// 	file:     "templates/header.js",
	// 	dataJSON: `{"title": "Page Header", "subtitle": "Welcome to the site"}`,
	// 	expected: []string{"Page Header", "Welcome to the site", "main-nav", "Home", "About", "Contact"},
	// },
	// {
	// 	name:     "nav",
	// 	file:     "templates/nav.js",
	// 	dataJSON: `{}`,
	// 	expected: []string{"main-nav", "Home", "About", "Contact"},
	// },
	// {
	// 	name:     "person",
	// 	file:     "templates/person.js",
	// 	dataJSON: `{"name": "Alice", "age": 30}`,
	// 	expected: []string{"Alice", "30"},
	// },
	// {
	// 	name:     "title",
	// 	file:     "templates/title.js",
	// 	dataJSON: `"Hello <World>"`,
	// 	expected: []string{"HELLO &lt;WORLD&gt;", "HELLO <WORLD>"},
	// },
}

// testHelper is a common interface for testing
type testHelper interface {
	Helper()
	Fatalf(format string, args ...interface{})
	Logf(format string, args ...interface{})
}

// getTestDir returns the directory containing the test file
func getTestDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("failed to get test directory")
	}
	return filepath.Dir(filename)
}

// formatDuration formats a duration for display
func formatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%dns", d.Nanoseconds())
	}
	if d < time.Millisecond {
		return fmt.Sprintf("%.1fµs", float64(d.Nanoseconds())/1000)
	}
	return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1000000)
}

// =============================================================================
// Shared JS runner code generation
// =============================================================================

// RunnerConfig holds the configuration for generating JS runner code
type RunnerConfig struct {
	BundlePath       string // path to html-bundle.js
	TemplatePath     string // path to template file
	TemplateBasePath string // optional: override __templateBasePath (for sobek file paths)
	DataJSON         string // JSON data to pass to template
	ResultExpr       string // how to handle the result (default: "globalThis.__result__ = %s")
}

// buildRunnerJS generates the JS code that imports and executes a template.
func buildRunnerJS(cfg RunnerConfig) string {
	templateBaseName := filepath.Base(cfg.TemplatePath)
	templateName := strings.TrimSuffix(templateBaseName, filepath.Ext(templateBaseName))

	var importStmt, callExpr string
	if strings.HasSuffix(cfg.TemplatePath, ".mjs") {
		exportName := "render" + strings.ToUpper(templateName[:1]) + templateName[1:]
		importStmt = fmt.Sprintf(`import { %s } from '%s';`, exportName, cfg.TemplatePath)
		callExpr = fmt.Sprintf(`%s(data)`, exportName)
	} else {
		importStmt = fmt.Sprintf(`import %s from '%s';`, templateName, cfg.TemplatePath)
		callExpr = fmt.Sprintf(`%s(data)`, templateName)
	}

	var templateBasePathLine string
	if cfg.TemplateBasePath != "" {
		templateBasePathLine = fmt.Sprintf("globalThis.__templateBasePath = '%s';", cfg.TemplateBasePath)
	}

	resultExpr := cfg.ResultExpr
	if resultExpr == "" {
		resultExpr = "globalThis.__result__ = %s"
	}
	resultLine := fmt.Sprintf(resultExpr, "await "+callExpr)

	return fmt.Sprintf(`%s
import { Esc, Raw, Include, Extend, Super } from '%s';

globalThis.Esc = Esc;
globalThis.Raw = Raw;
globalThis.Include = Include;
globalThis.Extend = Extend;
globalThis.Super = Super;

%s
const data = %s;
%s;
`, templateBasePathLine, cfg.BundlePath, importStmt, cfg.DataJSON, resultLine)
}

// =============================================================================
// Test timing and execution
// =============================================================================

// RenderResult holds the result and timing info from a render
type RenderResult struct {
	Output  string
	Timings map[string]time.Duration
}

// Engine represents a template rendering engine
type Engine interface {
	// Name returns the engine name for logging
	Name() string
	// Render executes a template and returns the result with timing
	Render(t testHelper, templateFile, dataJSON string) RenderResult
}

// runAllTests runs all template test cases using the given engine
func runAllTests(t *testing.T, engine Engine) {
	t.Helper()

	var totalCold time.Duration

	for _, tc := range templateTestCases {
		t.Run(tc.name, func(t *testing.T) {
			// Cold run
			coldResult := engine.Render(t, tc.file, tc.dataJSON)
			coldDuration := sumTimings(coldResult.Timings)
			totalCold += coldDuration

			// Validate cold result
			assert.NotEmpty(t, coldResult.Output, "Template should produce output")
			for _, expected := range tc.expected {
				assert.Contains(t, coldResult.Output, expected)
			}

			// Log timings
			timingStr := formatTimings(coldResult.Timings)
			t.Logf("%-12s cold: %8s %s", tc.name, formatDuration(coldDuration), timingStr)
		})
	}

	t.Logf("\n%s TOTALS: cold: %s", engine.Name(), formatDuration(totalCold))
}

func sumTimings(timings map[string]time.Duration) time.Duration {
	var total time.Duration
	for _, d := range timings {
		total += d
	}
	return total
}

func formatTimings(timings map[string]time.Duration) string {
	if len(timings) <= 1 {
		return ""
	}
	var parts []string
	for name, dur := range timings {
		parts = append(parts, fmt.Sprintf("%s:%s", name, formatDuration(dur)))
	}
	return "  [" + strings.Join(parts, " ") + "]"
}
