package rules

import (
	"fmt"
	"regexp"
)

const resourceID = "[A-Za-z0-9_.-]{1,64}"

var sourceCRN = regexp.MustCompile("^crn:contentful:::content:spaces/(" + resourceID + ")(/environments/(" + resourceID + "))?$")

func (p position) isResourceNode(name string) bool {
	definition := property(property(p.wire, "nodes"), name)

	return property(definition, "allowedResources") != nil
}

func (p position) nodes(ctx owner) {
	members, _ := p.data.(object)
	for name, val := range members {
		if property(property(p.wire, "nodes"), name) == nil {
			continue
		}

		member := p.child(name, val)

		ctx.node = name
		if p.isResourceNode(name) {
			member.resourceNode(ctx)
		} else {
			member.checkRuleList(ctx)
		}
	}
}

func (p position) resourceNode(ctx owner) {
	resource, _ := p.data.(object)
	if allowed, ok := resource["allowedResources"]; ok {
		space := ""
		if _, enabled := ctx.enabled[ctx.node]; enabled {
			space = ctx.space
		}

		p.child("allowedResources", allowed).allowedResources(space)
	}

	if rules, ok := resource["validations"]; ok {
		p.child("validations", rules).checkRuleList(ctx)
	}
}

func (p position) checkRuleList(ctx owner) {
	definition := property(property(p.wire, "nodes"), ctx.node)
	if p.isResourceNode(ctx.node) {
		definition = property(definition, "validations")
	}

	items, _ := p.data.(array)
	for i, item := range items {
		p.index(i, item).checkRule(ctx, itemSchema(definition))
	}
}

func (p position) allowedResources(space string) {
	list, _ := p.data.(array)
	if list == nil {
		return
	}

	seen := map[string]int{}

	for i, item := range list {
		member := p.index(i, item)

		key := member.contentfulSource(space)
		if key == "" {
			continue
		}

		if prev, ok := seen[key]; ok {
			member.report(fmt.Sprintf("duplicates the Contentful source at index %d", prev))
		} else {
			seen[key] = i
		}
	}
}

func (p position) contentfulSource(space string) string {
	members, _ := p.data.(object)
	if members["type"].data != "Contentful:Entry" {
		return ""
	}

	if val, ok := members["contentTypes"]; ok {
		ids, ok := val.data.(array)
		if ok && len(ids) == 0 {
			p.child("contentTypes", val).report("must contain at least one content type ID")
		}
	}

	source, ok := members["source"]
	if !ok {
		return ""
	}

	member := p.child("source", source)

	crn, ok := source.data.(string)
	if !ok {
		return ""
	}

	parts := sourceCRN.FindStringSubmatch(crn)
	if parts == nil {
		member.report("must be a Contentful space or environment CRN")

		return ""
	}

	if parts[1] == space {
		member.report("must identify a different space from space_id")
	}

	if parts[2] == "" {
		crn += "/environments/master"
	}

	return crn
}

// An unknown validation or dynamic map key could still configure this node.
func mayConfigureResource(item value, name string) bool {
	for _, key := range []string{"nodes", name} {
		members, known := item.data.(object)
		if !known || item.open {
			return true
		}

		child, present := members[key]
		if !present {
			return false
		}

		item = child
	}
	// Explicit resource-node objects are checked at their own location.
	return true
}

func (p position) enabledResources() map[string]position {
	enabledNodes := map[string]position{}

	list, _ := p.data.(array)
	for i, item := range list {
		members, _ := item.data.(object)
		enabled := members["enabledNodeTypes"]

		types, _ := enabled.data.(array)
		for j, node := range types {
			if name, ok := node.data.(string); ok && p.isResourceNode(name) {
				where := p.index(i, item).child("enabledNodeTypes", enabled).index(j, node)

				if _, exists := enabledNodes[name]; !exists {
					enabledNodes[name] = where
				}
			}
		}
	}

	return enabledNodes
}
