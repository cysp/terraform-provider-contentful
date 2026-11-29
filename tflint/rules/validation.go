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
		if key == "size" || (key == "linkContentType" && slices.Contains(entryNodes, ctx.node)) {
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
		level := invalid
		if (ctx.fieldType == "Text" && (key == "unique" || key == "linkMimetypeGroup")) ||
			((ctx.fieldType == "Text" || ctx.fieldType == "Symbol") && key == "range") {
			level = advisory
		}

		p.report(level, "is documented for "+strings.ReplaceAll(types, " ", ", ")+" fields (this field is "+ctx.fieldType+")")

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
	case "unique":
		if _, ok := p.data.(bool); !ok {
			p.expect("a boolean")
		}
	case "in":
		p.predefined(ctx.fieldType)
	case "linkContentType":
		p.ids(false)
	case "linkMimetypeGroup":
		p.enum("attachment plaintext image audio video richtext presentation spreadsheet pdfdocument archive code markup")
	case "enabledMarks":
		p.enum("bold italic underline code superscript subscript strikethrough")
	case "enabledNodeTypes":
		p.enum("document paragraph text heading-1 heading-2 heading-3 heading-4 heading-5 heading-6 ordered-list unordered-list list-item hr quote blockquote table table-row table-cell table-header-cell embedded-entry-block embedded-entry-inline entry-hyperlink embedded-asset-block asset-hyperlink hyperlink embedded-resource-block embedded-resource-inline resource-hyperlink")
	case "assetImageDimensions":
		members := p.members("width", "height")
		for _, key := range []string{"width", "height"} {
			if val, ok := members[key]; ok {
				p.child(key, val).bounds(true, false)
			}
		}

		p.emptyShape(members, "width or height")
	case "range", "size", "assetFileSize":
		if key == "size" && p.data == "" {
			p.report(advisory, "is shown as a placeholder in a CMA example. Use an object with min or max")

			return
		}

		p.bounds(key != "range", key == "size")
	case "regexp", "prohibitRegexp":
		p.regexp(key)
	case "dateRange":
		p.dateRange()
	case "nodes":
		if ctx.node == "" {
			p.nodes(ctx)
		}
	}
}

func (p position) predefined(fieldType string) {
	list := p.list()

	const maxPredefinedValues = 50
	if len(list) > maxPredefinedValues {
		p.report(advisory, "exceeds the documented limit of 50 predefined values")
	}

	for i, item := range list {
		member := p.index(i, item)
		switch val := item.data.(type) {
		case unknown:
		case string:
			if fieldType == "Integer" || fieldType == "Number" {
				member.expect("a number for " + fieldType)
			}
		case *big.Float:
			if fieldType == "Text" || fieldType == "Symbol" {
				member.expect("a string for " + fieldType)
			}

			if fieldType == "Integer" && !val.IsInt() {
				member.expect("an integer")
			}
		default:
			member.expect("a string or number")
		}
	}
}

func (p position) enum(vocabulary string) {
	names := strings.Fields(vocabulary)

	for i, item := range p.list() {
		member := p.index(i, item)
		if name, ok := member.stringValue(); ok && !slices.Contains(names, name) {
			member.suggest(name, names)
		}
	}
}

const resourceID = "[A-Za-z0-9_.-]{1,64}"

var validID = regexp.MustCompile("^" + resourceID + "$")

func (p position) ids(requireOne bool) {
	list := p.list()
	if requireOne && list != nil && len(list) == 0 {
		p.report(invalid, "must contain at least one content type ID")
	}

	for i, item := range list {
		member := p.index(i, item)
		if id, ok := member.stringValue(); ok && !validID.MatchString(id) {
			member.report(invalid, "must contain a Contentful resource ID (1–64 letters, digits, dots, underscores or hyphens)")
		}
	}
}

func (p position) emptyShape(members object, expected string) {
	if members != nil && len(members) == 0 && !p.open {
		p.report(advisory, "is empty. Specify "+expected)
	}
}

func (p position) bounds(discrete, quotedSize bool) {
	members := p.members("min", "max")
	p.emptyShape(members, "min or max")

	for _, key := range []string{"min", "max"} {
		child, ok := members[key]
		if !ok || child.data == nil {
			continue
		}

		member := p.child(key, child)
		if num, ok := child.data.(*big.Float); ok {
			if discrete && (num.Sign() < 0 || !num.IsInt()) {
				member.report(advisory, "is outside the nonnegative whole-number units used for counts, bytes and dimensions")
			}

			continue
		}

		if text, ok := child.data.(string); ok && quotedSize {
			if num, ok := new(big.Float).SetString(text); ok && !num.IsInf() {
				member.report(advisory, "is quoted. The CMA field table specifies a number")

				continue
			}
		}

		member.expect("a number or null")
	}

	minimum, minOK := members["min"].data.(*big.Float)

	maximum, maxOK := members["max"].data.(*big.Float)
	if minOK && maxOK && minimum.Cmp(maximum) > 0 {
		p.report(invalid, "has min greater than max")
	}
}

func (p position) dateRange() {
	members := p.members("min", "max", "before", "after")
	p.emptyShape(members, "a date bound")

	dates := map[string]time.Time{}

	for _, key := range []string{"min", "max", "before", "after"} {
		val, ok := members[key]
		if !ok || val.data == nil {
			continue
		}

		member := p.child(key, val)
		if text, ok := member.stringValue(); ok {
			date, valid := parseDate(text)
			if valid {
				dates[key] = date
			} else {
				member.report(advisory, "is outside the documented ISO 8601 date and time formats")
			}
		}
	}

	if lower, minOK := dates["min"]; minOK {
		if upper, maxOK := dates["max"]; maxOK && lower.After(upper) {
			p.report(invalid, "has min later than max")
		}
	}

	after, hasAfter := dates["after"]

	before, hasBefore := dates["before"]
	if hasAfter && hasBefore && after.After(before) {
		p.report(advisory, "has after later than before in migration dateRange bounds")
	}
}

func parseDate(text string) (time.Time, bool) {
	for _, layout := range []string{time.DateOnly, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04Z07:00", "2006-01-02T15:04"} {
		date, err := time.Parse(layout, text)
		if err == nil {
			return date, true
		}
	}

	return time.Time{}, false
}
