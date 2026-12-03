package extract

import (
	"go/token"

	"golang.org/x/tools/go/packages"
	"skupper-extractor/model"
)

// nonkubeTargets finds the Render method on FileSystemConfigurationRenderer.
var nonkubeTargets = []funcTarget{
	{
		name:     "Render",
		receiver: "FileSystemConfigurationRenderer",
		id:       "func:fs-config-render",
	},
}

// ExtractNonKube extracts the Render entry point from internal/nonkube/common
// and returns one ImplementationMechanism and one Function.
func ExtractNonKube(pkg *packages.Package, fset *token.FileSet, commit, sourceDir string) ([]model.ImplementationMechanism, []model.Function) {
	decls := findFuncDecls(fset, pkg.Syntax, pkg.PkgPath, nonkubeTargets)

	var mechs []model.ImplementationMechanism
	var functions []model.Function

	for _, fd := range decls {
		prov := model.Provenance{
			Repository:       "skupper",
			GitCommit:        commit,
			FilePath:         relPath(fd.pos.Filename, sourceDir),
			SourceLine:       fd.pos.Line,
			ExtractionMethod: "extracted",
		}
		functions = append(functions, model.Function{
			ID:         fd.id,
			Name:       fd.name,
			Package:    fd.pkg,
			Provenance: prov,
		})
		mechs = append(mechs, model.ImplementationMechanism{
			ID:             "mech:fs-config-render",
			Name:           "FileSystemConfigurationRenderer.Render (non-kube)",
			Platform:       "podman",
			EntryPoint:     fd.id,
			ProducesConfig: []string{},
			Provenance:     prov,
		})
	}
	return mechs, functions
}
