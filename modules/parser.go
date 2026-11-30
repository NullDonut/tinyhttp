// package modules
package modules

import (
	"fmt"
	"log"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

func Parsepost(src []byte, filePath string) (title string) {
	p := parser.New()
	doc := p.Parse(src)
	headingPost := make([]string, 0)

	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			return ast.WalkContinue, nil
		}
		if h, ok := node.(*ast.Heading); ok {
			if h.Level != 1 {
				return ast.WalkContinue, nil
			}
			for i := range h.Children() { // Inline formatting have to figure out
				if t, ok := i.(*ast.Text); ok {
					headingPost = append(headingPost, t.Value.Str(src))
				}
			}
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		fmt.Printf("Error occurred with walking the AST: %s\n", err)
	}
	if len(headingPost) == 0 {
		log.Printf("The following document [%s] doesn't contain a top level heading.\n", filePath)
		return "nil"
	} else if len(headingPost) > 1 {
		log.Printf("The following document [%s] contains multiple header.\n", filePath)
		return "nil"
	} else {
		return headingPost[0]
	}
}
