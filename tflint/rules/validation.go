package rules

import (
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
		p.report(invalid, "is documented for "+strings.ReplaceAll(types, " ", ", ")+" fields (this field is "+ctx.fieldType+")")

		return
	}

	if types == "Link" && (ctx.linkType == "Entry" || ctx.linkType == "Asset") {
		target := "Asset"
		if key == "linkContentType" {
			target = "Entry"
		}

		if ctx.linkType != target {
			p.report(invalid, "requires a Link to "+target+" (link_type is "+ctx.linkType+")")
		}
	}
}

func (p position) checkValue(key string, ctx owner) {
	switch key {
	case "in", "linkMimetypeGroup", "enabledMarks", "enabledNodeTypes":
		p.choices(key)
	case "assetImageDimensions":
		p.dimensions()
	case "range", "size", "assetFileSize":
		members := p.bounds(key == "size")
		if p.missingBounds(members) {
			p.report(invalid, "requires a non-null min or max")
		}
	case "regexp", "prohibitRegexp":
		p.regexp()
	case "dateRange":
		p.dateRange()
	case "nodes":
		if ctx.node == "" {
			p.nodes(ctx)
		}
	}
}

func (p position) choices(key string) {
	var vocabulary string

	switch key {
	case "linkMimetypeGroup":
		vocabulary = "attachment plaintext image audio video richtext presentation spreadsheet pdfdocument archive code markup message"
	case "enabledMarks":
		vocabulary = "bold italic underline code superscript subscript strikethrough"
	case "enabledNodeTypes":
		vocabulary = strings.Join(propertyNames(property(p.schema, "nodes")), " ")
	}

	names := strings.Fields(vocabulary)
	if text, ok := p.data.(string); ok && key == "linkMimetypeGroup" {
		p.suggest(text, names)
	}

	list, _ := p.data.(array)

	const maxEditorChoices = 50
	if key == "in" && len(list) > maxEditorChoices {
		p.report(advisory, "exceeds the editor limit of 50 predefined values")
	}

	for i, item := range list {
		if text, ok := item.data.(string); ok {
			p.index(i, item).suggest(text, names)
		}
	}
}

const resourceID = "[A-Za-z0-9_.-]{1,64}"

var validID = regexp.MustCompile("^" + resourceID + "$")

func (p position) contentTypeIDs() {
	list, _ := p.data.(array)
	if list != nil && len(list) == 0 {
		p.report(invalid, "must contain at least one content type ID")
	}

	for i, item := range list {
		member := p.index(i, item)
		if id, ok := item.data.(string); ok && !validID.MatchString(id) {
			member.report(advisory, "is outside the documented Contentful resource ID format")
		}
	}
}

// A dynamic key or unresolved endpoint can still supply a usable bound.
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
		p.report(invalid, "requires a non-null min or max in width or height")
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
			member.report(invalid, "must be a nonnegative whole number")
		}
	}

	minimum, minOK := members["min"].data.(*big.Float)

	maximum, maxOK := members["max"].data.(*big.Float)
	if minOK && maxOK && minimum.Cmp(maximum) > 0 {
		p.report(invalid, "has min greater than max")
	}

	return members
}

func (p position) dateRange() {
	members, _ := p.data.(object)
	if p.missingBounds(members) {
		p.report(invalid, "requires a non-null min or max")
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
			member.report(invalid, "must be a valid date")
		default:
			member.report(advisory, "is outside the documented ISO 8601 date and time formats")
		}
	}

	if lower, minOK := dates["min"]; minOK {
		if upper, maxOK := dates["max"]; maxOK && lower.After(upper) {
			p.report(invalid, "has min later than max")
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
