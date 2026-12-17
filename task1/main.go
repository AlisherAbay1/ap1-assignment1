package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MinLength, StrongLength = 6, 12

func Check(password string) (score int, level, missing string) {
	if utf8.RuneCountInString(password) < MinLength {
		return 0, "too short", "-"
	}

	var hasLower, hasUpper, hasDigit, hasSymbol bool
	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case !unicode.IsLetter(r) && !unicode.IsSpace(r):
			hasSymbol = true
		}
	}
	isLong := utf8.RuneCountInString(password) >= StrongLength

	var miss []string
	criteria := []struct {
		ok   bool
		name string
	}{
		{hasLower, "lowercase"},
		{hasUpper, "uppercase"},
		{hasDigit, "digit"},
		{hasSymbol, "symbol"},
		{isLong, "12+ characters"},
	}
	for _, c := range criteria {
		if c.ok {
			score++
		} else {
			miss = append(miss, c.name)
		}
	}

	switch score {
	case 5:
		level = "very strong"
	case 4:
		level = "strong"
	case 3:
		level = "medium"
	default:
		level = "weak"
	}

	missing = "-"
	if len(miss) > 0 {
		missing = strings.Join(miss, ", ")
	}
	return score, level, missing
}

func main() {
	passwords := []string{
		"abc",
		"password",
		"Passw0rd",
		"P@ssw0rd!",
		"correct horse battery",
		"--2026",
	}
	for _, p := range passwords {
		score, level, missing := Check(p)
		fmt.Printf("%-24q score=%d %-11s missing: %s\n", p, score, level, missing)
	}
}
