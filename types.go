package main

type AnalysisResult struct {
	Options []RemediationOption `json:"options" yaml:"options"`
}

type RemediationOption struct {
	Title           string          `json:"title" yaml:"title"`
	Summary         string          `json:"summary" yaml:"summary"`
	Diagnosis       Diagnosis       `json:"diagnosis" yaml:"diagnosis"`
	RemediationPlan RemediationPlan `json:"remediationPlan" yaml:"remediationPlan"`
	Verification    Verification    `json:"verification" yaml:"verification"`
	RBAC            RBACResult      `json:"rbac" yaml:"rbac"`
}

type Diagnosis struct {
	Summary    string `json:"summary" yaml:"summary"`
	Confidence string `json:"confidence" yaml:"confidence"`
	RootCause  string `json:"rootCause" yaml:"rootCause"`
}

type RemediationPlan struct {
	Description     string       `json:"description" yaml:"description"`
	Actions         []Action     `json:"actions" yaml:"actions"`
	Risk            string       `json:"risk" yaml:"risk"`
	Reversible      string       `json:"reversible" yaml:"reversible"`
	EstimatedImpact string       `json:"estimatedImpact" yaml:"estimatedImpact"`
	RollbackPlan    RollbackPlan `json:"rollbackPlan" yaml:"rollbackPlan"`
}

type Action struct {
	Command     string `json:"command" yaml:"command"`
	Type        string `json:"type" yaml:"type"`
	Description string `json:"description" yaml:"description"`
}

type RollbackPlan struct {
	Command     string `json:"command" yaml:"command"`
	Description string `json:"description" yaml:"description"`
}

type Verification struct {
	Description string             `json:"description" yaml:"description"`
	Steps       []VerificationStep `json:"steps" yaml:"steps"`
}

type VerificationStep struct {
	Name     string `json:"name" yaml:"name"`
	Command  string `json:"command" yaml:"command"`
	Expected string `json:"expected" yaml:"expected"`
	Type     string `json:"type" yaml:"type"`
}

type RBACResult struct {
	NamespaceScoped []RBACRule `json:"namespaceScoped" yaml:"namespaceScoped"`
	ClusterScoped   []RBACRule `json:"clusterScoped" yaml:"clusterScoped"`
}

type RBACRule struct {
	Namespace     string   `json:"namespace,omitempty" yaml:"namespace,omitempty"`
	APIGroups     []string `json:"apiGroups" yaml:"apiGroups"`
	Resources     []string `json:"resources" yaml:"resources"`
	ResourceNames []string `json:"resourceNames,omitempty" yaml:"resourceNames,omitempty"`
	Verbs         []string `json:"verbs" yaml:"verbs"`
	Justification string   `json:"justification,omitempty" yaml:"justification,omitempty"`
}

type APIOperation struct {
	Verb          string
	APIGroup      string
	Resource      string
	Namespace     string
	ResourceNames []string
	Source        string
}
