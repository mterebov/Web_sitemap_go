package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"WEB_SITEMAP_GO/pkg/logic"
)

type UploadRequest struct {
	LangFrom    string
	LangTo      string
	SitemapType string
	Site        string
	Filters     logic.FilterOptions
}

const (
	SitemapTranslation              = "translation"
	SitemapConjugationAndDeclension = "conjugation_and_declension"
	SiteOnlineTranslator            = "online-translator"
	SiteTranslate                   = "translate"
)

func isValidSitemapType(t string) bool {
	return t == SitemapTranslation || t == SitemapConjugationAndDeclension
}

func isValidSite(t string) bool {
	return t == SiteOnlineTranslator || t == SiteTranslate
}

func stringToByte(data []string) string {
	var b strings.Builder
	for _, line := range data {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// formBool читает булев параметр формы; если параметр не передан
// или не распознан — возвращает значение по умолчанию.
func formBool(r *http.Request, name string, def bool) bool {
	v := r.FormValue(name)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// parseFilters собирает настройки фильтров из формы.
// Без параметров возвращает DefaultFilterOptions — прежнее поведение.
func parseFilters(r *http.Request) (logic.FilterOptions, error) {
	opts := logic.DefaultFilterOptions()

	opts.ToLower = formBool(r, "to_lower", opts.ToLower)
	opts.RemoveBadSymbols = formBool(r, "remove_bad_symbols", opts.RemoveBadSymbols)
	opts.LimitWords = formBool(r, "limit_words", opts.LimitWords)
	opts.ReplaceDash = formBool(r, "replace_dash", opts.ReplaceDash)
	opts.Sort = formBool(r, "sort_lines", opts.Sort)

	if v := r.FormValue("max_words"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return opts, fmt.Errorf("invalid max_words: %q", v)
		}
		opts.MaxWords = n
	}

	return opts, nil
}