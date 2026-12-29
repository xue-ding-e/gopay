package shouxinyi

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var fen = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)

func validFen(s string) bool { return fen.MatchString(s) }

func validText(s string, limit int, required bool) bool {
	return (!required || s != "") && strings.TrimSpace(s) == s && utf8.ValidString(s) && utf8.RuneCountInString(s) <= limit && strings.IndexFunc(s, unicode.IsControl) < 0
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && validText(raw, 200, true) && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, "#\\")
}

func validRequestID(id string) bool { return validHeaderIdentity(id, true) && len(id) <= 50 }

func paymentStatus(status string, query bool) bool {
	switch status {
	case "SUCCESS", "FAILED", "CANCEL":
		return true
	case "INIT":
		return query
	}
	return false
}
