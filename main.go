package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /post/{name}", func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("name")
		slug = filepath.Base(slug)
		file_path := fmt.Sprintf("posts/%s.md", slug)

		data, err := os.ReadFile(file_path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				fmt.Printf("[Error] Unable to find file path: %s\n", file_path)
				http.NotFound(w, r)
				return
			} else {
				fmt.Printf("[Error] Unexpected error occured: %s {%s} \n", file_path, err)
				http.Error(w, "500 Internal Server Error", 500)
				return
			}
		}

		fmt.Printf("Logged: %s\n", slug)

		var buf bytes.Buffer
		p := parser.New()
		h := html.New()

		doc := p.Parse(data)
		if err := h.Render(&buf, data, doc); err != nil {
			fmt.Printf("[Error] Unexpected error occured: %s {%s} \n", file_path, err)
			http.Error(w, "500 Internal Server Error", 500)
			return
		}
		// fmt.Printf("Data in html: %s\n",buf)
		fmt.Fprintln(w, buf.String())
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
