package api

import "strings"

type UploadRequest struct {
	LangFrom    string
	LangTo      string
	SitemapType string
	Site        string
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