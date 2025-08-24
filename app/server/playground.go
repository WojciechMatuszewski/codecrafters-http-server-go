package server

import "net/http"

func foo() {
	mux := http.NewServeMux()
	mux.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
	})
}
