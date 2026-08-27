// Package arch holds the tests that enforce the Constitution in CLAUDE.md.
// They scan the repository's own source, so they fail the build when a rule is
// broken rather than when someone happens to notice.
package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const modulePath = "github.com/Mann-webspider/shiplens"

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return root
}

// forEachGoFile parses every .go file under dir and hands it to fn. Paths given
// to fn are relative to the repo root so failure messages stay readable.
func forEachGoFile(t *testing.T, dir string, includeTests bool, fn func(rel string, f *ast.File)) {
	t.Helper()
	root := repoRoot(t)
	fset := token.NewFileSet()
	seen := 0

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !includeTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return perr
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		seen++
		fn(filepath.ToSlash(rel), f)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	if seen == 0 {
		t.Fatalf("walk %s: parsed no Go files — the scan is not actually checking anything", dir)
	}
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, `"`)
}

// isStdlib reports whether an import is from the standard library. Every module
// path has a dot in its first segment; no stdlib package does.
func isStdlib(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// TestCore_HasNoIOImports enforces CLAUDE.md §4: internal/core may import only
// the standard library and other core packages, and none of the standard
// library's I/O. A pure core is what makes its tests need no mocks, no network,
// no database and no clock.
//
// Test files are skipped on purpose: a core unit test may legitimately import
// a fake from internal/clocktest. The rule constrains production dependencies.
func TestCore_HasNoIOImports(t *testing.T) {
	deniedStdlib := map[string]bool{
		"database/sql": true,
		"io/ioutil":    true,
		"log":          true,
		"log/slog":     true,
		"net":          true,
		"net/http":     true,
		"net/rpc":      true,
		"os":           true,
		"os/exec":      true,
		"os/signal":    true,
		"syscall":      true,
	}
	deniedPrefixes := []string{"database/sql/", "log/", "net/http/", "os/"}

	coreDir := filepath.Join(repoRoot(t), "internal", "core")
	forEachGoFile(t, coreDir, false, func(rel string, f *ast.File) {
		for _, spec := range f.Imports {
			p := importPath(spec)

			// ports holds interfaces only and does no I/O, so depending on it
			// keeps core pure. CLAUDE.md §7.4 requires exactly this for Clock.
			if strings.HasPrefix(p, modulePath+"/internal/core") ||
				p == modulePath+"/internal/ports" {
				continue
			}
			if strings.HasPrefix(p, modulePath) {
				t.Errorf("%s imports %q — core may not depend on non-core packages; invert it with a port", rel, p)
				continue
			}
			if !isStdlib(p) {
				t.Errorf("%s imports %q — core may import only the standard library and other core packages", rel, p)
				continue
			}
			if deniedStdlib[p] {
				t.Errorf("%s imports %q — core must do no I/O", rel, p)
				continue
			}
			for _, prefix := range deniedPrefixes {
				if strings.HasPrefix(p, prefix) {
					t.Errorf("%s imports %q — core must do no I/O", rel, p)
					break
				}
			}
		}
	})
}

// TestPorts_ContainOnlyInterfaces enforces CLAUDE.md §4: internal/ports holds
// interfaces and nothing else. A helper function or a struct there is logic
// that escaped the core, or an implementation detail that escaped an adapter.
func TestPorts_ContainOnlyInterfaces(t *testing.T) {
	portsDir := filepath.Join(repoRoot(t), "internal", "ports")

	forEachGoFile(t, portsDir, true, func(rel string, f *ast.File) {
		// Subdirectories are their own packages and are not bound by this rule.
		if path.Dir(rel) != "internal/ports" {
			return
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				t.Errorf("%s declares func %s — ports must contain only interfaces", rel, d.Name.Name)
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				if d.Tok != token.TYPE {
					t.Errorf("%s declares a %s — ports must contain only interfaces", rel, strings.ToLower(d.Tok.String()))
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if _, isInterface := ts.Type.(*ast.InterfaceType); !isInterface {
						t.Errorf("%s declares type %s which is not an interface — ports must contain only interfaces", rel, ts.Name.Name)
					}
				}
			}
		}
	})
}

// TestNoTimeNowOutsideMain enforces CLAUDE.md §7.4. Reading the wall clock
// anywhere but cmd/ makes behaviour untestable and tests flaky; everything else
// takes a ports.Clock. Test files are included: a test calling time.Now() is a
// test that will fail at midnight one day.
func TestNoTimeNowOutsideMain(t *testing.T) {
	internalDir := filepath.Join(repoRoot(t), "internal")

	forEachGoFile(t, internalDir, true, func(rel string, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if pkg.Name == "time" && sel.Sel.Name == "Now" {
				t.Errorf("%s calls time.Now() — inject ports.Clock instead; only cmd/ may read the wall clock", rel)
			}
			return true
		})
	})
}

var (
	// Identifiers that name a secret. CLAUDE.md §3.8: never log a token, not
	// even truncated, and redact in error messages.
	secretName = regexp.MustCompile(`(?i)token|secret|password|passphrase|apikey|api_key|credential|bearer`)

	// Packages whose calls emit text a human or a log file will see.
	emittingPkg = map[string]bool{"log": true, "slog": true, "logger": true, "fmt": true}

	emittingFunc = map[string]bool{
		"Print": true, "Printf": true, "Println": true,
		"Fatal": true, "Fatalf": true, "Fatalln": true,
		"Panic": true, "Panicf": true, "Panicln": true,
		"Sprintf": true, "Errorf": true,
		"Error": true, "Warn": true, "Info": true, "Debug": true,
	}
)

// TestNoSecretsInLogs enforces CLAUDE.md §3.8 by refusing to let an identifier
// that names a secret be passed to anything that formats or logs.
func TestNoSecretsInLogs(t *testing.T) {
	internalDir := filepath.Join(repoRoot(t), "internal")

	forEachGoFile(t, internalDir, true, func(rel string, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || !emittingPkg[pkg.Name] || !emittingFunc[sel.Sel.Name] {
				return true
			}
			for _, arg := range call.Args {
				name := ""
				switch a := arg.(type) {
				case *ast.Ident:
					name = a.Name
				case *ast.SelectorExpr:
					name = a.Sel.Name
				}
				if name != "" && secretName.MatchString(name) {
					t.Errorf("%s passes %q to %s.%s — secrets must never be logged or formatted, not even truncated",
						rel, name, pkg.Name, sel.Sel.Name)
				}
			}
			return true
		})
	})
}
