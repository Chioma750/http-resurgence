package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/method-inspector", Handler)
	http.HandleFunc("/echo", Reading)
	http.HandleFunc("/headers", Header)
	http.HandleFunc("/form", Parse)
	http.HandleFunc("/status", Query)
	http.HandleFunc("/render", Template)

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/v1/ping", pingHandler)
	apiMux.HandleFunc("/v1/greet", greetHandler)
	mainMux := http.NewServeMux()
	mainMux.Handle("/api/", http.StripPrefix("/api", apiMux))
	// http.ListenAndServe(":8080", mainMux)

	fmt.Println("Server is running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
