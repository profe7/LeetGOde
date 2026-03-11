package main

import (
	"unicode"
)

func isPalindrome(s string) bool {
	cl := sanitize(s)
	start := 0
	end := len(cl) - 1

	for start < end {
		left := cl[start]
		right := cl[end]
		if left != right {
			return false
		}
		start++
		end--
	}

	return true

}

func sanitize(s string) string {
	var clean []rune
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			clean = append(clean, unicode.ToLower(c))
		}
	}
	return string(clean)
}
