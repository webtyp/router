// Package layoutscan verifies the structural layout of a webtyp application.
//
// This package is BUILD TOOLING, not WASM code. It uses go/ast, go/parser and
// go/token from the standard library, which is correct and deliberate: do not
// "fix" those imports, and do not move this code into the package root — the
// root must stay WASM-safe.
package layoutscan

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"

	"webtyp.com/router/routescan"
)

// Violation is one broken rule, located. Rule is the stable identifier a test
// asserts against; Message is what a human reads.
type Violation struct {
	File    string // ruta relativa a rootDir
	Line    int    // 0 cuando la violación es del archivo entero, no de una línea
	Rule    string // una de las constantes Rule* de abajo
	Message string
}

// Rule constants exported for stable test assertions.
const (
	RuleForbiddenFileName = "forbidden-file-name"
	// RuleModuleSubdirectory flags subdirectories inside a module directory (R2).
	// docs/ and the side folders (backend/, frontend/, buildassets/) are exempt.
	RuleModuleSubdirectory = "module-subdirectory"
	RuleTestOutsideTests   = "test-outside-tests"
	RuleUntypedResult      = "untyped-result"
	RuleRegisterArity      = "register-arity"
	RuleUnknownWebMain     = "unknown-web-main"
	RuleEdgeDirectory      = "edge-directory"
)

// Build tags are not checked here: devflow's gotest (sides) owns that rule, so it lives in one place.

// allowedModuleDirs are the only folders a module may hold: its docs and the three sides of BUILD_DESTINATIONS D34
// (server-only code, code that needs syscall/js, code that only runs while sitec builds).
var allowedModuleDirs = []string{"docs", "backend", "frontend", "buildassets"}

// webFolders are the binary folders under web/: one main per folder, plus the static files and the Web Workers.
var webFolders = []string{"browser", "server", "edge", "public", "webworkers"}

func isOneOf(name string, set []string) bool {
	for _, s := range set {
		if s == name {
			return true
		}
	}
	return false
}

// VerifyLayout reports EVERY structural violation under rootDir.
//
// It returns all of them, never just the first: a caller fixing one rule at a
// time re-runs the whole build for each, and an agent given a single error
// fixes it and stops. The empty slice is a conforming project.
//
// It reads source; it never builds or runs anything.
func VerifyLayout(rootDir string) []Violation {
	var violations []Violation

	checkTestsOutsideTests(rootDir, &violations)
	checkModules(rootDir, &violations)
	checkWebMains(rootDir, &violations)
	checkRegisterArity(rootDir, &violations)

	return violations
}

// isIgnoredDir reports whether a path relative to rootDir is in an ignored directory.
func isIgnoredDir(rel string) bool {
	parts := strings.Split(rel, "/")
	if len(parts) == 0 {
		return false
	}
	switch parts[0] {
	case ".git", ".build", "vendor", "node_modules", "docs":
		return true
	case "web":
		return len(parts) >= 2 && parts[1] == "public"
	}
	return false
}

// checkTestsOutsideTests enforces R5 (RuleTestOutsideTests).
func checkTestsOutsideTests(rootDir string, violations *[]Violation) {
	_ = filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		relPath, err := filepath.Rel(rootDir, path)
		if err != nil {
			return nil
		}
		rel := filepath.ToSlash(relPath)
		if rel == "." {
			return nil
		}

		if info.IsDir() {
			if rel == "tests" || strings.HasPrefix(rel, "tests/") {
				return filepath.SkipDir
			}
			if isIgnoredDir(rel) {
				return filepath.SkipDir
			}
			return nil
		}

		if isIgnoredDir(rel) {
			return nil
		}

		if strings.HasSuffix(info.Name(), "_test.go") {
			*violations = append(*violations, Violation{
				File:    rel,
				Line:    0,
				Rule:    RuleTestOutsideTests,
				Message: fmt.Sprintf("%s: test files must reside inside tests/", rel),
			})
		}
		return nil
	})
}

// isForbiddenFileName reports whether a file name inside a module subdirectory is forbidden (R1).
func isForbiddenFileName(name string) bool {
	if name == "init.go" || name == "backend.go" || name == "view.go" || name == "frontend.go" || name == "client.go" {
		return true
	}
	if strings.HasSuffix(name, "_wasm.go") {
		return true
	}
	return false
}

// checkModules enforces R1, R2, R3, R4, R6 under modules/.
func checkModules(rootDir string, violations *[]Violation) {
	modulesDir := filepath.Join(rootDir, "modules")
	entries, err := os.ReadDir(modulesDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		fileName := entry.Name()
		fullPath := filepath.Join(modulesDir, fileName)
		relFile := "modules/" + fileName

		if !entry.IsDir() {
			if strings.HasSuffix(fileName, ".go") {
				checkModuleFile(relFile, fullPath, violations)
			}
			continue
		}

		// entry is a module directory: modules/<m>/
		m := fileName
		mDir := fullPath
		mEntries, err := os.ReadDir(mDir)
		if err != nil {
			continue
		}

		for _, mEntry := range mEntries {
			subName := mEntry.Name()
			relSub := "modules/" + m + "/" + subName
			fullSub := filepath.Join(mDir, subName)

			if mEntry.IsDir() {
				// R2: a subdirectory hides code without an owner (an internal/, a local copy of something that belongs
				// upstream). docs/ moves with what it documents, and the side folders are how D34 separates binaries.
				if isOneOf(subName, allowedModuleDirs) {
					continue
				}
				// R2: RuleModuleSubdirectory
				*violations = append(*violations, Violation{
					File:    relSub,
					Line:    0,
					Rule:    RuleModuleSubdirectory,
					Message: fmt.Sprintf("%s: modules/%s may only hold docs/, backend/, frontend/ and buildassets/", relSub, m),
				})
				continue
			}

			// R1: RuleForbiddenFileName
			if isForbiddenFileName(subName) {
				msg := fmt.Sprintf("%s: `%s` is forbidden in module directory", relSub, subName)
				if subName == "init.go" {
					msg = fmt.Sprintf("%s: `init.go` is not a module file — server code goes to backend/, code that needs syscall/js to frontend/, the rest stays in the module root", relSub)
				}
				*violations = append(*violations, Violation{
					File:    relSub,
					Line:    0,
					Rule:    RuleForbiddenFileName,
					Message: msg,
				})
			}

			if strings.HasSuffix(subName, ".go") {
				checkModuleFile(relSub, fullSub, violations)
			}
		}
	}
}

// checkModuleFile inspects a Go file in modules/ or modules/<m>/ for R6.
func checkModuleFile(relFile, fullPath string, violations *[]Violation) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, fullPath, nil, parser.ParseComments)
	if err != nil {
		*violations = append(*violations, Violation{
			File:    relFile,
			Line:    0,
			Rule:    RuleUntypedResult,
			Message: err.Error(),
		})
		return
	}

	// R6: RuleUntypedResult
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Type == nil || fn.Type.Results == nil {
			continue
		}
		for _, field := range fn.Type.Results.List {
			if isUntypedArray(field.Type) {
				line := fset.Position(fn.Pos()).Line
				*violations = append(*violations, Violation{
					File:    relFile,
					Line:    line,
					Rule:    RuleUntypedResult,
					Message: fmt.Sprintf("%s:%d: function %s returns []any or []interface{}", relFile, line, fn.Name.Name),
				})
			}
		}
	}
}

// isUntypedArray reports whether expr represents []any or []interface{}.
func isUntypedArray(expr ast.Expr) bool {
	arr, ok := expr.(*ast.ArrayType)
	if !ok || arr.Len != nil {
		return false
	}
	switch elt := arr.Elt.(type) {
	case *ast.Ident:
		return elt.Name == "any"
	case *ast.InterfaceType:
		return elt.Methods == nil || len(elt.Methods.List) == 0
	}
	return false
}

// checkRegisterArity enforces R7 (RuleRegisterArity).
func checkRegisterArity(rootDir string, violations *[]Violation) {
	routesPath := filepath.Join(rootDir, routescan.DefaultFile)
	if _, err := os.Stat(routesPath); err != nil {
		return
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, routesPath, nil, 0)
	if err != nil {
		*violations = append(*violations, Violation{
			File:    routescan.DefaultFile,
			Line:    0,
			Rule:    RuleRegisterArity,
			Message: err.Error(),
		})
		return
	}

	routerName := routescan.LocalRouterName(f)

	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Type == nil {
			continue
		}
		_, isRouterParam := routescan.RouterParam(fn, routerName)
		if isRouterParam || fn.Name.Name == "Register" {
			numParams := countParams(fn.Type.Params)
			if numParams != 1 {
				line := fset.Position(fn.Pos()).Line
				*violations = append(*violations, Violation{
					File:    routescan.DefaultFile,
					Line:    line,
					Rule:    RuleRegisterArity,
					Message: fmt.Sprintf("%s:%d: Register function must take exactly one parameter (router.Router)", routescan.DefaultFile, line),
				})
			}
		}
	}
}

// countParams counts total parameter variables in a function parameter list.
func countParams(params *ast.FieldList) int {
	if params == nil {
		return 0
	}
	count := 0
	for _, field := range params.List {
		if len(field.Names) == 0 {
			count++
		} else {
			count += len(field.Names)
		}
	}
	return count
}

// checkWebMains enforces one binary per folder in web/ and no edge/ at the root.
func checkWebMains(rootDir string, violations *[]Violation) {
	if fi, err := os.Stat(filepath.Join(rootDir, "edge")); err == nil && fi.IsDir() {
		*violations = append(*violations, Violation{
			File:    "edge",
			Line:    0,
			Rule:    RuleEdgeDirectory,
			Message: "edge/: the Worker main is web/edge/main.go; delete edge/",
		})
	}

	webDir := filepath.Join(rootDir, "web")
	_ = filepath.WalkDir(webDir, func(fpath string, d os.DirEntry, err error) error {
		if err != nil || fpath == webDir {
			return nil
		}

		relPath, err := filepath.Rel(rootDir, fpath)
		if err != nil {
			return nil
		}
		relPath = filepath.ToSlash(relPath)

		if d.IsDir() {
			if path.Dir(relPath) == "web" {
				name := d.Name()
				if !isOneOf(name, webFolders) {
					hasGo := false
					entries, _ := os.ReadDir(fpath)
					for _, e := range entries {
						if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
							hasGo = true
							break
						}
					}
					if hasGo {
						*violations = append(*violations, Violation{
							File:    relPath,
							Line:    0,
							Rule:    RuleUnknownWebMain,
							Message: fmt.Sprintf("%s/: unknown binary folder; web/ holds browser/, server/, edge/, public/ and webworkers/", relPath),
						})
					}
				}
			}
			return nil
		}

		if path.Dir(relPath) == "web" && strings.HasSuffix(d.Name(), ".go") && !strings.HasSuffix(d.Name(), "_test.go") {
			if d.Name() == "client.go" {
				*violations = append(*violations, Violation{
					File:    relPath,
					Line:    0,
					Rule:    RuleUnknownWebMain,
					Message: "web/client.go: move to web/browser/main.go (the binary is browser.wasm)",
				})
			} else {
				*violations = append(*violations, Violation{
					File:    relPath,
					Line:    0,
					Rule:    RuleUnknownWebMain,
					Message: fmt.Sprintf("%s: each binary has its own folder: web/browser/main.go, web/server/main.go, web/edge/main.go", relPath),
				})
			}
			return nil
		}

		return nil
	})
}
