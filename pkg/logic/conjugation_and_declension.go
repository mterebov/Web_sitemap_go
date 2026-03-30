package logic

import (
	"fmt"
)

func OT_CandC_Sitemap_Generatot(data []string, language string) ([]string, error) {
	var output []string
	langURL, ok := IsAcceptedLanguage(language, AcceptedLanguagesCandC)
	if !ok {
		return output, fmt.Errorf("unexistible language %s", language)
	}
	
	for _, line := range data {
		output = append(output, OT_link_part_CandC + langURL.OT + line)
	}
	return output, nil
}

func TR_CandC_Sitemap_Generatot(data []string, language string) ([]string, error) {
	var output []string
	langURL, ok := IsAcceptedLanguage(language, AcceptedLanguagesCandC)
	if !ok {
		return output, fmt.Errorf("unexistible language %s", language)
	}
	
	for _, line := range data {
		output = append(output, TR_link_part_CandC + langURL.TR + line)
	}
	return output, nil
}