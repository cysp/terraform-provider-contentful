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

func (nodes *resourceNodeDependencies) observe(object map[string]any, names []string, member validationMember) {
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

	// A future selector may configure a node. An additive member on a
	// known rule does not obscure a missing companion configuration.
	for _, name := range names {
		if applicableFieldTypes(name) != nil {
			return
		}
	}

	nodes.undetermined = true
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

func (member validationMember) nodes() {
	object := member.object()
	for _, node := range slices.Sorted(maps.Keys(object)) {
		child := member.child(node, object[node])
		if isResourceNode(node) {
			child.resourceNode(node)

			continue
		}

		switch node {
		case "embedded-entry-block", "embedded-entry-inline", "entry-hyperlink", "embedded-asset-block", "asset-hyperlink", "paragraph", "hyperlink":
			child.nodeValidations(node)
		default:
			// An unfamiliar node may introduce its own envelope. Inspect
			// recognizable child rules when it uses the ordinary list form.
			child.futureNode()
		}
	}
}

func (member validationMember) futureNode() {
	values, _ := member.value.([]any)
	for index, value := range values {
		object, _ := value.(map[string]any)
		item := member.element(index, value)

		for _, name := range slices.Sorted(maps.Keys(object)) {
			if name != "message" {
				(validationTarget{}).checkRule(name, item.child(name, object[name]))
			}
		}
	}
}

func (member validationMember) nodeValidations(node string) {
	member.each(func(item validationMember) {
		object := item.object()
		if object == nil {
			return
		}

		for _, name := range item.ruleNames(object) {
			child := item.child(name, object[name])
			switch name {
			case "size":
				child.numericBounds(true)
			case "linkContentType":
				child.linkChoices("string")
			case "allowedResources":
				child.problem("the allowedResources property of a cross-space resource node", "a validation on "+node)
			default:
				if applicableFieldTypes(name) != nil {
					child.problem("a field validation", "a validation on "+node)
				}
			}
		}
	})
}

func (member validationMember) resourceNode(node string) {
	object := member.object()
	if value, ok := object["validations"]; ok {
		member.child("validations", value).nodeValidations(node)
	}

	if object == nil {
		return
	}

	resources := member.child("allowedResources", object["allowedResources"])
	if value, ok := object["allowedResources"]; ok {
		if array, ok := value.([]any); ok && len(array) == 0 {
			resources.problem("at least one allowed resource", "an empty array")
		}

		sources := map[string]bool{}

		resources.each(func(item validationMember) { item.allowedResource(sources) })
	} else if !hasOtherMembers(object, "validations") {
		resources.problem("an array of allowed resources", "missing member")
	}
}

func (member validationMember) allowedResource(sources map[string]bool) {
	resource := member.object()
	if resource == nil {
		return
	}

	member.required(resource, "type", "string")

	if resource["type"] != contentfulEntryAllowedResourceType {
		return
	}

	member.required(resource, "source", "string")

	if source, ok := resource["source"].(string); ok {
		if sources[source] {
			member.child("source", source).problem("a distinct source", "a repeated source")
		}

		sources[source] = true
	}

	if types, ok := resource["contentTypes"]; ok {
		member.child("contentTypes", types).arrayOf("string")
	} else {
		member.child("contentTypes", nil).problem("array", "missing member")
	}
}
