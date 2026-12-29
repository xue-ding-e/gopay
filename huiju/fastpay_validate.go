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

func validFastpayAmount(amount string) bool {
	return len(amount) <= 13 && requestAmount.MatchString(amount) && aggregateCents(amount) != "" &&
		(amount[0] != '0' || amount[1] == '.')
}

func validFastpayValue(value FlexString) bool {
	whole, _, _ := strings.Cut(value.String(), ".")
	return len(whole) <= 10 && !(len(whole) > 1 && whole[0] == '0') && aggregateCents(value.String()) != ""
}
