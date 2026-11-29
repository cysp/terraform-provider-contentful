package provider

import (
	"maps"
	"slices"
)

type resourceNodeDependencies struct {
	enabled      []validationMember
	configured   map[string]bool
	undetermined bool
}

func (nodes *resourceNodeDependencies) observe(object map[string]any, member validationMember) {
	if enabled, ok := object["enabledNodeTypes"].([]any); ok {
		list := member.child("enabledNodeTypes", enabled)
		for index, value := range enabled {
			if node, ok := value.(string); ok && isResourceNode(node) {
				nodes.enabled = append(nodes.enabled, list.element(index, node))
			}
		}
	}

	if value, ok := object["nodes"]; ok {
		if configured, ok := value.(map[string]any); ok {
			for node := range configured {
				nodes.configured[node] = true
			}
		} else {
			nodes.undetermined = true
		}
	}
}

func (nodes *resourceNodeDependencies) check() {
	if nodes.undetermined {
		return
	}

	for _, node := range nodes.enabled {
		name, _ := node.value.(string)
		if !nodes.configured[name] {
			node.problem("a matching nodes."+name+" configuration", "no matching node")
		}
	}
}

func isResourceNode(node string) bool {
	switch node {
	case "embedded-resource-block", "embedded-resource-inline", "resource-hyperlink":
		return true
	default:
		return false
	}
}

// The schema checks the node and descriptor shapes. Compare occurrence
// bounds and track repeated Contentful sources within each resource node.
func (member validationMember) nodes() {
	nodes, _ := member.value.(map[string]any)
	for _, node := range slices.Sorted(maps.Keys(nodes)) {
		child := member.child(node, nodes[node])
		if isResourceNode(node) {
			resource, _ := child.value.(map[string]any)
			child.child("allowedResources", resource["allowedResources"]).distinctSources()
			child = child.child("validations", resource["validations"])
		}

		rules, _ := child.value.([]any)
		for index, value := range rules {
			rule, _ := value.(map[string]any)
			child.element(index, rule).child("size", rule["size"]).numericBounds(true)
		}
	}
}

func (member validationMember) distinctSources() {
	sources := map[string]bool{}

	resources, _ := member.value.([]any)
	for index, item := range resources {
		resource, _ := item.(map[string]any)

		source, ok := resource["source"].(string)
		if !ok || resource["type"] != contentfulEntryAllowedResourceType {
			continue
		}

		if sources[source] {
			member.element(index, item).child("source", source).problem("a distinct source", "a repeated source")
		}

		sources[source] = true
	}
}
