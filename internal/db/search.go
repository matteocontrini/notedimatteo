package db

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// latinLetters maps each ASCII letter to a regexp character class of the letter
// and its accented forms, like [uùúû…]. latinBases maps the accented forms back.
var latinLetters, latinBases = func() (map[rune]string, map[rune]rune) {
	forms := map[rune]string{}
	bases := map[rune]rune{}
	for letter := 'a'; letter <= 'z'; letter++ {
		forms[letter] = string(letter)
		forms[letter-'a'+'A'] = string(letter - 'a' + 'A')
	}
	addForms := func(first, last rune) {
		for r := first; r <= last; r++ {
			// The decomposed form of an accented letter starts with its base letter
			base, _ := utf8.DecodeRuneInString(norm.NFD.String(string(r)))
			if _, ok := forms[base]; ok {
				forms[base] += string(r)
				bases[r] = base
			}
		}
	}
	addForms(0x00C0, 0x024F) // Latin-1 Supplement, Latin Extended-A and B
	addForms(0x1E00, 0x1EFF) // Latin Extended Additional

	classes := map[rune]string{}
	for letter, letters := range forms {
		classes[letter] = "[" + letters + "]"
	}
	return classes, bases
}()

// searchPattern returns a regexp that matches text containing query. It ignores
// case, accents on Latin letters, and the difference between ' and ’.
func searchPattern(query string) string {
	var pattern strings.Builder
	pattern.WriteString("(?i)")
	for _, r := range norm.NFC.String(query) {
		if base, ok := latinBases[r]; ok {
			r = base
		}
		if class, ok := latinLetters[r]; ok {
			// Match accents stored as separate combining characters too
			pattern.WriteString(class + `\p{Mn}*`)
		} else if r == '\'' || r == '’' {
			pattern.WriteString("['’]")
		} else {
			pattern.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	return pattern.String()
}
