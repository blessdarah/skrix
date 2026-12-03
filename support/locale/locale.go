package locale

import (
	"strings"

	"go.laravel.com/web"
)

const (
	English = "en"
	French  = "fr"

	Default = English

	sessionKey = "locale"
)

var Supported = []string{English, French}

// From resolves the visitor's language: their saved choice first, then the
// browser's Accept-Language, then English.
func From(r *web.Request) string {
	if saved, ok := r.Session().Value[string](sessionKey); ok && IsSupported(saved) {
		return saved
	}

	if preferred := fromAcceptLanguage(r.Header.Get("Accept-Language")); preferred != "" {
		return preferred
	}

	return Default
}

func Remember(r *web.Request, code string) {
	r.Session().Put(sessionKey, code)
}

func IsSupported(code string) bool {
	for _, supported := range Supported {
		if code == supported {
			return true
		}
	}

	return false
}

func fromAcceptLanguage(header string) string {
	for _, part := range strings.Split(header, ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		primary, _, _ := strings.Cut(strings.ToLower(tag), "-")

		if IsSupported(primary) {
			return primary
		}
	}

	return ""
}
