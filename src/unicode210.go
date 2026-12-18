package main

import "strings"

// Model, tokenizer and NER use the same canonical Korean syllable sequence.
// Document hashes, rule offsets and coverage remain positions in the original.
// Never join across delimiters, guessing missing letters or changing compatibility jamo.
func canonicalSyllables(text string) string {
	const leading, vowel, tail, base = 0x1100, 0x1161, 0x11a7, 0xac00
	offset := strings.IndexFunc(text, func(r rune) bool { return r >= leading && r <= tail+27 })
	if offset < 0 {
		return text
	}
	result := []rune(text[:offset])
	for _, r := range text[offset:] {
		n := len(result)
		if n != 0 {
			left := result[n-1]
			if left >= leading && left < leading+19 && r >= vowel && r < vowel+21 {
				result[n-1] = base + ((left-leading)*21+r-vowel)*28
				continue
			}
			if left >= base && left < base+11172 && (left-base)%28 == 0 && r > tail && r <= tail+27 {
				result[n-1] += r - tail
				continue
			}
		}
		result = append(result, r)
	}
	return string(result)
}
