package main

import (
	"fmt"
	"net/http"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintf(w, "Welcome to go Web Server")

	switch r.Method {
	case "GET":
		fmt.Fprintf(w, "You made a %v request.", r.Method)
	case "POST":
		fmt.Fprintf(w, "You made a %v request.", r.Method)
	default:
		fmt.Fprintf(w, "You made a %v request.", r.Method)
	}
}
