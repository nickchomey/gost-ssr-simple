package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/grafana/sobek"
)

// =============================================================================
// Sobek Engine - pure JS without browser/DOM
// =============================================================================

// sobekModuleResolver handles ES module resolution for Sobek
type sobekModuleResolver struct {
	baseDir string
	modules map[sobek.ModuleRecord]string
	cache   map[string]sobek.ModuleRecord
}

func newSobekModuleResolver(baseDir string) *sobekModuleResolver {
	return &sobekModuleResolver{
		baseDir: baseDir,
		modules: make(map[sobek.ModuleRecord]string),
		cache:   make(map[string]sobek.ModuleRecord),
	}
}

func (r *sobekModuleResolver) resolveModule(
	referencingScriptOrModule interface{},
	specifier string,
) (sobek.ModuleRecord, error) {
	var basePath string
	switch v := referencingScriptOrModule.(type) {
	case string:
		basePath = v
	case sobek.ModuleRecord:
		var ok bool
		basePath, ok = r.modules[v]
		if !ok {
			return nil, fmt.Errorf("resolveModule: unknown source module: %v", v)
		}
	default:
		return nil, fmt.Errorf("resolveModule: unexpected ref type: (%T) %v", referencingScriptOrModule, referencingScriptOrModule)
	}

	var resolvedPath string
	if filepath.IsAbs(specifier) {
		resolvedPath = specifier
	} else if strings.HasPrefix(specifier, "./") || strings.HasPrefix(specifier, "../") {
		resolvedPath = filepath.Join(filepath.Dir(basePath), specifier)
	} else {
		resolvedPath = filepath.Join(r.baseDir, specifier)
	}
	resolvedPath = filepath.Clean(resolvedPath)

	if cached, ok := r.cache[resolvedPath]; ok {
		return cached, nil
	}

	code, err := os.ReadFile(resolvedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read module %s: %w", resolvedPath, err)
	}

	mod, err := sobek.ParseModule(resolvedPath, string(code), r.resolveModule)
	if err != nil {
		return nil, fmt.Errorf("failed to parse module %s: %w", resolvedPath, err)
	}

	r.modules[mod] = resolvedPath
	r.cache[resolvedPath] = mod
	return mod, nil
}

// sobekEngine implements the Engine interface for pure Sobek rendering
type sobekEngine struct{}

func newSobekEngine() *sobekEngine {
	return &sobekEngine{}
}

func (e *sobekEngine) Name() string { return "Sobek" }

func (e *sobekEngine) Render(t testHelper, templateFile, dataJSON string) RenderResult {
	t.Helper()
	timings := make(map[string]time.Duration)

	start := time.Now()

	testDir := getTestDir()
	templatesDir := filepath.Join(testDir, "templates")
	absTemplateFile := filepath.Join(testDir, templateFile)
	bundlePath := filepath.Join(testDir, "html-bundle.js")

	resolver := newSobekModuleResolver(testDir)

	vm := sobek.New()
	vm.SetImportModuleDynamically(func(referencingScriptOrModule interface{}, specifierValue sobek.Value, promiseCapability interface{}) {
		specifier := specifierValue.String()
		m, err := resolver.resolveModule(referencingScriptOrModule, specifier)
		if err == nil {
			err = m.Link()
		}
		vm.FinishLoadingImportModule(referencingScriptOrModule, specifierValue, promiseCapability, m, err)
	})

	// Use shared runner code generation
	runnerCode := buildRunnerJS(RunnerConfig{
		BundlePath:       bundlePath,
		TemplatePath:     absTemplateFile,
		TemplateBasePath: templatesDir,
		DataJSON:         dataJSON,
	})

	runnerPath := filepath.Join(testDir, "__runner__.mjs")
	mod, err := sobek.ParseModule(runnerPath, runnerCode, resolver.resolveModule)
	if err != nil {
		t.Fatalf("Failed to parse runner module: %v", err)
	}

	resolver.modules[mod] = runnerPath
	// Don't cache runner - it's different each time
	// resolver.cache[runnerPath] = mod

	if err := mod.Link(); err != nil {
		t.Fatalf("Failed to link module: %v", err)
	}

	promise := mod.Evaluate(vm)
	if promise.State() != sobek.PromiseStateFulfilled {
		t.Fatalf("Module evaluation failed: %v", promise.Result().Export())
	}

	result := vm.Get("__result__")
	output := ""
	if result != nil && !sobek.IsUndefined(result) && !sobek.IsNull(result) {
		output = result.String()
	}

	timings["total"] = time.Since(start)
	return RenderResult{Output: output, Timings: timings}
}

// =============================================================================
// Test
// =============================================================================

func TestSobek(t *testing.T) {
	runAllTests(t, newSobekEngine())
}
