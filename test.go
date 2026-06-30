package main

import (
	"strings"
	"unicode"
)

func implememtPalendo(s string) bool {

	var cleanstrign strings.Builder
	reversclear := ""
	for _, s := range s {
		if unicode.IsLetter(s) || unicode.IsDigit(s) {
			cleanstrign.WriteString(strings.ToLower(string(s)))
		}

		for k := len(cleanstrign.String()) - 1; k >= 0; k-- {
			reversclear += string(cleanstrign.String()[k])
		}
	}

	return cleanstrign.String() == reversclear
}

func smartPalendro(s string) bool {
	left := 0
	right := len(s) - 1

	for left < right {
		for left < right && !unicode.IsLetter(rune(s[left])) && !unicode.IsDigit(rune(s[left])) {
			left++
		}

		for left < right && !unicode.IsLetter(rune(s[right])) && !unicode.IsDigit(rune(s[right])) {
			right--
		}

		if !strings.EqualFold(strings.ToLower(string(s[left])), strings.ToLower(string(s[left]))) {
			return false
		}

		left++
		right--
	}

	return false
}

func findDuplicate(s string) bool {

	cool := []string{}
	dup := []string{}
	for i := 0; i < len(s); i++ {
		cool = append(cool, string(s[i]))
	}
	for j :=0; j<
}

func reverse(s []rune) []string{
	leftVal :=0
	rightVal := len(s)-1
	if leftVal < rightVal {
		s[leftVal], s[rightVal] == s[rightVal], s[leftVal]
		leftVal++
		rightVal --
	}
}
