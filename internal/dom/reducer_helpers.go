package dom

import (
	"strings"

	"golang.org/x/net/html"
)

func getAttrValue(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func getClasses(n *html.Node) []string {
	classAttr := getAttrValue(n, "class")
	if classAttr == "" {
		return nil
	}
	return strings.Fields(classAttr)
}

func getID(n *html.Node) string {
	return getAttrValue(n, "id")
}

func isVisibleText(t string) bool {
	t = strings.TrimSpace(t)
	if t == "" {
		return false
	}
	// фильтруем технический мусор
	if len(t) < 2 {
		return false
	}
	return true
}

func isClickableTag(tag string) bool {
	switch tag {
	case "button", "a", "summary", "input":
		return true
	}
	return false
}
