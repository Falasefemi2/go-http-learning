package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello, world!")
}

func main() {
	r := chi.NewRouter()
	r.Get("/", handler)
	http.ListenAndServe(":8080", r)
}
