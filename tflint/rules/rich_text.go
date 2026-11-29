package rules

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	sourceCRN    = regexp.MustCompile("^crn:contentful:::content:spaces/(" + resourceID + ")(/environments/(" + resourceID + "))?$")
	externalType = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9]*:[A-Za-z0-9]+$")
)

func (p position) isResourceNode(name string) bool {
	definition := property(property(p.schema, "nodes"), name)

	return property(definition, "allowedResources") != nil
}

func (p position) nodes(ctx owner) {
	members, _ := p.data.(object)
	for name, val := range members {
		if property(property(p.schema, "nodes"), name) == nil {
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
	definition := property(property(p.schema, "nodes"), ctx.node)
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

	const maxSources = 20
	if len(list) > maxSources {
		p.report(advisory, "is outside the documented range of 1 to 20 allowed resources")
	}

	seen := map[string]int{}

	for i, item := range list {
		member := p.index(i, item)

		key, level := member.allowedResource(space)
		if key == "" {
			continue
		}

		if prev, ok := seen[key]; ok {
			member.report(level, fmt.Sprintf("duplicates the source or external type at index %d", prev))
		} else {
			seen[key] = i
		}
	}
}

func (p position) allowedResource(space string) (string, class) {
	members, _ := p.data.(object)
	t := members["type"]

	name, ok := t.data.(string)
	if !ok {
		return "", invalid
	}

	member := p.child("type", t)

	if name != "Contentful:Entry" {
		if !externalType.MatchString(name) {
			member.report(advisory, "does not match the migration format Provider:ResourceType")
		}
		// New Contentful resource kinds may define different members.
		if strings.HasPrefix(name, "Contentful:") {
			member.suggest(name, []string{"Contentful:Entry"})

			return "", advisory
		}

		return name, advisory
	}

	if val, ok := members["contentTypes"]; ok {
		p.child("contentTypes", val).contentTypeIDs()
	}

	source, ok := members["source"]
	if !ok {
		return "", invalid
	}

	member = p.child("source", source)

	crn, ok := source.data.(string)
	if !ok {
		return "", invalid
	}

	parts := sourceCRN.FindStringSubmatch(crn)
	if parts == nil {
		member.report(invalid, "must be a Contentful space or environment CRN")

		return "", invalid
	}

	if parts[1] == space {
		member.report(invalid, "must identify a different space from space_id")
	}

	if parts[2] == "" {
		crn += "/environments/master"
	}

	return crn, invalid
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
