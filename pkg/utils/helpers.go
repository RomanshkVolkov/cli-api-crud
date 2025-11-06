package utils

import (
	"strings"
	"unicode"
)

// ToUpperFirst converts the first character of a string to uppercase.
// Example: "hello" -> "Hello"
func ToUpperFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// ToLowerFirst converts the first character of a string to lowercase.
// Example: "Hello" -> "hello"
func ToLowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

// ToLower converts the entire string to lowercase.
// Example: "Hello World" -> "hello world"
func ToLower(s string) string {
	return strings.ToLower(s)
}
