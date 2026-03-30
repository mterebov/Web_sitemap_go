package server

import(
	"net/http"
	"fmt"

	"WEB_SITEMAP_GO/pkg/api"
)

func StartServer() error {
	port := ":8870"
	fmt.Printf("Server port: %s\n", port)
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./web")))
	api.Init(mux)
	if err := http.ListenAndServe(port, mux); err != nil {
		return fmt.Errorf("server start error: %s", err)
	}
	return nil
}