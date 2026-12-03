package extract

import (
	"go/token"

	"golang.org/x/tools/go/packages"
	"skupper-extractor/model"
)

// kubeTargets maps (receiver, funcName) → funcID for kube entry points.
var kubeTargets = []funcTarget{
	{name: "Reconcile", receiver: "Site", id: "func:site-reconcile"},
	{name: "CheckConnector", receiver: "Site", id: "func:check-connector"},
	{name: "CheckListener", receiver: "Site", id: "func:check-listener"},
	{name: "CheckLink", receiver: "Site", id: "func:check-link"},
	{name: "CheckRouterAccess", receiver: "Site", id: "func:check-router-access"},
}

// kubeMechID maps function ID to mechanism ID for kube entry points.
var kubeMechID = map[string]string{
	"func:site-reconcile":    "mech:kube-site-reconcile",
	"func:check-connector":   "mech:check-connector",
	"func:check-listener":    "mech:check-listener",
	"func:check-link":        "mech:check-link",
	"func:check-router-access": "mech:check-router-access",
}

// kubeMechName is the human-readable name for each mechanism.
var kubeMechName = map[string]string{
	"mech:kube-site-reconcile": "Site.Reconcile (kube)",
	"mech:check-connector":     "Site.CheckConnector (kube)",
	"mech:check-listener":      "Site.CheckListener (kube)",
	"mech:check-link":          "Site.CheckLink (kube)",
	"mech:check-router-access": "Site.CheckRouterAccess (kube)",
}

// ExtractKube extracts CheckConnector and CheckListener entry points from
// internal/kube/site and returns one ImplementationMechanism and one Function
// for each.
func ExtractKube(pkg *packages.Package, fset *token.FileSet, commit, sourceDir string) ([]model.ImplementationMechanism, []model.Function) {
	decls := findFuncDecls(fset, pkg.Syntax, pkg.PkgPath, kubeTargets)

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
		mechID := kubeMechID[fd.id]
		name := kubeMechName[mechID]
		mechs = append(mechs, model.ImplementationMechanism{
			ID:             mechID,
			Name:           name,
			Platform:       "kubernetes",
			EntryPoint:     fd.id,
			ProducesConfig: []string{},
			Provenance:     prov,
		})
	}
	return mechs, functions
}
