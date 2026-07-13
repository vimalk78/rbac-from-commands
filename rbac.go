package main

import (
	"fmt"
	"sort"
	"strings"
)

func GenerateRBAC(ops []APIOperation) RBACResult {
	type ruleKey struct {
		apiGroup  string
		resource  string
		namespace string
	}

	type ruleData struct {
		verbs         map[string]bool
		resourceNames map[string]bool
		hasWildcard   bool
		sources       map[string]bool
	}

	grouped := make(map[ruleKey]*ruleData)

	for _, op := range ops {
		key := ruleKey{
			apiGroup:  op.APIGroup,
			resource:  op.Resource,
			namespace: op.Namespace,
		}

		data, exists := grouped[key]
		if !exists {
			data = &ruleData{
				verbs:         make(map[string]bool),
				resourceNames: make(map[string]bool),
				sources:       make(map[string]bool),
			}
			grouped[key] = data
		}

		data.verbs[op.Verb] = true
		if op.Source != "" {
			data.sources[op.Source] = true
		}

		if len(op.ResourceNames) == 0 {
			data.hasWildcard = true
		} else {
			for _, n := range op.ResourceNames {
				data.resourceNames[n] = true
			}
		}
	}

	var nsRules []RBACRule
	var clusterRules []RBACRule

	for key, data := range grouped {
		verbs := sortedKeys(data.verbs)
		names := sortedKeys(data.resourceNames)

		// list/watch can't be restricted by resourceNames in K8s RBAC
		nameRestrictable := []string{}
		nameUnrestrictable := []string{}
		for _, v := range verbs {
			if v == "list" || v == "watch" {
				nameUnrestrictable = append(nameUnrestrictable, v)
			} else {
				nameRestrictable = append(nameRestrictable, v)
			}
		}

		hasNames := !data.hasWildcard && len(names) > 0

		justification := buildJustification(data.sources)

		if hasNames && len(nameUnrestrictable) > 0 && len(nameRestrictable) > 0 {
			rule1 := RBACRule{
				Namespace:     key.namespace,
				APIGroups:     []string{apiGroupDisplay(key.apiGroup)},
				Resources:     []string{key.resource},
				Verbs:         nameRestrictable,
				ResourceNames: names,
				Justification: justification,
			}
			rule2 := RBACRule{
				Namespace:     key.namespace,
				APIGroups:     []string{apiGroupDisplay(key.apiGroup)},
				Resources:     []string{key.resource},
				Verbs:         nameUnrestrictable,
				Justification: justification,
			}

			if key.namespace != "" {
				nsRules = append(nsRules, rule1, rule2)
			} else {
				clusterRules = append(clusterRules, rule1, rule2)
			}
		} else {
			rule := RBACRule{
				Namespace:     key.namespace,
				APIGroups:     []string{apiGroupDisplay(key.apiGroup)},
				Resources:     []string{key.resource},
				Verbs:         verbs,
				Justification: justification,
			}

			if hasNames && len(nameUnrestrictable) == 0 {
				rule.ResourceNames = names
			}

			if key.namespace != "" {
				nsRules = append(nsRules, rule)
			} else {
				clusterRules = append(clusterRules, rule)
			}
		}
	}

	sortRules(nsRules)
	sortRules(clusterRules)

	return RBACResult{
		NamespaceScoped: nsRules,
		ClusterScoped:   clusterRules,
	}
}

func DiffRBAC(derived, existing RBACResult) string {
	var buf strings.Builder

	derivedSet := rbacToSet(derived.NamespaceScoped)
	existingSet := rbacToSet(existing.NamespaceScoped)

	missing := diffSets(derivedSet, existingSet)
	extra := diffSets(existingSet, derivedSet)

	if len(missing) > 0 {
		buf.WriteString("  MISSING (commands need these but input RBAC does not grant them):\n")
		for _, m := range missing {
			buf.WriteString(fmt.Sprintf("    %s\n", m))
		}
	}
	if len(extra) > 0 {
		buf.WriteString("  OVER-GRANTED (input RBAC grants these but no command needs them):\n")
		for _, e := range extra {
			buf.WriteString(fmt.Sprintf("    %s\n", e))
		}
	}

	issues := checkResourceNameIssues(existing.NamespaceScoped)
	if len(issues) > 0 {
		buf.WriteString("  RBAC CONSTRAINT ISSUES:\n")
		for _, issue := range issues {
			buf.WriteString(fmt.Sprintf("    %s\n", issue))
		}
	}

	if buf.Len() == 0 {
		buf.WriteString("  No differences found.\n")
	}
	return buf.String()
}

func checkResourceNameIssues(rules []RBACRule) []string {
	var issues []string
	for _, rule := range rules {
		if len(rule.ResourceNames) == 0 {
			continue
		}
		for _, v := range rule.Verbs {
			if v == "list" || v == "watch" {
				issues = append(issues, fmt.Sprintf(
					"%s/%s: verb %q cannot be restricted by resourceNames %v — K8s RBAC ignores resourceNames for list/watch",
					strings.Join(rule.APIGroups, ","), strings.Join(rule.Resources, ","), v, rule.ResourceNames))
			}
		}
	}
	return issues
}

// rbacToSet converts rules into a set of "apiGroup/resource verb" strings for comparison
func rbacToSet(rules []RBACRule) map[string]bool {
	set := make(map[string]bool)
	for _, rule := range rules {
		for _, res := range rule.Resources {
			for _, verb := range rule.Verbs {
				key := fmt.Sprintf("%s/%s [%s]", strings.Join(rule.APIGroups, ","), res, verb)
				set[key] = true
			}
		}
	}
	return set
}

func diffSets(have, want map[string]bool) []string {
	var diff []string
	for k := range have {
		if !want[k] {
			diff = append(diff, k)
		}
	}
	sort.Strings(diff)
	return diff
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortRules(rules []RBACRule) {
	sort.Slice(rules, func(i, j int) bool {
		gi := strings.Join(rules[i].APIGroups, ",")
		gj := strings.Join(rules[j].APIGroups, ",")
		if gi != gj {
			return gi < gj
		}
		ri := strings.Join(rules[i].Resources, ",")
		rj := strings.Join(rules[j].Resources, ",")
		return ri < rj
	})
}

func apiGroupDisplay(g string) string {
	if g == "" {
		return ""
	}
	return g
}

func buildJustification(sources map[string]bool) string {
	cmds := sortedKeys(sources)
	if len(cmds) == 0 {
		return ""
	}
	// Deduplicate — same command may appear multiple times (e.g. in pre-check and post-check)
	seen := make(map[string]bool)
	var unique []string
	for _, c := range cmds {
		short := shortenCommand(c)
		if !seen[short] {
			seen[short] = true
			unique = append(unique, short)
		}
	}
	return "Required by: " + strings.Join(unique, "; ")
}

func shortenCommand(cmd string) string {
	// Strip kubectl/oc prefix for brevity
	cmd = strings.TrimSpace(cmd)
	for _, prefix := range []string{"kubectl ", "oc "} {
		if strings.HasPrefix(cmd, prefix) {
			cmd = cmd[len(prefix):]
			break
		}
	}
	if len(cmd) > 80 {
		return cmd[:77] + "..."
	}
	return cmd
}
