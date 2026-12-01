// package modules
package modules

import (
	"fmt"
	// "log"
	"strings"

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
			text := read_subs(h, src)
			headingPost = append(headingPost, text)
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		fmt.Printf("Error occurred with walking the AST: %s\n", err)
	}
	if len(headingPost) == 0 {
		// log.Printf("The following document [%s] doesn't contain a top level heading.\n", filePath)
		return "empty"
	} else if len(headingPost) > 1 {
		// log.Printf("The following document [%s] contains multiple header.\n", filePath)
		return "mult"
	} else {
		return strings.TrimSpace(headingPost[0])
	}
}
func read_subs(n ast.Node, src []byte) string {
	if t, ok := n.(*ast.Text); ok {
		return t.Value.Str(src)
	}
	if n.ChildCount() == 0 {
		return ""
	}
	builder := strings.Builder{}

	for i := range n.Children() {
		builder.WriteString(read_subs(i, src))
	}
	return builder.String()
}
