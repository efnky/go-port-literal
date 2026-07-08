package main

import (
	"fmt"
	"net/http"
)

// Hardcoded literal port in ListenAndServe — the pattern the source regex targets.
func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "go-port-literal up on :8080")
	})
	fmt.Println("Listening on :8080")
	http.ListenAndServe(":8080", nil)
}
