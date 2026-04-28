package middleware

import (
	"log"
	"net/http"
)

func Logging(next http.Handler) http.Handler { 
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		log.Printf("before operation %s\n", req.Method)
		next.ServeHTTP(w, req)
		log.Printf("after operation %s\n", req.Method)
	})
}
