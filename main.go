package main

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

type PageData struct {
	Title string
	Body  template.HTML
}

func main() {

	mux := http.NewServeMux()
	tempHTML, err := os.ReadFile("./templates/template.html")
	if err != nil {
		log.Printf("Template File has error: %s\n", err)
		log.Fatal(err)
		return
	}
	tmpl := template.Must(template.New("page").Parse(string(tempHTML)))

	mux.HandleFunc("GET /post/{name}", func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("name")
		slug = filepath.Base(slug)
		filePath := fmt.Sprintf("posts/%s.md", slug)

		data, err := os.ReadFile(filePath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				log.Printf("[Error] Unable to find file path: %s\n", filePath)
				http.NotFound(w, r)
				return
			} else {
				log.Printf("[Error] Unexpected error occured: %s {%s} \n", filePath, err)
				http.Error(w, "500 Internal Server Error", 500)
				return
			}
		}

		log.Printf("Logged: %s\n", slug)

		var buf bytes.Buffer
		p := parser.New()
		h := html.New()

		doc := p.Parse(data)
		if err := h.Render(&buf, data, doc); err != nil {
			log.Printf("[Error] Unexpected error occured: %s {%s} \n", filePath, err)
			http.Error(w, "500 Internal Server Error", 500)
			return
		}
		// fmt.Printf("Data in html: %s\n",buf)
		// fmt.Fprintln(w, buf.String())
		data1 := PageData{
			Title: slug,
			Body:  template.HTML(buf.String()),
		}

		w.Header().Set("Content-Type", "text/html;charset=utf-8")

		var page bytes.Buffer
		if err := tmpl.Execute(&page, data1); err != nil {
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			log.Printf("[Error] Unexpected error occured: %s  \n", err)
			return
		}
		w.Write(page.Bytes())
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
