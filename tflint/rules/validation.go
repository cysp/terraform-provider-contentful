package rules

import (
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"
)

// CONTRACT.md records the wire references and exceptions for these contexts.
//
//nolint:gochecknoglobals // Read-only Contentful rule vocabulary.
var fieldTypes = map[string]string{
	"in":                   "Text Symbol Integer Number",
	"size":                 "Array Text Symbol RichText Object",
	"range":                "Integer Number",
	"dateRange":            "Date",
	"regexp":               "Text Symbol",
	"prohibitRegexp":       "Text Symbol",
	"unique":               "Symbol Integer Number",
	"linkContentType":      "Link",
	"relationshipType":     "Link",
	"linkMimetypeGroup":    "Link",
	"assetFileSize":        "Link",
	"assetImageDimensions": "Link",
	"enabledMarks":         "RichText",
	"enabledNodeTypes":     "RichText",
	"nodes":                "RichText",
}

const knownFieldTypes = "Array Text Symbol RichText Object Integer Number Date Link ResourceLink Location Boolean"

func (p position) checkApplicability(key string, ctx owner) {
	if ctx.node != "" {
		if key == "size" || key == "linkContentType" || !slices.Contains(validationNodes, ctx.node) {
			return
		}

		p.report(invalid, "does not apply to the Rich Text node "+ctx.node)

		return
	}

	if !slices.Contains(strings.Fields(knownFieldTypes), ctx.fieldType) {
		return
	}

	types := fieldTypes[key]
	if !slices.Contains(strings.Fields(types), ctx.fieldType) {
		p.report(invalid, "is documented for "+strings.ReplaceAll(types, " ", ", ")+" fields (this field is "+ctx.fieldType+")")

		return
	}

	if types == "Link" && (ctx.linkType == "Entry" || ctx.linkType == "Asset") {
		target := "Asset"
		if key == "linkContentType" || key == "relationshipType" {
			target = "Entry"
		}

		if ctx.linkType != target {
			p.report(invalid, "requires a Link to "+target+" (link_type is "+ctx.linkType+")")
		}
	}
}

func (p position) checkValue(key string, ctx owner) {
	switch key {
	case "unique":
		if _, ok := p.data.(bool); !ok {
			p.expect("a boolean")
		}
	case "relationshipType":
		p.report(advisory, "is a legacy Compose validation requiring the assembly-types request header")
	case "in", "linkContentType", "linkMimetypeGroup", "enabledMarks", "enabledNodeTypes":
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
		vocabulary = "document paragraph text heading-1 heading-2 heading-3 heading-4 heading-5 heading-6 ordered-list unordered-list list-item hr quote blockquote table table-row table-cell table-header-cell embedded-entry-block embedded-entry-inline entry-hyperlink embedded-asset-block asset-hyperlink hyperlink embedded-resource-block embedded-resource-inline resource-hyperlink"
	}

	names := strings.Fields(vocabulary)

	scalar := key == "linkContentType" || key == "linkMimetypeGroup"
	if name, ok := p.data.(string); ok && scalar {
		p.suggest(name, names)

		return
	}

	list, ok := p.data.(array)
	if !ok {
		if scalar {
			p.expect("a string or an array")
		} else {
			p.expect("an array")
		}

		return
	}

	if len(list) == 0 && (scalar || key == "in") {
		p.report(invalid, "must contain at least one value")
	}

	const maxEditorChoices = 50
	if key == "in" && len(list) > maxEditorChoices {
		p.report(advisory, "exceeds the editor limit of 50 predefined values")
	}

	for i, item := range list {
		member := p.index(i, item)
		if key == "linkContentType" {
			member.stringValue()

			continue
		}

		switch val := item.data.(type) {
		case string:
			member.suggest(val, names)
		case *big.Float, nil, unknown:
		default:
			member.expect("a string, number or null")
		}
	}
}

const resourceID = "[A-Za-z0-9_.-]{1,64}"

var validID = regexp.MustCompile("^" + resourceID + "$")

func (p position) contentTypeIDs() {
	list := p.list()
	if list != nil && len(list) == 0 {
		p.report(invalid, "must contain at least one content type ID")
	}

	for i, item := range list {
		member := p.index(i, item)
		if id, ok := member.stringValue(); ok && !validID.MatchString(id) {
			member.report(advisory, "is outside the documented Contentful resource ID format")
		}
	}
}

// Only infer a missing endpoint from a closed object with recognized keys.
func (p position) missingBounds(members object, ignored ...string) bool {
	if members == nil || p.open {
		return false
	}

	for key, val := range members {
		if slices.Contains(ignored, key) {
			continue
		}

		if (key != "min" && key != "max") || val.data != nil {
			return false
		}
	}

	return true
}

func (p position) dimensions() {
	members := p.members("width", "height")

	missing := members != nil && !p.open
	for key, val := range members {
		if key != "width" && key != "height" {
			missing = false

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
	members := p.members("min", "max")
	for _, key := range []string{"min", "max"} {
		child, ok := members[key]
		if !ok || child.data == nil {
			continue
		}

		member := p.child(key, child)

		num, ok := child.data.(*big.Float)
		if !ok {
			member.expect("a number or null")
		} else if whole && (num.Sign() < 0 || !num.IsInt()) {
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
	members := p.members("min", "max", "before", "after")
	if p.missingBounds(members, "before", "after") {
		p.report(invalid, "requires a non-null min or max")
	}

	dates := map[string]time.Time{}

	for _, key := range []string{"min", "max"} {
		val, ok := members[key]
		if !ok || val.data == nil {
			continue
		}

		member := p.child(key, val)
		switch text := val.data.(type) {
		case *big.Float, unknown:
		case string:
			date, valid := parseDate(text)
			switch {
			case valid:
				dates[key] = date
			case text == "" || isoDay.MatchString(text):
				member.report(invalid, "must be a valid date")
			default:
				member.report(advisory, "is outside the documented ISO 8601 date and time formats")
			}
		default:
			member.expect("a date string, number or null")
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
