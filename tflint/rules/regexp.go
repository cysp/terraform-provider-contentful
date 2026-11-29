package rules

import (
	"errors"
	"regexp/syntax"
	"slices"
	"strings"
)

func (p position) regexp(key string) {
	if key == "regexp" && p.data == "" {
		p.report(advisory, "is shown as a placeholder in a CMA example. Use an object with a pattern")

		return
	}

	members := p.members("pattern", "flags")
	p.require(members, "pattern")

	if flags, ok := members["flags"]; ok && flags.data != nil {
		at := p.child("flags", flags)
		if text, ok := at.stringValue(); ok {
			seen := ""
			for _, flag := range text {
				if strings.ContainsRune(seen, flag) || !strings.ContainsRune("imsug", flag) {
					at.report(advisory, "uses repeated or undocumented flags. Contentful documents i, m, s, u and accepts g")

					break
				}

				seen += string(flag)
			}
		}
	}

	if pattern, ok := members["pattern"]; ok {
		at := p.child("pattern", pattern)
		if text, ok := at.stringValue(); ok {
			if reason := patternProblem(text); reason != "" {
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
