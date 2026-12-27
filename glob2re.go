package main

import "strings"

type Glob2RegexOption struct {
	startsWith bool // starts with a pattern
	endsWith   bool // ends with a pattern
	reluctant  bool // for reluctant quantifier
	backward   bool // match backward
}

type glob2RegexTranslator struct {
	runes  []rune
	length int
	index  int
	option Glob2RegexOption
}

// globCharClassLen recognizes the [:name:] element of a bracket expression.
// Only pass names understood by both Bash and PCRE through to the regex.
func globCharClassLen(runes []rune) int {
	if len(runes) < 2 || runes[1] != ':' {
		return 0
	}
	i := 2
	for i < len(runes) && runes[i] >= 'a' && runes[i] <= 'z' {
		i++
	}
	if i+1 < len(runes) && runes[i] == ':' && runes[i+1] == ']' {
		switch string(runes[2:i]) {
		case "alnum", "alpha", "ascii", "blank", "cntrl", "digit", "graph",
			"lower", "print", "punct", "space", "upper", "word", "xdigit":
			return i + 2
		}
	}
	return 0
}

func (g *glob2RegexTranslator) translateCharSet() string {
	sb := strings.Builder{}
	sb.WriteRune('[')
	start := g.index + 1
	if start < g.length && (g.runes[start] == '!' || g.runes[start] == '^') {
		sb.WriteRune('^')
		start++
	}
	for i := start; i < g.length; i++ {
		ch := g.runes[i]
		switch ch {
		case ']':
			if i > start {
				g.index = i
				sb.WriteRune(']')
				return sb.String()
			}
			sb.WriteRune('\\') // literal ] at the start of a set
		case '[':
			if n := globCharClassLen(g.runes[i:]); n != 0 {
				sb.WriteString(string(g.runes[i : i+n]))
				i += n - 1
				continue
			}
			sb.WriteRune('\\')
		case ':':
			if i == start {
				sb.WriteRune('\\') // PCRE rejects a standalone [:name:]
			}
		case '\\':
			if i+1 < g.length {
				i++
				ch = g.runes[i]
				// A glob escape quotes a literal, even for regex escapes like \d.
				switch ch {
				case '[', ']', '\\', '-', '^', '/', ':':
					sb.WriteRune('\\')
				}
			}
		}
		sb.WriteRune(ch)
	}
	return "\\[" // unclosed set: leave the rest of the pattern for translate
}

func (g *glob2RegexTranslator) consumeStar() {
	for g.index+1 < g.length {
		if g.runes[g.index+1] == '*' {
			g.index++
		} else {
			break
		}
	}
}

func (g *glob2RegexTranslator) translate(glob string) string {
	g.runes = []rune(glob)
	g.length = len(g.runes)
	g.index = 0

	sb := strings.Builder{}
	sb.Grow(g.length)

	if g.option.startsWith {
		sb.WriteString("^")
	}
	if g.option.backward {
		sb.WriteString("(.*")
		if g.option.reluctant {
			sb.WriteRune('?')
		}
		sb.WriteString(")(")
	}

	for ; g.index < g.length; g.index++ {
		ch := g.runes[g.index]
		switch ch {
		case '\\':
			if g.index+1 < len(g.runes) {
				g.index++
				next := g.runes[g.index]
				switch next {
				case '?', '*', '[', ']', '\\', '/', '$', '^', '.', '+', '(', ')', '{', '}', '|':
					sb.WriteRune('\\')
					ch = next
				default:
					ch = next
				}
			} else {
				sb.WriteRune('\\')
			}
			sb.WriteRune(ch)
		case '\n':
			sb.WriteString("\\n")
		case '?':
			sb.WriteRune('.')
		case '*':
			sb.WriteString(".*")
			if g.option.reluctant && !g.option.backward {
				sb.WriteRune('?')
			}
			g.consumeStar()
		case '[':
			sb.WriteString(g.translateCharSet())
		case ']', '/', '$', '^', '.', '+', '(', ')', '{', '}', '|':
			sb.WriteRune('\\')
			sb.WriteRune(ch)
		default:
			sb.WriteRune(ch)
		}
	}
	if g.option.backward {
		sb.WriteString(")")
	}
	if g.option.endsWith {
		sb.WriteString("$")
	}
	return sb.String()
}

func GlobToRegexWith(value string, option Glob2RegexOption) string {
	glob2regex := glob2RegexTranslator{option: option}
	return glob2regex.translate(value)
}

// GlobToRegex translate value (glob pattern) to regex
func GlobToRegex(value string) string {
	return GlobToRegexWith(value, Glob2RegexOption{startsWith: true, endsWith: true})
}

// LiteralGlobToRegex translate escaped command argument part to regex literal
func LiteralGlobToRegex(value string) string {
	value = UnescapeNonGlobMeta(value)
	sb := strings.Builder{}
	sb.WriteString("$/")
	sb.WriteString(GlobToRegex(value))
	sb.WriteRune('/')
	return sb.String()
}

// UnescapeNonGlobMeta unescape backslash (if not escape glob meta)
//
// value must be a command argument part
func UnescapeNonGlobMeta(value string) string {
	runes := []rune(value)
	sb := strings.Builder{}
	size := len(runes)
	sb.Grow(size)
	for i := 0; i < size; i++ {
		ch := runes[i]
		if ch == '\\' && i+1 < size {
			i++
			next := runes[i]
			switch next {
			case '*', '?', '[', ']', '\\', '!', '^', '-':
				sb.WriteRune('\\') // not skip backslash
				sb.WriteRune(next)
			case '\n':
				continue
			default:
				sb.WriteRune(next)
			}
		} else {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}
