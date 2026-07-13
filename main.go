package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <analysis-result.yaml|json>\n", os.Args[0])
		os.Exit(1)
	}

	result, err := loadAnalysisResult(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading file: %v\n", err)
		os.Exit(1)
	}

	for i, opt := range result.Options {
		fmt.Printf("=== Option %d: %s ===\n\n", i+1, opt.Title)

		commands := extractAllCommands(opt)
		fmt.Printf("Commands (%d total):\n", len(commands))

		var allOps []APIOperation
		for _, cmd := range commands {
			ops, err := ParseCommand(cmd.command)
			if err != nil {
				fmt.Printf("  [%-10s] %-60s  ⚠ %v\n", cmd.source, truncate(cmd.command, 60), err)
				continue
			}
			allOps = append(allOps, ops...)
			for _, op := range ops {
				fmt.Printf("  [%-10s] %-60s  → %s %s/%s %v\n",
					cmd.source, truncate(cmd.command, 60),
					op.Verb, op.APIGroup, op.Resource, op.ResourceNames)
			}
		}

		fmt.Println()

		derived := GenerateRBAC(allOps)
		fmt.Println("Derived RBAC:")
		printRBACYAML(derived)

		fmt.Println("Existing RBAC:")
		printRBACYAML(opt.RBAC)

		fmt.Println("Diff:")
		fmt.Println(DiffRBAC(derived, opt.RBAC))
		fmt.Println()
	}
}

func loadAnalysisResult(path string) (*AnalysisResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var result AnalysisResult
	ext := filepath.Ext(path)
	if ext == ".json" {
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, fmt.Errorf("invalid JSON: %v", err)
		}
	} else {
		if err := yaml.Unmarshal(data, &result); err != nil {
			return nil, fmt.Errorf("invalid YAML: %v", err)
		}
	}
	if len(result.Options) == 0 {
		return nil, fmt.Errorf("no options found in analysis result")
	}
	return &result, nil
}

type commandEntry struct {
	command string
	source  string // e.g. "pre-check", "mutation", "rollback", "verify"
}

func extractAllCommands(opt RemediationOption) []commandEntry {
	var cmds []commandEntry

	for _, action := range opt.RemediationPlan.Actions {
		for _, c := range splitCompoundCommand(action.Command) {
			cmds = append(cmds, commandEntry{command: c, source: action.Type})
		}
	}

	for _, c := range splitCompoundCommand(opt.RemediationPlan.RollbackPlan.Command) {
		cmds = append(cmds, commandEntry{command: c, source: "rollback"})
	}

	for _, step := range opt.Verification.Steps {
		for _, c := range splitCompoundCommand(step.Command) {
			cmds = append(cmds, commandEntry{command: c, source: "verify"})
		}
	}

	return cmds
}

func splitCompoundCommand(cmd string) []string {
	parts := strings.Split(cmd, "&&")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func printRBACYAML(rbac RBACResult) {
	if len(rbac.NamespaceScoped) > 0 {
		fmt.Println("  namespaceScoped:")
		for _, rule := range rbac.NamespaceScoped {
			out, _ := yaml.Marshal(rule)
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				fmt.Printf("    %s\n", line)
			}
			fmt.Println("    ---")
		}
	}
	if len(rbac.ClusterScoped) > 0 {
		fmt.Println("  clusterScoped:")
		for _, rule := range rbac.ClusterScoped {
			out, _ := yaml.Marshal(rule)
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				fmt.Printf("    %s\n", line)
			}
			fmt.Println("    ---")
		}
	}
	fmt.Println()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
