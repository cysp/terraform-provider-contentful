package rules

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Field applicability uses the surrounding Terraform field or item. Member
// names and argument shapes come from the provider's embedded JSON Schema.
func applicableFields(key string) string {
	switch key {
	case "in":
		return "Text Symbol Integer Number"
	case "size":
		return "Array Text Symbol RichText Object"
	case "range":
		return "Integer Number"
	case "dateRange":
		return "Date"
	case "regexp", "prohibitRegexp":
		return "Text Symbol"
	case "unique":
		return "Symbol Integer Number"
	case "linkContentType", "linkMimetypeGroup", "assetFileSize", "assetImageDimensions":
		return "Link"
	case "enabledMarks", "enabledNodeTypes", "nodes":
		return "RichText"
	default:
		return ""
	}
}

const knownFieldTypes = "Array Text Symbol RichText Object Integer Number Date Link ResourceLink Location Boolean"

func (p position) checkApplicability(key string, ctx owner) {
	if !slices.Contains(strings.Fields(knownFieldTypes), ctx.fieldType) {
		return
	}

	types := applicableFields(key)
	if types == "" {
		return
	}

	if !slices.Contains(strings.Fields(types), ctx.fieldType) {
		p.report("is documented for " + strings.ReplaceAll(types, " ", ", ") + " fields (this field is " + ctx.fieldType + ")")

		return
	}

	if types == "Link" && (ctx.linkType == "Entry" || ctx.linkType == "Asset") {
		target := "Asset"
		if key == "linkContentType" {
			target = "Entry"
		}

		if ctx.linkType != target {
			p.report("requires a Link to " + target + " (link_type is " + ctx.linkType + ")")
		}
	}
}

func (p position) checkValue(key string, ctx owner) {
	switch key {
	case "linkMimetypeGroup", "enabledMarks", "enabledNodeTypes":
		p.wireNames(key)
	case "assetImageDimensions":
		p.dimensions()
	case "range", "size", "assetFileSize":
		members := p.bounds(key == "size")
		if p.missingBounds(members) {
			p.report("requires a non-null min or max")
		}
	case "regexp", "prohibitRegexp":
		members, _ := p.data.(object)

		flags := members["flags"]
		if _, ok := flags.data.(string); ok {
			p.child("flags", flags).checkFlags()
		}
	case "dateRange":
		p.dateRange()
	case "nodes":
		if ctx.node == "" {
			p.nodes(ctx)
		}
	}
}

// The same Contentful names are used in serialized JSON and native Terraform.
func (p position) names(key string) []string {
	switch key {
	case "linkMimetypeGroup", "link_mimetype_group", "link_mimetype_group_scalar":
		return strings.Fields("attachment plaintext image audio video richtext presentation spreadsheet pdfdocument archive code markup message")
	case "enabledMarks", "enabled_marks":
		return strings.Fields("bold italic underline code superscript subscript strikethrough")
	case "enabledNodeTypes", "enabled_node_types":
		return propertyNames(property(p.wire, "nodes"))
	default:
		return nil
	}
}

func (p position) checkFlags() {
	switch text := p.data.(type) {
	case string:
		for _, flag := range text {
			if !strings.ContainsRune("gimsu", flag) {
				p.report("contains an unsupported regex flag: " + string(flag))

				return
			}
		}
	case bool, *big.Float:
		// Terraform converts native primitive values to strings.
		p.report("must contain only the supported regex flags g, i, m, s or u")
	}
}

func (p position) wireNames(key string) {
	names := p.names(key)
	if _, ok := p.data.(string); ok && key == "linkMimetypeGroup" {
		p.checkName(names)
	}

	items, _ := p.data.(array)
	for i, item := range items {
		// These are the wire types admitted by the shared choices schema.
		// Other types already have a structural diagnostic.
		switch item.data.(type) {
		case string, *big.Float, nil:
			p.index(i, item).checkName(names)
		}
	}
}

func (p position) checkName(names []string) {
	text, ok := p.data.(string)
	if !ok {
		switch p.data.(type) {
		case nil, *big.Float, bool:
			p.report("must be a supported name")
		}

		return
	}

	if slices.Contains(names, text) {
		return
	}

	msg := fmt.Sprintf("has unsupported value %q", text)
	if match := correction(text, names); match != "" {
		msg += fmt.Sprintf(". Did you mean %q?", match)
	}

	p.report(msg)
}

func (p position) missingBounds(members object) bool {
	return members != nil && !p.open && members["min"].data == nil && members["max"].data == nil
}

func (p position) dimensions() {
	members, _ := p.data.(object)

	missing := members != nil && !p.open
	for _, key := range []string{"width", "height"} {
		val, ok := members[key]
		if !ok {
			continue
		}

		axis := p.child(key, val)
		if !axis.missingBounds(axis.bounds(true)) {
			missing = false
		}
	}

	if missing {
		p.report("requires a non-null min or max in width or height")
	}
}

func (p position) bounds(whole bool) object {
	members, _ := p.data.(object)
	for _, key := range []string{"min", "max"} {
		child, ok := members[key]
		if !ok || child.data == nil {
			continue
		}

		member := p.child(key, child)

		num, ok := child.data.(*big.Float)
		if ok && whole && (num.Sign() < 0 || !num.IsInt()) {
			member.report("must be a nonnegative whole number")
		}
	}

	minimum, minOK := members["min"].data.(*big.Float)

	maximum, maxOK := members["max"].data.(*big.Float)
	if minOK && maxOK && minimum.Cmp(maximum) > 0 {
		p.report("has min greater than max")
	}

	return members
}

func (p position) dateRange() {
	members, _ := p.data.(object)
	if p.missingBounds(members) {
		p.report("requires a non-null min or max")
	}

	dates := map[string]time.Time{}

	for _, key := range []string{"min", "max"} {
		val := members[key]

		text, ok := val.data.(string)
		if !ok || text == "" {
			continue
		}

		member := p.child(key, val)

		date, valid := parseDate(text)
		switch {
		case valid:
			dates[key] = date
		case isoDay.MatchString(text):
			member.report("must be a valid date")
		}
	}

	if lower, minOK := dates["min"]; minOK {
		if upper, maxOK := dates["max"]; maxOK && lower.After(upper) {
			p.report("has min later than max")
		}
	}
}

var isoDay = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

func parseDate(text string) (time.Time, bool) {
	for _, layout := range []string{"2006", time.DateOnly, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04Z07:00", "2006-01-02T15:04"} {
		date, err := time.Parse(layout, text)
		if err == nil {
			return date, true
		}
	}

	return time.Time{}, false
}
