package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(w, "this is working")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(w, "healthy")
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(w, time.DateTime)
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/time", timeHandler)

	fmt.Println("starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
