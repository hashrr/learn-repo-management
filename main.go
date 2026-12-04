package main

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
  fmt.Fprint(w, "Hello World!")
}

func main() {
  http.HandleFunc("/", helloHandler)

	fmt.Println("starting server on :8080")
	http.ListenAndServe(":8080", nil)
}
