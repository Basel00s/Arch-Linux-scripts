package main

import (
	"fmt"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
		next.ServeHTTP(w, r)
	})
}

func apiKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") == "" {
			http.Error(w, "missing API key", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery staple"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	fmt.Println("password hash length:", len(passwordHash))
	fmt.Println("password valid:", bcrypt.CompareHashAndPassword(passwordHash, []byte("correct horse battery staple")) == nil)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /private", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("authorized"))
	})

	http.ListenAndServe(":8083", secureHeaders(apiKey(mux)))
}
