package components

import "unicode"

// FuzzyScore tests if all characters of pattern are in text, in the same order (ignoring case).
// A higher score is a better match. Matches in a row and matches at the start of a word score more.
func FuzzyScore(pattern, text string) (int, bool) {
	p := []rune(pattern)
	if len(p) == 0 {
		return 0, true
	}
	t := []rune(text)
	score, pi, prev := 0, 0, -2
	for i, r := range t {
		if pi >= len(p) {
			break
		}
		if unicode.ToLower(r) != unicode.ToLower(p[pi]) {
			continue
		}
		score += 1
		if i == prev+1 {
			score += 5 // characters in a row
		}
		if i == 0 || !unicode.IsLetter(t[i-1]) && !unicode.IsDigit(t[i-1]) {
			score += 8 // start of a word
		}
		if i == 0 {
			score += 4
		}
		prev = i
		pi++
	}
	if pi < len(p) {
		return 0, false
	}
	return score - len(t)/8, true
}
