package main

import (
	"fmt"
	"net/http"
	"sync"
)

var (
	fb1, fb2 = 0, 1
	x        = 0
	mu       = &sync.RWMutex{}
)

func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			mu.RLock()
			fmt.Fprintf(w, "rpc_duration_milliseconds_count%dn", x)
			mu.RUnlock()
			return
		}
		next(w, r)
	}
}

func Fibonachi(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	fmt.Fprint(w, fb1)
	fb1, fb2 = fb2, fb1+fb2
	x++
	mu.Unlock()
}

func main() {
	http.HandleFunc("/", Logger(Fibonachi))

	http.ListenAndServe(":8080", nil)
}
