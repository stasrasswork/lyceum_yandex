package main

import (
	"fmt"
	"net/http"
)

func Authorization(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		login, password, _ := r.BasicAuth()
		if login == "" || password == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			w.WriteHeader(http.StatusUnauthorized)
		}
		next(w, r)
	}
}

func answerHandler(w http.ResponseWriter, r *http.Request) {
	login, password, _ := r.BasicAuth()
	if login == "" || password == "" {
		fmt.Fprint(w, "Unauthorized\n")
	} else {
		fmt.Fprintf(w, "Welcome, %s!", login)
	}
}
func main() {
	http.HandleFunc("/answer/", Authorization(answerHandler))

	http.ListenAndServe(":8080", nil)
}
