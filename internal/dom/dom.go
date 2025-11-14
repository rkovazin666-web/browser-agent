package dom

import (
	"strings"

	"golang.org/x/net/html"
)

type Element struct {
	Tag       string `json:"tag"`
	Text      string `json:"text"`
	Clickable bool   `json:"clickable"`
	Aria      string `json:"aria,omitempty"`
	CSSPath   string `json:"css_path,omitempty"`
}

func Reduce(htmlStr string) ([]Element, error) {
	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var result []Element
	var path []int

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			path = append(path, childIndex(n))

			el := Element{
				Tag:       n.Data,
				Text:      extractText(n),
				Clickable: isClickable(n),
				Aria:      getAttr(n, "aria-label"),
				CSSPath:   buildCSSPath(n),
			}
			result = append(result, el)
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}

		if len(path) > 0 {
			path = path[:len(path)-1]
		}
	}

	walk(doc)
	return result, nil
}

func extractText(n *html.Node) string {
	var text string
	var f func(*html.Node)
	f = func(node *html.Node) {
		if node.Type == html.TextNode {
			t := strings.TrimSpace(node.Data)
			if t != "" {
				text += t + " "
			}

		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return strings.TrimSpace(text)
}

func isClickable(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}

	clickables := []string{"a", "button", "input", "summary"}
	for _, tag := range clickables {
		if n.Data == tag {
			return true
		}
	}
	if getAttr(n, "role") == "button" {
		return true
	}
	return false
}

func getAttr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func buildCSSPath(n *html.Node) string {
	if n == nil {
		return ""
	}
	var parts []string
	for node := n; node != nil && node.Type == html.ElementNode; node = node.Parent {
		selector := node.Data
		id := getAttr(node, "id")
		if id != "" {
			selector += "#" + id
			parts = append(parts, selector)
			break
		}
		class := getAttr(node, "class")
		if class != "" {
			classes := strings.Fields(class)
			selector += "." + strings.Join(classes, ".")
		}
		parts = append(parts, selector)
	}
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return strings.Join(parts, " ")
}

func childIndex(n *html.Node) int {
	i := 0
	for prev := n.PrevSibling; prev != nil; prev = prev.PrevSibling {
		i++
	}
	return i
}
