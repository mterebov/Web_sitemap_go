package logic

import (
	"fmt"
	"log"
	"net/url"
	"sort"
	"strings"
)


type Language struct {
	OT string
	TR string
}

const (
	OT_link_part_translation = "https://www.online-translator.com/translation/"
	TR_link_part_translation = "https://www.translate.ru/%D0%BF%D0%B5%D1%80%D0%B5%D0%B2%D0%BE%D0%B4/"
	OT_link_part_CandC 		 = "https://www.online-translator.com/conjugation%20and%20declension/"
	TR_link_part_CandC 		 = "https://www.translate.ru/%D1%81%D0%BF%D1%80%D1%8F%D0%B6%D0%B5%D0%BD%D0%B8%D0%B5%20%D0%B8%20%D1%81%D0%BA%D0%BB%D0%BE%D0%BD%D0%B5%D0%BD%D0%B8%D0%B5/"
)

var AcceptedLanguagesCandC = map[string]Language{
	"En": {OT: fmt.Sprintf("%s/", url.PathEscape("english")), TR: fmt.Sprintf("%s/", url.PathEscape("английский"))},
	"Es": {OT: fmt.Sprintf("%s/", url.PathEscape("spanish")), TR: fmt.Sprintf("%s/", url.PathEscape("испанский"))},
	"It": {OT: fmt.Sprintf("%s/", url.PathEscape("italian")), TR: fmt.Sprintf("%s/", url.PathEscape("итальянский"))},
	"De": {OT: fmt.Sprintf("%s/", url.PathEscape("german")), TR: fmt.Sprintf("%s/", url.PathEscape("немецкий"))},
	"Pt": {OT: fmt.Sprintf("%s/", url.PathEscape("portuguese")), TR: fmt.Sprintf("%s/", url.PathEscape("португальский"))},
	"Ru": {OT: fmt.Sprintf("%s/", url.PathEscape("russian")), TR: fmt.Sprintf("%s/", url.PathEscape("русский"))},
	"Fr": {OT: fmt.Sprintf("%s/", url.PathEscape("french")), TR: fmt.Sprintf("%s/", url.PathEscape("французский"))},
}

var AcceptedLanguagesTranslation = map[string]Language{
	"Az": {OT: url.PathEscape("azerbaijani"), 	TR: url.PathEscape("азербайджанский")},
	"En": {OT: url.PathEscape("english"),		TR: url.PathEscape("английский")},
	"Ar": {OT: url.PathEscape("arabic"),		TR: url.PathEscape("арабский")},
	"El": {OT: url.PathEscape("greek"),			TR: url.PathEscape("греческий")},
	"He": {OT: url.PathEscape("hebrew"),		TR: url.PathEscape("иврит")},
	"Es": {OT: url.PathEscape("spanish"),		TR: url.PathEscape("испанский")},
	"It": {OT: url.PathEscape("italian"),		TR: url.PathEscape("итальянский")},
	"Kk": {OT: url.PathEscape("kazakh"),		TR: url.PathEscape("казахский")},
	"Ky": {OT: url.PathEscape("kyrgyz"),		TR: url.PathEscape("киргизский")},
	"Zhcn": {OT: url.PathEscape("chinese"),		TR: url.PathEscape("китайский")},
	"Ko": {OT: url.PathEscape("korean"),		TR: url.PathEscape("корейский")},
	"De": {OT: url.PathEscape("german"),		TR: url.PathEscape("немецкий")},
	"Pl": {OT: url.PathEscape("polish"), 		TR: url.PathEscape("польский")},
	"Pt": {OT: url.PathEscape("portuguese"),	TR: url.PathEscape("португальский")},
	"Ru": {OT: url.PathEscape("russian"),		TR: url.PathEscape("русский")},
	"Tt": {OT: url.PathEscape("tatar"),			TR: url.PathEscape("татарский")},
	"Tr": {OT: url.PathEscape("turkish"),		TR: url.PathEscape("турецкий")},
	"Tk": {OT: url.PathEscape("turkmen"), 		TR: url.PathEscape("туркменский")},
	"Uz": {OT: url.PathEscape("uzbek"),			TR: url.PathEscape("узбекский")},
	"Uk": {OT: url.PathEscape("ukrainian"),		TR: url.PathEscape("украинский")},
	"Fi": {OT: url.PathEscape("finnish"), 		TR: url.PathEscape("финский")},
	"Fr": {OT: url.PathEscape("french"), 		TR: url.PathEscape("французский")},
	"Cv": {OT: url.PathEscape("chuvash"), 		TR: url.PathEscape("чувашский")},
	"Et": {OT: url.PathEscape("estonian"), 		TR: url.PathEscape("эстонский")},
	"Ja": {OT: url.PathEscape("japanese"), 		TR: url.PathEscape("японский")},
}

func IsAcceptedLanguage(code string, langs map[string]Language) (Language, bool) {
	lang, ok := langs[code]
	return lang, ok
}

// FilterOptions — набор фильтров, применяемых к строкам файла.
type FilterOptions struct {
	ToLower          bool // приводить строки к нижнему регистру
	RemoveBadSymbols bool // удалять строки со спецсимволами
	LimitWords       bool // удалять строки длиннее MaxWords слов
	MaxWords         int
	ReplaceDash      bool // заменять " - " на "-"
	Sort             bool // сортировать строки
}

// DefaultFilterOptions — все фильтры включены (прежнее поведение утилиты).
func DefaultFilterOptions() FilterOptions {
	return FilterOptions{
		ToLower:          true,
		RemoveBadSymbols: true,
		LimitWords:       true,
		MaxWords:         5,
		ReplaceDash:      true,
		Sort:             true,
	}
}

func errSymClean(word string) bool {
	errSym := []string{
		"/", "\\", "(", ")", "*", ",", ".", ":", `"`, "«", "»", "'",
	}

	for _, sym := range errSym {
		if strings.Contains(word, sym) {
			return false
		}
	}
	return true
}

func lenClean(word string, maxWords int) bool {
	return len(strings.Fields(word)) <= maxWords
}

func ToLower(data []string) []string {
	out := make([]string, 0, len(data))
	for _, word := range data {
		out = append(out, strings.ToLower(word))
	}
	return out
}

func QuoteSort(data []string) []string {
	sort.Strings(data)
	return data
}

func Clean(data []string, opts FilterOptions) []string {
	out := make([]string, 0, len(data))
	errs := 0

	for _, word := range data {
		if opts.RemoveBadSymbols && !errSymClean(word) {
			errs++
			continue
		}
		if opts.LimitWords && !lenClean(word, opts.MaxWords) {
			errs++
			continue
		}
		if opts.ReplaceDash {
			word = strings.ReplaceAll(word, " - ", "-")
		}
		out = append(out, word)
	}

	log.Printf("Удалено %d ошибочных строк", errs)
	return out
}

// ApplyFilters применяет к строкам выбранные фильтры в прежнем порядке:
// нижний регистр -> чистка -> сортировка.
func ApplyFilters(data []string, opts FilterOptions) []string {
	if opts.ToLower {
		data = ToLower(data)
	}
	if opts.RemoveBadSymbols || opts.LimitWords || opts.ReplaceDash {
		data = Clean(data, opts)
	}
	if opts.Sort {
		data = QuoteSort(data)
	}
	return data
}

func URLCoding(data []string) []string {
	out := make([]string, 0, len(data))
	for _, word := range data {
		out = append(out, url.PathEscape(word))
	}
	return out
}





