package main

import "strings"

func unescapeCmdName(name string) string {
	sb := strings.Builder{}
	runes := []rune(name)
	sb.Grow(len(runes))
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '\\' && i+1 < len(runes) {
			i++
			next := runes[i]
			switch next {
			case '\n':
				continue
			default:
				c = next
			}
		}
		sb.WriteRune(c)
	}
	return sb.String()
}

func unescapeDoubleQuoted(value string, removeAround bool) string {
	sb := strings.Builder{}
	runes := []rune(value)
	sb.Grow(len(runes))
	i := 0
	size := len(runes)
	if removeAround { // remove prefix and suffix "
		i++
		size--
	}
	for ; i < size; i++ {
		c := runes[i]
		if c == '\\' && i+1 < size {
			next := runes[i+1]
			switch next {
			case '$', '`', '"', '\\':
				c = next
				i++
			case '\n':
				i++
				continue
			}
		}
		sb.WriteRune(c)
	}
	return sb.String()
}

func escapeAsDoubleQuoted(value string) string {
	sb := strings.Builder{}
	runes := []rune(value)
	sb.Grow(len(runes))
	sb.WriteRune('"')
	for _, ch := range runes {
		switch ch {
		case '$', '`', '"', '\\':
			sb.WriteRune('\\')
		}
		sb.WriteRune(ch)
	}
	sb.WriteRune('"')
	return sb.String()
}

func quoteCmdArgAsGlobStr(value string) string {
	sb := strings.Builder{}
	hasBracket := strings.ContainsRune(value, '[')
	runes := []rune(value)
	sb.Grow(len(runes))
	index := 0
	if len(runes) > 0 && runes[0] == '~' {
		sb.WriteRune('~')
		index++
	}
	sb.WriteRune('"')
	for ; index < len(runes); index++ {
		ch := runes[index]
		if ch == '\\' {
			if index+1 < len(runes) {
				index++
				next := runes[index]
				switch next {
				case '?', '*', '[', ']', '\\', '`', '"', '$':
					sb.WriteRune('\\')
				case '!', '^', '-':
					// Preserve set escapes only for patterns sent to the glob translator.
					if hasBracket {
						sb.WriteRune('\\')
					}
				}
				ch = next
			} else {
				sb.WriteRune('\\')
			}
		}
		sb.WriteRune(ch)
	}
	sb.WriteRune('"')
	return sb.String()
}

func quoteCmdArgAsRegexStr(value string) string {
	sb := strings.Builder{}
	runes := []rune(value)
	sb.Grow(len(runes))
	index := 0
	if len(runes) > 0 && runes[0] == '~' {
		sb.WriteRune('~')
		index++
	}
	sb.WriteRune('"')
	for ; index < len(runes); index++ {
		ch := runes[index]
		if ch == '\\' {
			if index+1 < len(runes) {
				index++
				next := runes[index]
				switch next {
				case '^', '$', '.', '-', '?', '*', '[', ']', '\\', '`', '"', '{', '}':
					sb.WriteRune('\\')
				}
				ch = next
			} else {
				sb.WriteRune('\\')
			}
		}
		sb.WriteRune(ch)
	}
	sb.WriteRune('"')
	return sb.String()
}

func quoteCmdArgAsLiteralStr(value string) string {
	sb := strings.Builder{}
	sb.Grow(len(value))

	if len(value) > 0 && value[0] == '~' {
		sb.WriteRune('~')
		value = value[1:]
	}

	sb.WriteRune('"')
	for _, ch := range []rune(unescapeCmdName(value)) {
		switch ch {
		case '"', '\\', '`', '$':
			sb.WriteRune('\\')
		}
		sb.WriteRune(ch)
	}
	sb.WriteRune('"')
	return sb.String()
}

func hasUnescapedTrailingBackslash(s string) bool {
	var c = 0
	for index := len(s) - 1; index >= 0; index-- {
		if s[index] != '\\' {
			break
		}
		c++
	}
	return c%2 == 1
}
