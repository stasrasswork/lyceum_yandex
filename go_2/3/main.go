package main

import (
	"io"
	"net/http"
	"time"
)

func StartServer(maxTimeout time.Duration) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp, err := http.Get("http://localhost:8081/provideData")
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		defer resp.Body.Close()

		w.WriteHeader(resp.StatusCode)
		_, err = io.Copy(w, resp.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	timeoutHandler := http.TimeoutHandler(handler, maxTimeout, "Service unavailable")

	http.Handle("/readSource", timeoutHandler)

	http.ListenAndServe(":8080", nil)
}
