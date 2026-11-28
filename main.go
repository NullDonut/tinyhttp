package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("TinyHTTP starting...")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello From TinyHTTP")
	})
	log.Fatal(http.ListenAndServe(":8080", nil))

}
