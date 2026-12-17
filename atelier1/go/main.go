package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Bonjour depuis un binaire Go dans une image scratch")
	})
	http.ListenAndServe(":8080", nil)
}
