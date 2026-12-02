package modules

// package main
import (
	// "fmt"
	"fmt"
	"log"
	// "strings"

	// "github.com/yuin/goldmark-meta/v2"
	"github.com/yuin/goldmark/v2/ast"
	// "github.com/yuin/goldmark/v2/parser"
)

type ParsedData struct {
	Title     string
	PubStatus bool
}

func Parsepost(doc ast.Node, src []byte, slug string, log_error bool) ParsedData {

	/**  Still kept cause i might need at a fallback to yaml **/

	// headingPost := make([]string, 0)
	//
	// err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
	// 	if entering {
	// 		return ast.WalkContinue, nil
	// 	}
	// 	if h, ok := node.(*ast.Heading); ok {
	// 		if h.Level != 1 {
	// 			return ast.WalkContinue, nil
	// 		}
	// 		text := read_subs(h, src)
	// 		headingPost = append(headingPost, text)
	// 	}
	// 	return ast.WalkContinue, nil
	// })
	// if err != nil {
	// 	fmt.Printf("Error occurred with walking the AST: %s\n", err)
	// }
	// if len(headingPost) == 0 {
	// 	// log.Printf("The following document [%s] doesn't contain a top level heading.\n", filePath)
	// 	return "empty"
	// } else if len(headingPost) > 1 {
	// 	// log.Printf("The following document [%s] contains multiple header.\n", filePath)
	// 	return "mult"
	// } else {
	// 	return strings.TrimSpace(headingPost[0])
	// }

	metaData := doc.(*ast.Document).Metadata()
	rawTitle, ok := metaData["Title"].(string)
	publishedStatus, _ := metaData["Published"].(bool)
	if !ok || rawTitle == "" {
		if log_error {
			if rawTitle == "" {
				log.Printf("The following document [paths/%s.md] doesn't contain a top level heading.\n", slug)
			}
		}
		// return slug
	}
	fmt.Printf("%s -> %v\n", slug, publishedStatus)
	var pdata ParsedData = ParsedData{
		Title:     rawTitle,
		PubStatus: publishedStatus,
	}

	// if publishedStatus == "false" {
	// 	pdata.pubStatus = false
	// } else if publishedStatus == "true" || publishedStatus == "" {
	// 	pdata.pubStatus = true
	// }
	return pdata
}

// func read_subs(n ast.Node, src []byte) string {
// 	if t, ok := n.(*ast.Text); ok {
// 		return t.Value.Str(src)
// 	}
// 	if n.ChildCount() == 0 {
// 		return ""
// 	}
// 	builder := strings.Builder{}
//
// 	for i := range n.Children() {
// 		builder.WriteString(read_subs(i, src))
// 	}
// 	return builder.String()
// }

// func main2() {
// 	source := []byte(`---
// Title: goldmark-meta
// Summary: Add YAML metadata to the document
// Tags:
//     - markdown
//     - goldmark
// ---
// `)
//
// 	document := parser.New(
// 		parser.WithExtensions(
// 			meta.NewParser(),
// 		),
// 	).Parse(source)
// 	metaData := document.(*ast.Document).Metadata()
// 	title := metaData["Title"]
// 	fmt.Print(title)
//
// }
