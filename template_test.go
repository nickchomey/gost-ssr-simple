package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gost-dom/browser"
	"github.com/gost-dom/browser/scripting/sobekengine"
)

// =============================================================================
// Browser Engine - Gost-DOM with full DOM support
// =============================================================================

type httpHandlerMap map[string]http.Handler

func (h httpHandlerMap) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if handler, found := h[r.URL.Path]; found {
		handler.ServeHTTP(w, r)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

type staticContent struct {
	mimeType string
	body     string
}

func (s staticContent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", s.mimeType)
	fmt.Fprint(w, s.body)
}

// browserEngine implements the Engine interface for Gost-DOM browser rendering
type browserEngine struct{}

func newBrowserEngine() *browserEngine {
	return &browserEngine{}
}

func (e *browserEngine) Name() string { return "Browser" }

func (e *browserEngine) Render(t testHelper, templateFile, dataJSON string) RenderResult {
	t.Helper()
	timings := make(map[string]time.Duration)

	// Setup handlers
	setupStart := time.Now()
	testDir := getTestDir()
	absTemplateFile := filepath.Join(testDir, templateFile)
	handlers := e.buildHandlers(testDir, absTemplateFile, dataJSON)
	timings["setup"] = time.Since(setupStart)

	// Create browser
	browserStart := time.Now()
	br := browser.New(
		browser.WithScriptEngine(sobekengine.DefaultEngine()),
		browser.WithHandler(handlers),
	)
	defer br.Close()
	timings["browser"] = time.Since(browserStart)

	// Open page (HTML parsing + DOM construction)
	openStart := time.Now()
	win, err := br.Open("http://example.com/index.html")
	if err != nil {
		t.Fatalf("Error opening browser: %v", err)
		return RenderResult{Timings: timings}
	}
	timings["open"] = time.Since(openStart)

	// Process events (script execution)
	execStart := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := win.Clock().ProcessEvents(ctx); err != nil {
		t.Logf("Error processing events: %v", err)
	}
	timings["exec"] = time.Since(execStart)

	// Get result from DOM
	readStart := time.Now()
	doc := win.Document()
	output := doc.GetElementById("output")
	if output == nil {
		t.Fatalf("output element not found")
		return RenderResult{Timings: timings}
	}
	result := output.TextContent()
	timings["read"] = time.Since(readStart)

	return RenderResult{Output: result, Timings: timings}
}

func (e *browserEngine) buildHandlers(testDir, templateFile, dataJSON string) httpHandlerMap {
	templateBaseName := filepath.Base(templateFile)
	templatePath := "/templates/" + templateBaseName
	templateName := strings.TrimSuffix(templateBaseName, filepath.Ext(templateBaseName))

	// Use a unique runner URL for each template to avoid cache collisions.
	// The runner module is dynamically generated and different for each template.
	runnerURL := fmt.Sprintf("/runner-%s.mjs", templateName)

	// Use shared runner code generation
	runnerJS := buildRunnerJS(RunnerConfig{
		BundlePath:   "/html-bundle.js",
		TemplatePath: templatePath,
		DataJSON:     dataJSON,
		ResultExpr:   "document.getElementById('output').textContent = String(%s)",
	})

	indexHTML := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><script src="%s" type="module"></script></head>
<body><div id="output"></div></body>
</html>`, runnerURL)

	templatesDir := filepath.Dir(templateFile)
	files, err := os.ReadDir(templatesDir)
	if err != nil {
		panic(fmt.Sprintf("failed to read templates dir: %v", err))
	}

	handlers := httpHandlerMap{
		"/index.html": staticContent{"text/html", indexHTML},
		runnerURL:     staticContent{"text/javascript", runnerJS},
	}

	bundlePath := filepath.Join(testDir, "html-bundle.js")
	bundleContent, err := os.ReadFile(bundlePath)
	if err != nil {
		panic(fmt.Sprintf("failed to read html-bundle.js: %v", err))
	}
	handlers["/html-bundle.js"] = staticContent{"text/javascript", string(bundleContent)}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		if strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".mjs") {
			content, err := os.ReadFile(filepath.Join(templatesDir, name))
			if err != nil {
				continue
			}
			handlers["/templates/"+name] = staticContent{"text/javascript", string(content)}
		}
	}

	return handlers
}

// =============================================================================
// Tests
// =============================================================================

func TestBrowser(t *testing.T) {
	runAllTests(t, newBrowserEngine())
}
