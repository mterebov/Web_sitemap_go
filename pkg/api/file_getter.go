package api

import (
	"WEB_SITEMAP_GO/pkg/logic"
	"bufio"
	"encoding/json"
	"net/http"
	"time"
)

func FileGetter(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(50 << 20)
	if err != nil {
		http.Error(w, "cannot parse multipart form", http.StatusBadRequest)
	}

	// --- файл ---
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// увеличим лимит строки (на всякий случай)
	scanner.Buffer(make([]byte, 1024), 1024*1024)

	data := make([]string, 0)

	for scanner.Scan() {
		data = append(data, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}


	// --- параметры ---
	langFrom := r.FormValue("lang_from")
	langTo := r.FormValue("lang_to")
	sitemapType := r.FormValue("sitemap_type")
	site := r.FormValue("site")

	if langFrom == "" || (langTo == "" && sitemapType != SitemapConjugationAndDeclension) {
		http.Error(w, "lang_from and lang_to are required", http.StatusBadRequest)
		return
	}

	if !isValidSitemapType(sitemapType) || !isValidSite(site) {
		http.Error(
			w,
			"invalid sitemap_type (translation | conjugation_and_declension)",
			http.StatusBadRequest,
		)
		return
	}

	filters, err := parseFilters(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req := UploadRequest{
		LangFrom:    langFrom,
		LangTo:      langTo,
		SitemapType: sitemapType,
		Site: 		 site,
		Filters:     filters,
	}

	// Прочищаем данные по выбранным фильтрам
	data = logic.ApplyFilters(data, req.Filters)
	data = logic.URLCoding(data)

	switch req.Site {
		case SiteTranslate:
			if req.SitemapType == SitemapTranslation {
				data, err = logic.TR_Translation_Sitemap_Generatot(data, req.LangFrom, req.LangTo)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			} else {
				data, err = logic.TR_CandC_Sitemap_Generatot(data, req.LangFrom)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			}
		case SiteOnlineTranslator:
			if req.SitemapType == SitemapTranslation {
				data, err = logic.OT_Translation_Sitemap_Generatot(data, req.LangFrom, req.LangTo)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			} else {
				data, err = logic.OT_CandC_Sitemap_Generatot(data, req.LangFrom)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			}
		default:
			http.Error(w, "wrong site", http.StatusBadRequest)
			return
	}

	// Создаем файл
	content := stringToByte(data)
	id, expiresAt, err := logic.SaveSitemap([]byte(content))
	if err != nil {
		http.Error(w, "failed to save sitemap", http.StatusInternalServerError)
		return
	}

	resp := map[string]any{
	"download_url": "/api/sender/" + id,
	"expires_at":   expiresAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}