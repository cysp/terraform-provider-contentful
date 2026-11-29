package rules

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var (
	//nolint:gochecknoglobals // Wire names shared by node and applicability checks.
	entryNodes = []string{"embedded-entry-block", "embedded-entry-inline", "entry-hyperlink"}
	//nolint:gochecknoglobals // Wire names shared by node and applicability checks.
	resourceNodes = []string{"embedded-resource-block", "embedded-resource-inline", "resource-hyperlink"}
	sourceCRN     = regexp.MustCompile("^crn:contentful:::content:spaces/(" + resourceID + ")(/environments/(" + resourceID + "))?$")
	externalType  = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9]*:[A-Za-z0-9]+$")
)

func (p position) nodes(ctx owner) {
	names := slices.Concat(entryNodes, resourceNodes, []string{"embedded-asset-block", "asset-hyperlink", "hyperlink"})

	members := p.members(names...)
	for _, name := range names {
		val, ok := members[name]
		if !ok {
			continue
		}

		member := p.child(name, val)

		ctx.node = name
		if slices.Contains(resourceNodes, name) {
			resource := member.members("validations", "allowedResources")
			if allowed, ok := resource["allowedResources"]; ok {
				member.child("allowedResources", allowed).allowedResources(ctx.space)
			}

			_, hasValidations := resource["validations"]
			if _, present := resource["allowedResources"]; !present && resource != nil && !val.open && (len(resource) == 0 || (len(resource) == 1 && hasValidations)) {
				member.report(advisory, "has no allowedResources. The Management SDK specifies it for resource nodes")
			}

			if rules, ok := resource["validations"]; ok {
				member.child("validations", rules).checkRuleList(ctx)
			}
		} else {
			member.checkRuleList(ctx)
		}
	}
}

func (p position) checkRuleList(ctx owner) {
	for i, item := range p.list() {
		p.index(i, item).checkRule(ctx)
	}
}

func (p position) allowedResources(space string) {
	list := p.list()
	if list == nil {
		return
	}

	if len(list) == 0 || len(list) > 20 {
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
	members := p.members("type", "source", "contentTypes")
	p.require(members, "type")

	t, ok := members["type"]
	if !ok {
		return "", invalid
	}

	member := p.child("type", t)
	if _, isList := t.data.(array); isList {
		member.report(advisory, "is shown as an array in an external-reference example. SDKs use a provider-qualified string")

		return "", advisory
	}

	name, ok := member.stringValue()
	if !ok {
		return "", invalid
	}

	if name != "Contentful:Entry" {
		if !externalType.MatchString(name) {
			member.report(advisory, "does not match the migration format Provider:ResourceType")
		}
		// New Contentful resource kinds may define different members.
		if strings.HasPrefix(name, "Contentful:") {
			member.suggest(name, []string{"Contentful:Entry"})

			return "", advisory
		}

		for _, key := range []string{"source", "contentTypes"} {
			if v, ok := members[key]; ok {
				p.child(key, v).report(advisory, "is only defined for Contentful:Entry by the SDKs")
			}
		}

		return name, advisory
	}

	p.require(members, "source")
	p.require(members, "contentTypes")

	if val, ok := members["contentTypes"]; ok {
		p.child("contentTypes", val).ids(true)
	}

	source, ok := members["source"]
	if !ok {
		return "", invalid
	}

	member = p.child("source", source)

	crn, ok := member.stringValue()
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

// An unknown validation or dynamic map key could still supply the block.
func mayConfigureResourceBlock(item value) bool {
	for _, key := range []string{"nodes", "embedded-resource-block"} {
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

func (p position) enabledResourceBlock() *position {
	list, _ := p.data.(array)
	for i, item := range list {
		members, _ := item.data.(object)
		enabled := members["enabledNodeTypes"]

		types, _ := enabled.data.(array)
		for j, node := range types {
			if node.data == "embedded-resource-block" {
				where := p.index(i, item).child("enabledNodeTypes", enabled).index(j, node)

				return &where
			}
		}
	}

	return nil
}
