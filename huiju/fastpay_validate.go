package huiju

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func validFastpayText(text string, limit int, required bool) bool {
	return (!required || text != "") && utf8.ValidString(text) && strings.TrimSpace(text) == text &&
		strings.IndexFunc(text, unicode.IsControl) < 0 && (limit == 0 || utf8.RuneCountInString(text) <= limit)
}
