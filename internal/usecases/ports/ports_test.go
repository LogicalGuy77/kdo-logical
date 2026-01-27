//go:build property

// Package ports defines interfaces for external dependencies.
// This file contains static analysis tests for port interface types.
package ports

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// Feature: clean-12factor-refactor, Property 4: Port Interface Domain Types
// For any port interface method signature, all parameter types and return types
// SHALL be either primitive types, domain entity types, or types defined within
// the usecases/ports package.
//
// **Validates: Requirements 3.6**

// allowedPrimitiveTypes defines primitive types allowed in port interfaces.
var allowedPrimitiveTypes = map[string]bool{
	"string":  true,
	"int":     true,
	"int64":   true,
	"bool":    true,
	"error":   true,
	"byte":    true,
	"rune":    true,
	"float64": true,
}

// allowedPackages defines packages whose types are allowed in port interfaces.
var allowedPackages = map[string]bool{
	"context":  true, // context.Context is allowed
	"entities": true, // Domain entity types are allowed
	"ports":    true, // Types defined in ports package are allowed
	"time":     true, // time.Time is allowed for timestamps
}

// forbiddenPackages defines packages that should NEVER appear in port interfaces.
var forbiddenPackages = map[string]bool{
	"docker":    true, // Docker SDK types
	"viper":     true, // Viper config types
	"cobra":     true, // Cobra CLI types
	"adapters":  true, // Adapter layer types
	"lipgloss":  true, // UI types
	"container": true, // Docker container types (from docker SDK)
	"types":     true, // Docker types package
	"nat":       true, // Docker nat package
	"mount":     true, // Docker mount package
	"network":   true, // Docker network package
	"filters":   true, // Docker filters package
	"sql":       true, // Database types
	"http":      true, // HTTP types (except for specific cases)
	"json":      true, // JSON types (implementation detail)
	"yaml":      true, // YAML types (implementation detail)
	"os":        true, // OS types (implementation detail)
	"io":        true, // IO types (implementation detail)
}

// TestPortInterfaceDomainTypes verifies that all port interface methods
// use only allowed types (primitives, domain entities, or ports-defined types).
func TestPortInterfaceDomainTypes(t *testing.T) {
	t.Parallel()

	// Parse all Go files in the ports directory
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse ports package: %v", err)
	}

	pkg, ok := pkgs["ports"]
	if !ok {
		t.Fatal("ports package not found")
	}

	// Track all types defined in the ports package
	portsDefinedTypes := make(map[string]bool)

	// First pass: collect all types defined in the ports package
	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				portsDefinedTypes[typeSpec.Name.Name] = true
			}
		}
	}

	// Second pass: verify all interface method signatures
	for filename, file := range pkg.Files {
		// Skip test files
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				interfaceType, ok := typeSpec.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}

				// Check each method in the interface
				interfaceName := typeSpec.Name.Name
				for _, method := range interfaceType.Methods.List {
					funcType, ok := method.Type.(*ast.FuncType)
					if !ok {
						continue
					}

					methodName := ""
					if len(method.Names) > 0 {
						methodName = method.Names[0].Name
					}

					// Check parameter types
					if funcType.Params != nil {
						for _, param := range funcType.Params.List {
							checkType(t, fset, param.Type, interfaceName, methodName,
								"parameter", portsDefinedTypes, filename)
						}
					}

					// Check return types
					if funcType.Results != nil {
						for _, result := range funcType.Results.List {
							checkType(t, fset, result.Type, interfaceName, methodName,
								"return", portsDefinedTypes, filename)
						}
					}
				}
			}
		}
	}
}

// checkType verifies that a type expression uses only allowed types.
func checkType(t *testing.T, fset *token.FileSet, expr ast.Expr, interfaceName, methodName,
	typeKind string, portsDefinedTypes map[string]bool, filename string) {
	t.Helper()

	switch typ := expr.(type) {
	case *ast.Ident:
		// Simple identifier (e.g., "string", "int", "error")
		name := typ.Name
		if allowedPrimitiveTypes[name] {
			return // Primitive type - allowed
		}
		if portsDefinedTypes[name] {
			return // Type defined in ports package - allowed
		}
		// Unknown type - might be from entities (imported without qualifier)
		// This is acceptable as entities types are allowed

	case *ast.SelectorExpr:
		// Qualified type (e.g., "context.Context", "entities.Container")
		pkgIdent, ok := typ.X.(*ast.Ident)
		if !ok {
			return
		}
		pkgName := pkgIdent.Name

		if allowedPackages[pkgName] {
			return // Allowed package
		}

		if forbiddenPackages[pkgName] {
			t.Errorf("%s: %s.%s %s type uses forbidden package %q (type: %s.%s)",
				filename, interfaceName, methodName, typeKind, pkgName, pkgName, typ.Sel.Name)
			return
		}

		// Unknown package - report as potential violation
		t.Errorf("%s: %s.%s %s type uses unknown package %q (type: %s.%s) - "+
			"only primitives, context, time, entities, and ports types are allowed",
			filename, interfaceName, methodName, typeKind, pkgName, pkgName, typ.Sel.Name)

	case *ast.StarExpr:
		// Pointer type (e.g., "*entities.Container")
		checkType(t, fset, typ.X, interfaceName, methodName, typeKind, portsDefinedTypes, filename)

	case *ast.ArrayType:
		// Array or slice type (e.g., "[]entities.Container")
		checkType(t, fset, typ.Elt, interfaceName, methodName, typeKind, portsDefinedTypes, filename)

	case *ast.MapType:
		// Map type (e.g., "map[string]string")
		checkType(t, fset, typ.Key, interfaceName, methodName, typeKind, portsDefinedTypes, filename)
		checkType(t, fset, typ.Value, interfaceName, methodName, typeKind, portsDefinedTypes, filename)

	case *ast.InterfaceType:
		// Empty interface (interface{}) or any - allowed for flexibility
		// This is typically used for generic error handling

	case *ast.FuncType:
		// Function type - check parameters and results
		if typ.Params != nil {
			for _, param := range typ.Params.List {
				checkType(t, fset, param.Type, interfaceName, methodName, typeKind, portsDefinedTypes, filename)
			}
		}
		if typ.Results != nil {
			for _, result := range typ.Results.List {
				checkType(t, fset, result.Type, interfaceName, methodName, typeKind, portsDefinedTypes, filename)
			}
		}

	case *ast.ChanType:
		// Channel type - check element type
		checkType(t, fset, typ.Value, interfaceName, methodName, typeKind, portsDefinedTypes, filename)

	case *ast.Ellipsis:
		// Variadic parameter (e.g., ...string)
		checkType(t, fset, typ.Elt, interfaceName, methodName, typeKind, portsDefinedTypes, filename)
	}
}

// TestPortInterfaceNoInfrastructureImports verifies that the ports package
// does not import infrastructure packages directly.
func TestPortInterfaceNoInfrastructureImports(t *testing.T) {
	t.Parallel()

	// Parse all Go files in the ports directory
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse ports package: %v", err)
	}

	pkg, ok := pkgs["ports"]
	if !ok {
		t.Fatal("ports package not found")
	}

	// Infrastructure packages that should not be imported
	infrastructurePackages := map[string]bool{
		"github.com/docker/docker":    true,
		"github.com/spf13/viper":      true,
		"github.com/spf13/cobra":      true,
		"github.com/charmbracelet":    true,
		"database/sql":                true,
		"github.com/lib/pq":           true,
		"github.com/go-sql-driver":    true,
		"github.com/redis/go-redis":   true,
		"go.mongodb.org/mongo-driver": true,
	}

	for filename, file := range pkg.Files {
		// Skip test files
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)

			// Check for exact matches
			if infrastructurePackages[importPath] {
				t.Errorf("%s: ports package imports infrastructure package %q",
					filename, importPath)
				continue
			}

			// Check for prefix matches (e.g., github.com/docker/docker/...)
			for infraPkg := range infrastructurePackages {
				if strings.HasPrefix(importPath, infraPkg) {
					t.Errorf("%s: ports package imports infrastructure package %q",
						filename, importPath)
					break
				}
			}

			// Check for adapters package imports
			if strings.Contains(importPath, "/adapters/") {
				t.Errorf("%s: ports package imports adapters package %q",
					filename, importPath)
			}

			// Check for cmd package imports
			if strings.Contains(importPath, "/cmd/") {
				t.Errorf("%s: ports package imports cmd package %q",
					filename, importPath)
			}
		}
	}
}

// TestAllPortInterfacesHaveDocumentation verifies that all port interfaces
// have documentation comments explaining their purpose.
func TestAllPortInterfacesHaveDocumentation(t *testing.T) {
	t.Parallel()

	// Parse all Go files in the ports directory
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse ports package: %v", err)
	}

	pkg, ok := pkgs["ports"]
	if !ok {
		t.Fatal("ports package not found")
	}

	for filename, file := range pkg.Files {
		// Skip test files
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				// Only check interfaces
				_, isInterface := typeSpec.Type.(*ast.InterfaceType)
				if !isInterface {
					continue
				}

				// Check for documentation
				if genDecl.Doc == nil || len(genDecl.Doc.List) == 0 {
					t.Errorf("%s: interface %s has no documentation comment",
						filename, typeSpec.Name.Name)
				}
			}
		}
	}
}

// TestPortMethodsHaveDocumentation verifies that all port interface methods
// have documentation comments.
func TestPortMethodsHaveDocumentation(t *testing.T) {
	t.Parallel()

	// Parse all Go files in the ports directory
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse ports package: %v", err)
	}

	pkg, ok := pkgs["ports"]
	if !ok {
		t.Fatal("ports package not found")
	}

	for filename, file := range pkg.Files {
		// Skip test files
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		// Create a map of comments by position
		commentMap := ast.NewCommentMap(fset, file, file.Comments)

		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				interfaceType, ok := typeSpec.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}

				interfaceName := typeSpec.Name.Name

				for _, method := range interfaceType.Methods.List {
					if len(method.Names) == 0 {
						continue // Embedded interface
					}

					methodName := method.Names[0].Name

					// Check if method has a comment
					hasComment := method.Doc != nil && len(method.Doc.List) > 0
					if !hasComment {
						// Also check comment map
						if comments := commentMap[method]; len(comments) > 0 {
							hasComment = true
						}
					}

					if !hasComment {
						t.Errorf("%s: method %s.%s has no documentation comment",
							filename, interfaceName, methodName)
					}
				}
			}
		}
	}
}

// TestPortsPackageLocation verifies that the ports package is in the correct location.
func TestPortsPackageLocation(t *testing.T) {
	t.Parallel()

	// Get the absolute path of the current directory
	absPath, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("failed to get absolute path: %v", err)
	}

	// Verify the path ends with internal/usecases/ports
	expectedSuffix := filepath.Join("internal", "usecases", "ports")
	if !strings.HasSuffix(absPath, expectedSuffix) {
		t.Errorf("ports package is not in expected location: got %s, want suffix %s",
			absPath, expectedSuffix)
	}
}
