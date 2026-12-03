package extract

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"
)

// camelToKebab converts CamelCase to kebab-case.
// "TcpEndpoint" → "tcp-endpoint", "CheckConnector" → "check-connector".
func camelToKebab(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('-')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// relPath strips sourceDir prefix from an absolute path to get the
// repo-relative path (e.g. "internal/site/connector.go").
func relPath(abs, sourceDir string) string {
	// Normalise trailing slash on sourceDir.
	if !strings.HasSuffix(sourceDir, "/") {
		sourceDir += "/"
	}
	if strings.HasPrefix(abs, sourceDir) {
		return abs[len(sourceDir):]
	}
	return abs
}

// findTypeDecls walks pkg.Syntax and returns positions for type declarations
// whose names are in the given set.
func findTypeDecls(fset *token.FileSet, files []*ast.File, names map[string]bool) map[string]token.Position {
	result := make(map[string]token.Position)
	for _, f := range files {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts := spec.(*ast.TypeSpec)
				if names[ts.Name.Name] {
					result[ts.Name.Name] = fset.Position(ts.Name.Pos())
				}
			}
		}
	}
	return result
}

// funcTarget describes a function to find by name and optional receiver type.
type funcTarget struct {
	name     string
	receiver string // empty = top-level func; non-empty = method receiver type name
	id       string // override ID; if empty, derived via camelToKebab
}

type funcDecl struct {
	name     string
	id       string
	pkg      string
	pos      token.Position
	receiver string
}

// findFuncDecls walks pkg.Syntax and returns declarations matching targets.
func findFuncDecls(fset *token.FileSet, files []*ast.File, pkgPath string, targets []funcTarget) []funcDecl {
	// Build lookup: name → []funcTarget (multiple targets may share a name with
	// different receivers)
	byName := make(map[string][]funcTarget)
	for _, t := range targets {
		byName[t.name] = append(byName[t.name], t)
	}

	var results []funcDecl
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ts, ok := byName[fd.Name.Name]
			if !ok {
				continue
			}
			recvType := receiverType(fd)
			for _, t := range ts {
				if t.receiver != "" && t.receiver != recvType {
					continue
				}
				id := t.id
				if id == "" {
					id = "func:" + camelToKebab(fd.Name.Name)
				}
				results = append(results, funcDecl{
					name:     fd.Name.Name,
					id:       id,
					pkg:      pkgPath,
					pos:      fset.Position(fd.Name.Pos()),
					receiver: recvType,
				})
			}
		}
	}
	return results
}

// receiverType extracts the base type name from a method receiver field.
func receiverType(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	expr := fd.Recv.List[0].Type
	// Strip pointer: *T → T
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}
