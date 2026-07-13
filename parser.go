package main

import (
	"fmt"
	"strings"
)

func ParseCommand(cmd string) ([]APIOperation, error) {
	tokens := tokenize(cmd)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	// Skip kubectl/oc prefix; ignore non-kubectl commands (echo, etc.)
	if tokens[0] == "kubectl" || tokens[0] == "oc" {
		tokens = tokens[1:]
	} else {
		return nil, fmt.Errorf("not a kubectl/oc command: %s", tokens[0])
	}
	if len(tokens) == 0 {
		return nil, fmt.Errorf("no subcommand after kubectl/oc")
	}

	ns := extractFlag(tokens, "-n", "--namespace")

	switch tokens[0] {
	case "get":
		return parseGet(tokens[1:], ns, cmd)
	case "patch":
		return parsePatch(tokens[1:], ns, cmd)
	case "delete":
		return parseDelete(tokens[1:], ns, cmd)
	case "logs", "log":
		return parseLogs(tokens[1:], ns, cmd)
	case "rollout":
		return parseRollout(tokens[1:], ns, cmd)
	case "scale":
		return parseScale(tokens[1:], ns, cmd)
	case "exec":
		return parseExec(tokens[1:], ns, cmd)
	case "describe":
		return parseDescribe(tokens[1:], ns, cmd)
	case "apply":
		return parseApply(tokens[1:], ns, cmd)
	case "create":
		return parseCreate(tokens[1:], ns, cmd)
	case "edit":
		return parseEdit(tokens[1:], ns, cmd)
	case "label", "annotate":
		return parseLabelAnnotate(tokens[1:], ns, cmd)
	case "top":
		return parseTop(tokens[1:], ns, cmd)
	default:
		return nil, fmt.Errorf("unsupported subcommand: %s", tokens[0])
	}
}

func parseGet(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) == 0 {
		return nil, fmt.Errorf("get: no resource specified")
	}

	resName := args[0]
	info, ok := resolveResource(resName)
	if !ok {
		return nil, fmt.Errorf("get: unknown resource %q", resName)
	}

	names := extractResourceNames(args[1:])
	hasLabel := hasFlag(tokenize(src), "-l", "--selector")

	if len(names) == 0 || hasLabel {
		return []APIOperation{{
			Verb:      "list",
			APIGroup:  info.APIGroup,
			Resource:  info.Plural,
			Namespace: ns,
			Source:    src,
		}}, nil
	}

	return []APIOperation{{
		Verb:          "get",
		APIGroup:      info.APIGroup,
		Resource:      info.Plural,
		Namespace:     ns,
		ResourceNames: names,
		Source:        src,
	}}, nil
}

func parsePatch(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) < 2 {
		return nil, fmt.Errorf("patch: need resource and name")
	}

	info, ok := resolveResource(args[0])
	if !ok {
		return nil, fmt.Errorf("patch: unknown resource %q", args[0])
	}

	return []APIOperation{{
		Verb:          "patch",
		APIGroup:      info.APIGroup,
		Resource:      info.Plural,
		Namespace:     ns,
		ResourceNames: []string{args[1]},
		Source:        src,
	}}, nil
}

func parseDelete(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) < 2 {
		return nil, fmt.Errorf("delete: need resource and name")
	}

	info, ok := resolveResource(args[0])
	if !ok {
		return nil, fmt.Errorf("delete: unknown resource %q", args[0])
	}

	names := extractResourceNames(args[1:])

	return []APIOperation{{
		Verb:          "delete",
		APIGroup:      info.APIGroup,
		Resource:      info.Plural,
		Namespace:     ns,
		ResourceNames: names,
		Source:        src,
	}}, nil
}

func parseLogs(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) == 0 {
		return nil, fmt.Errorf("logs: no target specified")
	}

	target := args[0]

	// kubectl logs deploy/X or kubectl logs deployment/X
	if strings.Contains(target, "/") {
		parts := strings.SplitN(target, "/", 2)
		resType := parts[0]
		// Verify it's a known parent resource (deploy, sts, ds, rs, job)
		if _, ok := resolveResource(resType); ok {
			return []APIOperation{
				{Verb: "list", APIGroup: "", Resource: "pods", Namespace: ns, Source: src},
				{Verb: "get", APIGroup: "", Resource: "pods/log", Namespace: ns, Source: src},
			}, nil
		}
	}

	// kubectl logs <pod-name>
	return []APIOperation{
		{Verb: "get", APIGroup: "", Resource: "pods/log", Namespace: ns, Source: src},
	}, nil
}

func parseRollout(args []string, ns, src string) ([]APIOperation, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("rollout: no subcommand")
	}

	subCmd := args[0]
	args = stripFlags(args[1:])
	if len(args) == 0 {
		return nil, fmt.Errorf("rollout %s: no resource specified", subCmd)
	}

	resType, resName := parseResourceSlash(args[0])
	info, ok := resolveResource(resType)
	if !ok {
		return nil, fmt.Errorf("rollout: unknown resource %q", resType)
	}

	switch subCmd {
	case "status":
		ops := []APIOperation{
			{Verb: "get", APIGroup: info.APIGroup, Resource: info.Plural, Namespace: ns, ResourceNames: nameSlice(resName), Source: src},
			{Verb: "watch", APIGroup: info.APIGroup, Resource: info.Plural, Namespace: ns, Source: src},
		}
		if info.Plural == "deployments" {
			ops = append(ops,
				APIOperation{Verb: "list", APIGroup: "apps", Resource: "replicasets", Namespace: ns, Source: src},
				APIOperation{Verb: "watch", APIGroup: "apps", Resource: "replicasets", Namespace: ns, Source: src},
			)
		}
		return ops, nil

	case "undo":
		ops := []APIOperation{
			{Verb: "patch", APIGroup: info.APIGroup, Resource: info.Plural, Namespace: ns, ResourceNames: nameSlice(resName), Source: src},
		}
		if info.Plural == "deployments" {
			ops = append(ops,
				APIOperation{Verb: "get", APIGroup: "apps", Resource: "replicasets", Namespace: ns, Source: src},
				APIOperation{Verb: "list", APIGroup: "apps", Resource: "replicasets", Namespace: ns, Source: src},
			)
		}
		return ops, nil

	case "restart":
		return []APIOperation{{
			Verb:          "patch",
			APIGroup:      info.APIGroup,
			Resource:      info.Plural,
			Namespace:     ns,
			ResourceNames: nameSlice(resName),
			Source:        src,
		}}, nil

	case "history":
		ops := []APIOperation{
			{Verb: "get", APIGroup: info.APIGroup, Resource: info.Plural, Namespace: ns, ResourceNames: nameSlice(resName), Source: src},
		}
		if info.Plural == "deployments" {
			ops = append(ops,
				APIOperation{Verb: "list", APIGroup: "apps", Resource: "replicasets", Namespace: ns, Source: src},
			)
		}
		return ops, nil

	default:
		return nil, fmt.Errorf("rollout: unsupported subcommand %q", subCmd)
	}
}

func parseScale(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) < 2 {
		return nil, fmt.Errorf("scale: need resource and name")
	}

	info, ok := resolveResource(args[0])
	if !ok {
		return nil, fmt.Errorf("scale: unknown resource %q", args[0])
	}

	return []APIOperation{
		{Verb: "get", APIGroup: info.APIGroup, Resource: info.Plural + "/scale", Namespace: ns, ResourceNames: []string{args[1]}, Source: src},
		{Verb: "update", APIGroup: info.APIGroup, Resource: info.Plural + "/scale", Namespace: ns, ResourceNames: []string{args[1]}, Source: src},
	}, nil
}

func parseExec(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) == 0 {
		return nil, fmt.Errorf("exec: no pod specified")
	}

	podName := args[0]
	return []APIOperation{
		{Verb: "get", APIGroup: "", Resource: "pods", Namespace: ns, ResourceNames: []string{podName}, Source: src},
		{Verb: "create", APIGroup: "", Resource: "pods/exec", Namespace: ns, ResourceNames: []string{podName}, Source: src},
	}, nil
}

func parseDescribe(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) == 0 {
		return nil, fmt.Errorf("describe: no resource specified")
	}

	resName := args[0]
	// describe can take type/name format
	if strings.Contains(resName, "/") {
		resType, name := parseResourceSlash(resName)
		info, ok := resolveResource(resType)
		if !ok {
			return nil, fmt.Errorf("describe: unknown resource %q", resType)
		}
		return []APIOperation{{
			Verb:          "get",
			APIGroup:      info.APIGroup,
			Resource:      info.Plural,
			Namespace:     ns,
			ResourceNames: nameSlice(name),
			Source:        src,
		}}, nil
	}

	info, ok := resolveResource(resName)
	if !ok {
		return nil, fmt.Errorf("describe: unknown resource %q", resName)
	}

	names := extractResourceNames(args[1:])
	return []APIOperation{{
		Verb:          "get",
		APIGroup:      info.APIGroup,
		Resource:      info.Plural,
		Namespace:     ns,
		ResourceNames: names,
		Source:        src,
	}}, nil
}

func parseApply(args []string, ns, src string) ([]APIOperation, error) {
	// apply -f needs create+patch on unknown resources — can't determine statically
	return nil, fmt.Errorf("apply: cannot determine RBAC statically (depends on file contents)")
}

func parseCreate(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) == 0 {
		return nil, fmt.Errorf("create: no resource specified")
	}

	info, ok := resolveResource(args[0])
	if !ok {
		return nil, fmt.Errorf("create: unknown resource %q", args[0])
	}

	return []APIOperation{{
		Verb:      "create",
		APIGroup:  info.APIGroup,
		Resource:  info.Plural,
		Namespace: ns,
		Source:    src,
	}}, nil
}

func parseEdit(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) < 2 {
		return nil, fmt.Errorf("edit: need resource and name")
	}

	info, ok := resolveResource(args[0])
	if !ok {
		return nil, fmt.Errorf("edit: unknown resource %q", args[0])
	}

	return []APIOperation{
		{Verb: "get", APIGroup: info.APIGroup, Resource: info.Plural, Namespace: ns, ResourceNames: []string{args[1]}, Source: src},
		{Verb: "patch", APIGroup: info.APIGroup, Resource: info.Plural, Namespace: ns, ResourceNames: []string{args[1]}, Source: src},
	}, nil
}

func parseLabelAnnotate(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) < 2 {
		return nil, fmt.Errorf("label/annotate: need resource and name")
	}

	info, ok := resolveResource(args[0])
	if !ok {
		return nil, fmt.Errorf("label/annotate: unknown resource %q", args[0])
	}

	return []APIOperation{{
		Verb:          "patch",
		APIGroup:      info.APIGroup,
		Resource:      info.Plural,
		Namespace:     ns,
		ResourceNames: []string{args[1]},
		Source:        src,
	}}, nil
}

func parseTop(args []string, ns, src string) ([]APIOperation, error) {
	args = stripFlags(args)
	if len(args) == 0 {
		return nil, fmt.Errorf("top: no resource specified")
	}

	switch args[0] {
	case "pods", "pod":
		return []APIOperation{
			{Verb: "list", APIGroup: "metrics.k8s.io", Resource: "pods", Namespace: ns, Source: src},
		}, nil
	case "nodes", "node":
		return []APIOperation{
			{Verb: "list", APIGroup: "metrics.k8s.io", Resource: "nodes", Source: src},
		}, nil
	default:
		return nil, fmt.Errorf("top: unknown resource %q", args[0])
	}
}

// --- helpers ---

func tokenize(cmd string) []string {
	var tokens []string
	var current strings.Builder
	inQuote := rune(0)
	escaped := false

	for _, r := range cmd {
		if escaped {
			current.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if inQuote != 0 {
			if r == inQuote {
				inQuote = 0
			} else {
				current.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			inQuote = r
			continue
		}
		if r == ' ' || r == '\t' {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			continue
		}
		current.WriteRune(r)
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

func extractFlag(tokens []string, flags ...string) string {
	for i, t := range tokens {
		for _, f := range flags {
			if t == f && i+1 < len(tokens) {
				return tokens[i+1]
			}
			if strings.HasPrefix(t, f+"=") {
				return strings.TrimPrefix(t, f+"=")
			}
		}
	}
	return ""
}

func hasFlag(tokens []string, flags ...string) bool {
	for _, t := range tokens {
		for _, f := range flags {
			if t == f || strings.HasPrefix(t, f+"=") {
				return true
			}
		}
	}
	return false
}

// stripFlags removes flag arguments (anything starting with - and its value).
func stripFlags(args []string) []string {
	var out []string
	skip := false
	for _, a := range args {
		if skip {
			skip = false
			continue
		}
		if strings.HasPrefix(a, "-") {
			// Flags that take a value
			if a == "-n" || a == "--namespace" || a == "-l" || a == "--selector" ||
				a == "-c" || a == "--container" || a == "-o" || a == "--output" ||
				a == "--type" || a == "-p" || a == "--timeout" || a == "--tail" ||
				a == "--replicas" || a == "-f" || a == "--filename" ||
				a == "--field-selector" || a == "--sort-by" {
				skip = true
			}
			continue
		}
		// Skip -- and everything after it (for exec)
		if a == "--" {
			break
		}
		out = append(out, a)
	}
	return out
}

func extractResourceNames(args []string) []string {
	var names []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			names = append(names, a)
		}
	}
	return names
}

func parseResourceSlash(s string) (string, string) {
	if idx := strings.Index(s, "/"); idx >= 0 {
		return s[:idx], s[idx+1:]
	}
	return s, ""
}

func nameSlice(name string) []string {
	if name == "" {
		return nil
	}
	return []string{name}
}
