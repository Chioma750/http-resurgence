package main

import (
	"fmt"
	"io"
	"net/http"
)

func Reading(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
	switch r.Method {
	case "POST":
		Read, err := io.ReadAll(r.Body)
		if err != nil {
			fmt.Println("Error occured")
		}
		defer r.Body.Close()

		if len(Read) == 0 {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "body cannot be empty")
		}
		fmt.Fprintf(w, string(Read))
	}

}
