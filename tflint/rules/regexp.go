package rules

import (
	"errors"
	"regexp/syntax"
	"slices"
	"strings"
)

func (p position) regexp() {
	members := p.members("pattern", "flags")
	p.require(members, "pattern")

	if flags, ok := members["flags"]; ok && flags.data != nil {
		member := p.child("flags", flags)
		if text, ok := member.stringValue(); ok {
			if idx := strings.IndexAny(text, "dqxy"); idx >= 0 {
				member.report(invalid, "contains an unsupported regex flag: "+text[idx:idx+1])
			}
		}
	}

	if pattern, ok := members["pattern"]; ok {
		at := p.child("pattern", pattern)
		if text, ok := at.stringValue(); ok {
			if text == "" {
				at.expect("a nonempty string")
			} else if reason := patternProblem(text); reason != "" {
				at.report(advisory, reason)
			}
		}
	}
}

// Only report parse failures with a documented counterpart in RE2JS.
// Go's parser cannot establish the validity of every RE2JS pattern.
func patternProblem(pattern string) string {
	tree, err := syntax.Parse(pattern, syntax.Perl)
	if err == nil {
		if nestedRepetition(tree) {
			return "contains a nested quantifier restricted by Contentful's RE2JS guidance"
		}

		return ""
	}

	var problem *syntax.Error
	if !errors.As(err, &problem) {
		return ""
	}

	//nolint:exhaustive // Other Go parser errors cannot establish a RE2JS incompatibility.
	switch problem.Code {
	case syntax.ErrMissingBracket, syntax.ErrMissingParen, syntax.ErrUnexpectedParen, syntax.ErrTrailingBackslash, syntax.ErrMissingRepeatArgument:
		return "has incomplete or unmatched regular expression syntax"
	case syntax.ErrInvalidCharRange:
		return "contains an invalid character range"
	case syntax.ErrInvalidRepeatSize:
		return "contains a repeat count outside Go RE2 syntax. Verify it with RE2JS"
	case syntax.ErrInvalidPerlOp:
		for _, prefix := range []string{"(?=", "(?!", "(?<=", "(?<!"} {
			if strings.HasPrefix(problem.Expr, prefix) {
				return "uses lookaround, which Contentful's RE2JS engine does not support"
			}
		}
	case syntax.ErrInvalidEscape:
		if len(problem.Expr) == 2 && problem.Expr[0] == '\\' && problem.Expr[1] >= '1' && problem.Expr[1] <= '9' {
			return "uses a backreference, which Contentful's RE2JS engine does not support"
		}
	}

	return ""
}

func nestedRepetition(pattern *syntax.Regexp) bool {
	if pattern.Op == syntax.OpPlus || pattern.Op == syntax.OpStar || pattern.Op == syntax.OpRepeat {
		child := pattern.Sub[0]
		for child.Op == syntax.OpCapture {
			child = child.Sub[0]
		}

		if child.Op == syntax.OpPlus || child.Op == syntax.OpStar || child.Op == syntax.OpRepeat {
			return true
		}
	}

	return slices.ContainsFunc(pattern.Sub, nestedRepetition)
}
