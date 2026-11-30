package cli

import "strings"

// The symbols of the help tree, which join a command to the commands under it.
const (
	treeLine   = "┃ "
	treeSplit  = "┣╸"
	treeCorner = "┗╸"
	treeSpace  = "  "
)

// STreeNode is one entry of the help tree: a title, the lines below it and the entries under it.
type STreeNode struct {
	Title    string
	Body     []string
	Children []STreeNode
}

// FormatTree returns the node with its children drawn as a tree.
func FormatTree(node STreeNode) string {
	var builder strings.Builder
	writeNode(&builder, node, "", "")
	return builder.String()
}

// writeNode writes the title after prefix, and the body and children after indent.
func writeNode(builder *strings.Builder, node STreeNode, prefix string, indent string) {
	builder.WriteString(prefix)
	builder.WriteString(node.Title)
	builder.WriteRune('\n')

	for _, line := range node.Body {
		var margin = treeSpace
		if len(node.Children) > 0 {
			margin = treeLine
		}
		builder.WriteString(strings.TrimRight(indent+margin+line, " "))
		builder.WriteRune('\n')
	}

	for i, child := range node.Children {
		if i == len(node.Children)-1 {
			writeNode(builder, child, indent+treeCorner, indent+treeSpace)
		} else {
			writeNode(builder, child, indent+treeSplit, indent+treeLine)
		}
	}
}
