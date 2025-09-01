package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/michaellenaghan/go-pstachio/lexer"
)

func flags(node Node) string {
	// Only used for debugging.
	flags := []string{}
	flags = append(flags, strconv.Itoa(node.Line()))
	if node.SkipLine() {
		flags = append(flags, "SkipLine")
	}
	if len(flags) > 0 {
		return "[" + strings.Join(flags, ",") + "]"
	}
	return ""
}

func setFlags(node *TemplateNode) {
	setLines(node, 1)

	lines := groupNodes(flattenNodes(node.nodes))

	setSkips(lines)
}

func flattenNodes(nodes []Node) []Node {
	var flat []Node
	for _, node := range nodes {
		switch n := node.(type) {
		case *SectionNode:
			flat = append(flat, n.start)
			flat = append(flat, flattenNodes(n.body.nodes)...)
			flat = append(flat, n.end)
		case *SectionInvertedNode:
			flat = append(flat, n.start)
			flat = append(flat, flattenNodes(n.body.nodes)...)
			flat = append(flat, n.end)
		default:
			flat = append(flat, node)
		}
	}
	return flat
}

func groupNodes(nodes []Node) [][]Node {
	// Group nodes into lines.
	var lines [][]Node

	var currentLine []Node
	for _, node := range nodes {
		currentLine = append(currentLine, node)

		if textNode, ok := node.(*TextNode); ok && strings.HasSuffix(textNode.text, "\n") {
			lines = append(lines, currentLine)
			currentLine = nil
		}
	}
	if len(currentLine) > 0 {
		lines = append(lines, currentLine)
	}

	return lines
}

// --- Line Analysis ---

func setLines(node Node, line int) int {
	// Set logical (as opposed to physical) line numbers. (As you can see the
	// only thing that increments a logical line number is a newline at the
	// end of a text node.)
	switch n := node.(type) {
	case *CommentNode:
		n.line = line
	case *EOFNode:
		n.line = line
	case *PartialNode:
		n.line = line
		for _, n_ := range n.nodes {
			n_.setLine(line)
		}
	case *SectionNode:
		n.line = line
		n.start.line = line
		n.start.name.line = line
		n.body.line = line
		for _, n_ := range n.body.nodes {
			line = setLines(n_, line)
		}
		n.end.line = line
		n.end.name.line = line
	case *SectionInvertedNode:
		n.line = line
		n.start.line = line
		n.start.name.line = line
		n.body.line = line
		for _, n_ := range n.body.nodes {
			line = setLines(n_, line)
		}
		n.end.line = line
		n.end.name.line = line
	case *TemplateNode:
		n.line = line
		for _, n_ := range n.nodes {
			line = setLines(n_, line)
		}
	case *TextNode:
		n.line = line
		if strings.HasSuffix(n.text, "\n") {
			line = line + 1
		}
	case *VarNode:
		n.line = line
		n.name.line = line
	}
	return line
}

// --- Skip Analysis ---

func setSkips(lines [][]Node) {
	for _, line := range lines {
		if shouldSkipLine(line) {
			for _, node := range line {
				// Never skip EOF nodes.
				if _, ok := node.(*EOFNode); ok {
					continue
				}
				node.setSkipLine(true)
			}
		}
	}
}

func shouldSkipLine(line []Node) bool {
	// If a line only contains a) tags that don't produce output; and,
	// optionally, b) whitespace skip it. (If a line only contains whitespace
	// and no "tags that don't produce output" do *not* skip it.)
	shouldSkipLine := false
	for _, node := range line {
		switch n := node.(type) {
		case *CommentNode:
			// Comments don't produce output, so maybe skip
			shouldSkipLine = true
		case *EOFNode:
			// EOFs don't produce output, so maybe skip
			shouldSkipLine = true
		case *PartialNode:
			// Partials produce output, so definitely don't skip
			return false
		case *sectionEndNode:
			// Section ends don't produce output, so maybe skip
			shouldSkipLine = true
		case *sectionStartNode:
			// Section starts don't produce output, so maybe skip
			shouldSkipLine = true
		case *sectionStartInvertedNode:
			// Inverted section starts don't produce output, so maybe skip
			shouldSkipLine = true
		case *TextNode:
			if lexer.IsWhitespace(n.text) {
				// Whitespace, so maybe skip
				continue
			} else {
				// Not whitespace, so definitely don't skip
				return false
			}
		case *VarNode:
			// Variables produce output, so definitely don't skip
			return false
		default:
			panic(fmt.Errorf("unexpected node: %T", node))
		}
	}
	return shouldSkipLine
}
