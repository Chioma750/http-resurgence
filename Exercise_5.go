package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func Query(w http.ResponseWriter, r *http.Request) {
	Read := r.URL.Query().Get("code")
	if Read == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "code parameter is required")
	}
	convert, err := strconv.Atoi(Read)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "code must be a valid integer")
	}
	if convert < 100 || convert > 599 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "code must be a valid HTTP status code (100–599)")
	} else {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Responding with status [code]")
	}
}
