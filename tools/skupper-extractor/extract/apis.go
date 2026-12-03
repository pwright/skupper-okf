package extract

import (
	"go/token"

	"golang.org/x/tools/go/packages"
	"skupper-extractor/model"
)

// ExtractAPIs extracts Connector and Listener resource types from
// pkg/apis/skupper/v2alpha1. Name-matches Connector, Listener,
// ConnectorSpec, ListenerSpec and returns a Resource for each.
func ExtractAPIs(pkg *packages.Package, fset *token.FileSet, commit, sourceDir string) []model.Resource {
	targets := map[string]bool{
		"Connector":       true,
		"ConnectorSpec":   true,
		"Listener":        true,
		"ListenerSpec":    true,
		"Site":            true,
		"SiteSpec":        true,
		"Link":            true,
		"LinkSpec":        true,
		"AccessGrant":     true,
		"AccessGrantSpec": true,
		"AccessToken":     true,
		"AccessTokenSpec": true,
		"RouterAccess":    true,
		"RouterAccessSpec": true,
	}
	decls := findTypeDecls(fset, pkg.Syntax, targets)

	var resources []model.Resource
	for name, pos := range decls {
		resources = append(resources, model.Resource{
			ID:   "resource:" + camelToKebab(name),
			Name: name,
			Kind: "crd",
			Provenance: model.Provenance{
				Repository:       "skupper",
				GitCommit:        commit,
				FilePath:         relPath(pos.Filename, sourceDir),
				SourceLine:       pos.Line,
				ExtractionMethod: "extracted",
			},
		})
	}
	return resources
}
