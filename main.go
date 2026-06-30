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
	fmt.Println("Server is running at http://localhost:3000")
	http.ListenAndServe(":3000", nil)
}
