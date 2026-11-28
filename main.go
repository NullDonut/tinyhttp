package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /post/{name}", func(w http.ResponseWriter, r *http.Request) {
		path := r.PathValue("name")
		path = filepath.Base(path)
		file_path := fmt.Sprintf("./posts/%s.md", path)

		data, err := os.ReadFile(file_path)
		if err != nil {
			fmt.Printf("[Error] Unable to find file path: %s\n", file_path)
			http.NotFound(w, r)
			return
		}

		fmt.Printf("Logged: %s\n", path)
		fmt.Fprintln(w, string(data))
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
