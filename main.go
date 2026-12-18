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
	"slices"
	"strings"
	"time"
	"tinyhttp/modules"

	meta "github.com/yuin/goldmark-meta/v2"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

type PageData struct {
	Title string
	Body  template.HTML
	Date  string
}
type PostData struct {
	Slug  string
	Title string
	Date  time.Time
}
type HomeData struct {
	Title string
	Posts []PostData
}

func main() {

	mux := http.NewServeMux()
	mux.Handle("/fonts/", noCache(http.StripPrefix("/fonts", http.FileServer(http.Dir("fonts")))))
	mux.Handle("/images/", noCache(http.StripPrefix("/images", http.FileServer(http.Dir("images")))))

	// Post Template
	tempHTML, err := os.ReadFile("./templates/template.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl := template.Must(template.New("page").Parse(string(tempHTML)))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		notFound(w, tmpl)
	})
	//Home Template
	homeHTML, err := os.ReadFile("./templates/home.html")
	if err != nil {
		log.Fatal(err)
	}
	homeTmpl := template.Must(template.New("page").Parse(string(homeHTML)))

	// Home Page handler
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {

		// Read posts
		dirs, err := os.ReadDir("posts")
		if err != nil {
			log.Printf("[Error] Posts directory couldn't be loaded. [%s]\n", err)
			http.Error(w, "500 Internal Server Error", 500)
			return
		}
		var postList []PostData

		// Iterate through each file
		for _, s := range dirs {
			// File handler
			if s.IsDir() {
				continue
			}
			name := s.Name()
			if !strings.HasSuffix(name, ".md") {
				continue
			}
			filePath := fmt.Sprintf("posts/%s", name)
			data, err := os.ReadFile(filePath)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					log.Printf("[Error] Unable to find file path: %s\n", filePath)
					continue
				} else {
					log.Printf("[Error] Unexpected error occured: %s {%s} \n", filePath, err)
					continue
				}
			}
			// Slug
			slug := strings.TrimSuffix(name, ".md")
			if !isValidSlug(slug) {
				continue
			}

			// Parsing Logic
			doc := dataToDoc(data)
			pdata := modules.Parsepost(doc, data, slug)
			title := strings.TrimSpace(pdata.Title)
			if title == "" {
				title = slug
			}
			if !pdata.PubStatus {
				continue
			}
			postList = append(postList, PostData{slug, title, pdata.Date})
		}
		slices.SortFunc(postList, func(a, b PostData) int {
			return b.Date.Compare(a.Date)
		})
		homeData := HomeData{
			Title: "Home",
			Posts: postList,
		}
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		TemplateWrite(homeTmpl, homeData, w)
	})

	// /post/ handler
	mux.HandleFunc("GET /post/{slug}", func(w http.ResponseWriter, r *http.Request) {
		// Slug Logic
		slug := r.PathValue("slug")
		isValidS := isValidSlug(slug)
		if !isValidS {
			http.Error(w, "400 Bad Request", 400)
			log.Printf("[Info] Bad request from [%s] as (%s)\n", r.RemoteAddr, slug)
			return
		}
		slug = filepath.Base(slug)
		filePath := fmt.Sprintf("posts/%s.md", slug)

		data, err := os.ReadFile(filePath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				log.Printf("[Error] Unable to find file path: %s\n", filePath)
				notFound(w, tmpl)
				return
			} else {
				log.Printf("[Error] Unexpected error occured: %s {%s} \n", filePath, err)
				http.Error(w, "500 Internal Server Error", 500)
				return
			}
		}

		log.Printf("Logged: %s\n", slug)

		// Parsing MD file
		var buf bytes.Buffer
		doc := dataToDoc(data)
		pdata := modules.Parsepost(doc, data, slug)

		// If Unpublished then skip
		if !pdata.PubStatus {
			notFound(w, tmpl)
			return
		}
		title := strings.TrimSpace(pdata.Title)
		if title == "" {
			log.Printf("[Error] Particular article [%s] has no title i.e. title is empty.\n", filePath)
			title = slug
		}
		// Rendering
		h := html.New(
			html.WithExtensions(
				extension.NewTableHTMLRenderer(),
			),
		)
		if err := h.Render(&buf, data, doc); err != nil {
			log.Printf("[Error] Unexpected error occured: %s {%s} \n", filePath, err)
			http.Error(w, "500 Internal Server Error", 500)
			return
		}
		dateStr := pdata.Date.Format("2006-01-02")
		if pdata.Date.IsZero() {
			dateStr = ""
		}

		data1 := PageData{
			Title: title,
			Body:  template.HTML(buf.String()),
			Date:  dateStr,
		}

		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		TemplateWrite(tmpl, data1, w)
	})

	// General Server Error handler
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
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
func TemplateWrite(tmpl *template.Template, data1 any, w http.ResponseWriter) {
	var page bytes.Buffer
	if err := tmpl.Execute(&page, data1); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("[Error] Unexpected error occured: %s  \n", err)
		return
	}
	w.Write(page.Bytes())
}

func dataToDoc(data []byte) ast.Node {
	p := parser.New(
		parser.WithExtensions(
			meta.NewParser(),
			extension.NewTableParser(),
		),
	)
	doc := p.Parse(data)
	return doc
}
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func notFound(w http.ResponseWriter, tmpl *template.Template) {
	var page bytes.Buffer
	err := tmpl.Execute(&page, PageData{
		Title: "Not found",
		Body:  template.HTML("<h1>404</h1><p>Nothing here.</p>"),
	})
	if err != nil {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html;charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write(page.Bytes())
}
