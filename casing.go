package main

import (
	"strings"
	"unicode"
)

func pyLower(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		switch r {
		case 0x0130: // İ → i + combining dot above
			sb.WriteRune(0x0069)
			sb.WriteRune(0x0307)
		case 0x0149: // ŉ → ʼ + n
			sb.WriteRune(0x02BC)
			sb.WriteRune('n')
		default:
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	return sb.String()
}

func pyUpper(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if r == 0x00DF { // ß → SS
			sb.WriteString("SS")
		} else {
			sb.WriteRune(unicode.ToUpper(r))
		}
	}
	return sb.String()
}

func titleCase(s string) string {
	rs := []rune(s)
	if len(rs) == 0 {
		return s
	}
	if unicode.IsLower(rs[0]) && (len(rs) == 1 || unicode.IsLower(rs[1])) {
		rs[0] = unicode.ToUpper(rs[0])
	}
	return string(rs)
}
