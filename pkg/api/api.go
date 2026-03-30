package api

import (
	"net/http"
)



func Init(mux *http.ServeMux) {
	mux.HandleFunc("/api/getter", FileGetter)
	mux.HandleFunc("/api/sender/", 	FileSender)
}