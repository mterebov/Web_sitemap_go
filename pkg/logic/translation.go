package logic

import (
	"fmt"
)

func OT_Translation_Sitemap_Generatot(data []string, languageFrom string, languageTo string) ([]string, error) {
	var output []string
	langFromURL, ok := IsAcceptedLanguage(languageFrom, AcceptedLanguagesTranslation)
	if !ok {
		return output, fmt.Errorf("unexistible language %s", languageFrom)
	}

	langToURL, ok := IsAcceptedLanguage(languageTo, AcceptedLanguagesTranslation)
	if !ok {
		return output, fmt.Errorf("unexistible language %s", languageTo)
	}
	
	for _, line := range data {
		output = append(output, OT_link_part_translation + langFromURL.OT + "-" + langToURL.OT + "/" + line)
	}
	return output, nil
}

func TR_Translation_Sitemap_Generatot(data []string, languageFrom string, languageTo string) ([]string, error) {
	var output []string
	langFromURL, ok := IsAcceptedLanguage(languageFrom, AcceptedLanguagesTranslation)
	if !ok {
		return output, fmt.Errorf("unexistible language %s", languageFrom)
	}

	langToURL, ok := IsAcceptedLanguage(languageTo, AcceptedLanguagesTranslation)
	if !ok {
		return output, fmt.Errorf("unexistible language %s", languageTo)
	}
	
	for _, line := range data {
		output = append(output, TR_link_part_translation + langFromURL.TR + "-" + langToURL.TR + "/" + line)
	}
	return output, nil
}