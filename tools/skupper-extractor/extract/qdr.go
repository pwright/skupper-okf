package extract

import (
	"go/token"

	"golang.org/x/tools/go/packages"
	"skupper-extractor/model"
)

// ExtractQDR extracts configuration entities and the RouterConfig struct
// from internal/qdr.
func ExtractQDR(pkg *packages.Package, fset *token.FileSet, commit, sourceDir string) ([]model.ConfigurationEntity, []model.Resource) {
	configNames := map[string]bool{
		"TcpEndpoint": true,
		"BridgeConfig": true,
	}
	configDecls := findTypeDecls(fset, pkg.Syntax, configNames)

	resourceNames := map[string]bool{
		"RouterConfig": true,
	}
	resourceDecls := findTypeDecls(fset, pkg.Syntax, resourceNames)

	var configEntities []model.ConfigurationEntity
	for name, pos := range configDecls {
		configEntities = append(configEntities, model.ConfigurationEntity{
			ID:   "config:" + camelToKebab(name),
			Name: name,
			Provenance: model.Provenance{
				Repository:       "skupper",
				GitCommit:        commit,
				FilePath:         relPath(pos.Filename, sourceDir),
				SourceLine:       pos.Line,
				ExtractionMethod: "extracted",
			},
		})
	}

	var resources []model.Resource
	for name, pos := range resourceDecls {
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
	return configEntities, resources
}
