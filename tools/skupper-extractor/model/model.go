package model

type SkupperModel struct {
	SchemaVersion            string                   `json:"schema_version"`
	Intents                  []Intent                 `json:"intents"`
	Capabilities             []Capability             `json:"capabilities"`
	Resources                []Resource               `json:"resources"`
	ImplementationMechanisms []ImplementationMechanism `json:"implementation_mechanisms"`
	Functions                []Function               `json:"functions"`
	ConfigurationEntities    []ConfigurationEntity    `json:"configuration_entities"`
}

type Provenance struct {
	Repository       string `json:"repository"`
	GitCommit        string `json:"git_commit,omitempty"`
	FilePath         string `json:"file_path"`
	SourceLine       int    `json:"source_line,omitempty"`
	ExtractionMethod string `json:"extraction_method"`
}

type Intent struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	SatisfiedBy []string    `json:"satisfied_by"`
	Provenance  *Provenance `json:"provenance,omitempty"`
}

type Capability struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description,omitempty"`
	RealizedBy    []string    `json:"realized_by"`
	ImplementedBy []string    `json:"implemented_by"`
	Provenance    *Provenance `json:"provenance,omitempty"`
}

type Resource struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	Description string     `json:"description,omitempty"`
	Provenance  Provenance `json:"provenance"`
}

type ImplementationMechanism struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Platform       string     `json:"platform"`
	EntryPoint     string     `json:"entry_point"`
	ProducesConfig []string   `json:"produces_config"`
	Provenance     Provenance `json:"provenance"`
}

type Function struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Package    string     `json:"package"`
	Signature  string     `json:"signature,omitempty"`
	Provenance Provenance `json:"provenance"`
}

type ConfigurationEntity struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Provenance  Provenance `json:"provenance"`
}
