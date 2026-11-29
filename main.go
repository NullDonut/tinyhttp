package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

type PageData struct {
	Title string
	Body  template.HTML
}
type HomeData struct {
	Title string
	Files []string
}

func main() {

	mux := http.NewServeMux()

	// Post Template
	tempHTML, err := os.ReadFile("./templates/template.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl := template.Must(template.New("page").Parse(string(tempHTML)))

	//Home Template
	homeHTML, err := os.ReadFile("./templates/home.html")
	if err != nil {
		log.Fatal(err)
	}
	homeTmpl := template.Must(template.New("page").Parse(string(homeHTML)))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		// fmt.Fprintf(w, "Home Page\n\n")
		dirs, err := os.ReadDir("posts")
		if err != nil {
			log.Printf("[Error] Posts directory couldn't be loaded. [%s]\n", err)
			http.Error(w, "500 Internal Server Error", 500)
			return
		}
		var mdList []string
		for _, s := range dirs {
			if s.IsDir() {
				continue
			}
			name := s.Name()
			if !strings.HasSuffix(name, ".md") {
				continue
			}
			slug := strings.TrimSuffix(name, ".md")
			if !isValidSlug(slug) {
				continue
			}
			mdList = append(mdList, slug)
		}
		homeData := HomeData{
			Files: mdList,
			Title: "Home",
		}
		TemplateWrite(homeTmpl, homeData, w)
		// fmt.Fprintf(w, "%s\n", mdList)
	})

	mux.HandleFunc("GET /post/{slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		isValidS := isValidSlug(slug)
		if !isValidS {
			http.Error(w, "400 Bad Request", 400)
			log.Printf("[Info] Some dumb user [%s] tried a XSS vulnerabinlity lol.\n", r.RemoteAddr)
			return
		}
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
		//
		// var page bytes.Buffer
		// if err := tmpl.Execute(&page, data1); err != nil {
		// 	http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		// 	log.Printf("[Error] Unexpected error occured: %s  \n", err)
		// 	return
		// }
		// w.Write(page.Bytes())
		TemplateWrite(tmpl, data1, w)
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func isValidSlug(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		isHyphen := r == '-'
		if !isLower && !isUpper && !isDigit && !isHyphen {
			return false
		}
	}
	return true
}
func TemplateWrite[T any](tmpl *template.Template, data1 T, w http.ResponseWriter) {
	var page bytes.Buffer
	if err := tmpl.Execute(&page, data1); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("[Error] Unexpected error occured: %s  \n", err)
		return
	}
	w.Write(page.Bytes())
}
