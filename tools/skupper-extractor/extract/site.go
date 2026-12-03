package extract

import (
	"go/token"

	"golang.org/x/tools/go/packages"
	"skupper-extractor/model"
)

// ExtractSite extracts the Bindings struct and UpdateBridgeConfig* functions
// from internal/site.
func ExtractSite(pkg *packages.Package, fset *token.FileSet, commit, sourceDir string) ([]model.Resource, []model.Function) {
	typeDecls := findTypeDecls(fset, pkg.Syntax, map[string]bool{"Bindings": true})

	funcTargets := []funcTarget{
		{name: "UpdateBridgeConfigForConnector"},
		{name: "UpdateBridgeConfigForListener"},
	}
	funcDecls := findFuncDecls(fset, pkg.Syntax, pkg.PkgPath, funcTargets)

	var resources []model.Resource
	for name, pos := range typeDecls {
		resources = append(resources, model.Resource{
			ID:   "resource:" + camelToKebab(name),
			Name: name,
			Kind: "struct",
			Provenance: model.Provenance{
				Repository:       "skupper",
				GitCommit:        commit,
				FilePath:         relPath(pos.Filename, sourceDir),
				SourceLine:       pos.Line,
				ExtractionMethod: "extracted",
			},
		})
	}

	var functions []model.Function
	for _, fd := range funcDecls {
		functions = append(functions, model.Function{
			ID:      fd.id,
			Name:    fd.name,
			Package: fd.pkg,
			Provenance: model.Provenance{
				Repository:       "skupper",
				GitCommit:        commit,
				FilePath:         relPath(fd.pos.Filename, sourceDir),
				SourceLine:       fd.pos.Line,
				ExtractionMethod: "extracted",
			},
		})
	}
	return resources, functions
}
