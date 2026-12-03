package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
	"skupper-extractor/extract"
	"skupper-extractor/model"
)

func main() {
	sourceDir := flag.String("source", "", "absolute path to Skupper source tree (required)")
	outFile := flag.String("out", "model.json", "output path for model.json")
	commit := flag.String("commit", "", "git commit SHA of the source (optional)")
	curatedFile := flag.String("curated", "", "path to a JSON file whose intents and capabilities are merged into the output (optional)")
	flag.Parse()

	if *sourceDir == "" {
		fmt.Fprintln(os.Stderr, "error: --source is required")
		os.Exit(1)
	}
	abs, err := filepath.Abs(*sourceDir)
	if err != nil {
		log.Fatalf("resolving --source: %v", err)
	}
	*sourceDir = abs

	fset := token.NewFileSet()
	cfg := &packages.Config{
		Dir:  *sourceDir,
		Fset: fset,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax,
	}

	patterns := []string{
		"github.com/skupperproject/skupper/pkg/apis/skupper/v2alpha1",
		"github.com/skupperproject/skupper/internal/site",
		"github.com/skupperproject/skupper/internal/qdr",
		"github.com/skupperproject/skupper/internal/kube/site",
		"github.com/skupperproject/skupper/internal/nonkube/common",
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		log.Fatalf("loading packages: %v", err)
	}

	// Index by import path.
	byPath := make(map[string]*packages.Package, len(pkgs))
	for _, p := range pkgs {
		byPath[p.PkgPath] = p
	}

	check := func(path string) *packages.Package {
		p, ok := byPath[path]
		if !ok || len(p.Syntax) == 0 {
			log.Fatalf("package not loaded or has no syntax: %s", path)
		}
		return p
	}

	m := model.SkupperModel{
		SchemaVersion:            "0.1.0",
		Intents:                  []model.Intent{},
		Capabilities:             []model.Capability{},
		Resources:                []model.Resource{},
		ImplementationMechanisms: []model.ImplementationMechanism{},
		Functions:                []model.Function{},
		ConfigurationEntities:    []model.ConfigurationEntity{},
	}

	// pkg/apis/skupper/v2alpha1
	apiResources := extract.ExtractAPIs(
		check("github.com/skupperproject/skupper/pkg/apis/skupper/v2alpha1"),
		fset, *commit, *sourceDir,
	)
	m.Resources = append(m.Resources, apiResources...)

	// internal/site
	siteResources, siteFunctions := extract.ExtractSite(
		check("github.com/skupperproject/skupper/internal/site"),
		fset, *commit, *sourceDir,
	)
	m.Resources = append(m.Resources, siteResources...)
	m.Functions = append(m.Functions, siteFunctions...)

	// internal/qdr
	qdrConfigs, qdrResources := extract.ExtractQDR(
		check("github.com/skupperproject/skupper/internal/qdr"),
		fset, *commit, *sourceDir,
	)
	m.ConfigurationEntities = append(m.ConfigurationEntities, qdrConfigs...)
	m.Resources = append(m.Resources, qdrResources...)

	// internal/kube/site
	kubeMechs, kubeFunctions := extract.ExtractKube(
		check("github.com/skupperproject/skupper/internal/kube/site"),
		fset, *commit, *sourceDir,
	)
	m.ImplementationMechanisms = append(m.ImplementationMechanisms, kubeMechs...)
	m.Functions = append(m.Functions, kubeFunctions...)

	// internal/nonkube/common
	nonkubeMechs, nonkubeFunctions := extract.ExtractNonKube(
		check("github.com/skupperproject/skupper/internal/nonkube/common"),
		fset, *commit, *sourceDir,
	)
	m.ImplementationMechanisms = append(m.ImplementationMechanisms, nonkubeMechs...)
	m.Functions = append(m.Functions, nonkubeFunctions...)

	// Merge curated intents and capabilities from an optional overlay file.
	if *curatedFile != "" {
		cf, err := os.Open(*curatedFile)
		if err != nil {
			log.Fatalf("opening --curated file: %v", err)
		}
		var curated model.SkupperModel
		if err := json.NewDecoder(cf).Decode(&curated); err != nil {
			cf.Close()
			log.Fatalf("parsing --curated file: %v", err)
		}
		cf.Close()
		m.Intents = append(m.Intents, curated.Intents...)
		m.Capabilities = append(m.Capabilities, curated.Capabilities...)
	}

	// Sort each array by ID for stable output.
	sort.Slice(m.Resources, func(i, j int) bool { return m.Resources[i].ID < m.Resources[j].ID })
	sort.Slice(m.ImplementationMechanisms, func(i, j int) bool {
		return m.ImplementationMechanisms[i].ID < m.ImplementationMechanisms[j].ID
	})
	sort.Slice(m.Functions, func(i, j int) bool { return m.Functions[i].ID < m.Functions[j].ID })
	sort.Slice(m.ConfigurationEntities, func(i, j int) bool {
		return m.ConfigurationEntities[i].ID < m.ConfigurationEntities[j].ID
	})

	// Write output.
	if err := os.MkdirAll(filepath.Dir(*outFile), 0o755); err != nil {
		log.Fatalf("creating output directory: %v", err)
	}
	f, err := os.Create(*outFile)
	if err != nil {
		log.Fatalf("creating output file: %v", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		log.Fatalf("encoding JSON: %v", err)
	}
	fmt.Fprintf(os.Stderr, "wrote %s\n", *outFile)

	total := sourceStats(*sourceDir)
	fmt.Fprintf(os.Stderr, "coverage: %d/%d packages · %d/%d types · %d/%d functions\n",
		len(pkgs), total.packages,
		len(m.Resources), total.types,
		len(m.Functions), total.functions,
	)
}

type stats struct{ packages, types, functions int }

// sourceStats counts non-test packages, exported struct types, and functions
// in sourceDir by scanning file contents line by line.
func sourceStats(sourceDir string) stats {
	dirs := make(map[string]struct{})
	var s stats
	filepath.WalkDir(sourceDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		dirs[filepath.Dir(path)] = struct{}{}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "type ") && strings.Contains(line, " struct") &&
				len(line) > 5 && line[5] >= 'A' && line[5] <= 'Z' {
				s.types++
			} else if strings.HasPrefix(line, "func ") {
				s.functions++
			}
		}
		return nil
	})
	s.packages = len(dirs)
	return s
}
