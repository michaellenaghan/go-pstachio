package parser

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/michaellenaghan/go-pstachio/lexer"
)

//
// ParserConfig
//

// ParserConfig represents configuration for parsing templates
type ParserConfig struct {
	OpenDelim  string
	CloseDelim string
	// ParseFunc converts template content to an AST (optional - if nil, default parser will be used)
	ParseFunc func(openDelim, closeDelim, unresolvedName, templateString string) (*TemplateNode, error)
}

func (pc *ParserConfig) Parse(unresolvedName, templateString string) (*TemplateNode, error) {
	if pc.ParseFunc == nil {
		// Use unresolvedName for error messages since that's what the
		// user sees.
		if pc.OpenDelim == "" && pc.CloseDelim == "" {
			l := lexer.New(unresolvedName, templateString)
			p := New(l)
			return p.Parse()
		}
		l := lexer.NewWithDelimiters(pc.OpenDelim, pc.CloseDelim, unresolvedName, templateString)
		p := New(l)
		return p.Parse()
	}
	return pc.ParseFunc(pc.OpenDelim, pc.CloseDelim, unresolvedName, templateString)
}

//
// Parser
//

// Parser parses templates
type Parser struct {
	lexer *lexer.Lexer
}

// New creates a new parser for the given lexer
func New(lexer *lexer.Lexer) *Parser {
	p := &Parser{
		lexer: lexer,
	}
	return p
}

func (p *Parser) Parse() (*TemplateNode, error) {
	node, err := p.parseTemplate(p.lexer.NextToken())
	if err != nil {
		return nil, err
	}
	node.setFlags()
	return node, nil
}

// ---

func (p *Parser) parseBody(token lexer.Token) (*bodyNode, error) {
	nodes := []Node{}
	pos := p.lexer.Position()
	for {
		switch token.TokenType {
		case lexer.EOF:
			return nil, p.errUnexpectedToken(token)

		case lexer.OPEN_COMMENT:
			node, err := p.parseComment(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_PARTIAL:
			node, err := p.parsePartial(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_SECTION_END:
			p.lexer.SetPosition(token.Position)
			return &bodyNode{node: node{pos: pos}, nodes: nodes}, nil

		case lexer.OPEN_SECTION_START:
			node, err := p.parseSection(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)
		case lexer.OPEN_SECTION_START_INVERTED:
			node, err := p.parseSectionInverted(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_VAR:
			node, err := p.parseVar(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.TEXT:
			node, err := p.parseText(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		default:
			return nil, p.errUnexpectedToken(token)
		}

		token = p.lexer.NextToken()
	}
}

func (p *Parser) parseComment(token lexer.Token) (*CommentNode, error) {
	if token.TokenType != lexer.OPEN_COMMENT {
		return nil, p.errUnexpectedToken(token)
	}

	text := ""
	pos := token.Position
	for {
		token := p.lexer.NextTokenInTagWithText()
		switch token.TokenType {
		case lexer.CLOSE:
			return &CommentNode{
				node: node{pos: pos},
				text: text,
			}, nil
		case lexer.TEXT:
			text += token.Value
		default:
			return nil, p.errUnexpectedToken(token)
		}
	}
}

func (p *Parser) parseEOF(token lexer.Token) (*EOFNode, error) {
	if token.TokenType != lexer.EOF {
		return nil, p.errUnexpectedToken(token)
	}

	return &EOFNode{
		node: node{pos: token.Position},
	}, nil
}

func (p *Parser) parseName() (*nameNode, error) {
	// Legal Possibilities:
	//
	// * {{.}} => []
	// * {{somevar}} => ["somevar"]
	// * {{some.var}} => ["some", "var"]

	// Illegal Possibilities:
	//
	// * {{}} => error
	// * {{..}} => error
	// * {{.var}} => error
	// * {{some.}} => error
	// * {{some..var}} => error

	// So: DOT | ( NAME ( DOT NAME )* )

	const (
		EXPECT_CLOSE        int = iota // Stop
		EXPECT_DOT_OR_NAME             // Start
		EXPECT_DOT_OR_CLOSE            // Stop maybe
		EXPECT_NAME
	)

	names := []string{}
	pos := p.lexer.Position()
	state := EXPECT_DOT_OR_NAME
	for {
		token := p.lexer.NextTokenInTagWithName()
		switch state {
		case EXPECT_CLOSE:
			switch token.TokenType {
			case lexer.CLOSE:
				p.lexer.SetPosition(token.Position)
				return &nameNode{node: node{pos: pos}, names: names}, nil
			case lexer.DOT:
				return nil, p.errUnexpectedToken(token)
			case lexer.NAME:
				return nil, p.errUnexpectedToken(token)
			default:
				return nil, p.errUnexpectedToken(token)
			}

		case EXPECT_DOT_OR_NAME:
			switch token.TokenType {
			case lexer.CLOSE:
				return nil, p.errUnexpectedToken(token)
			case lexer.DOT:
				state = EXPECT_CLOSE
			case lexer.NAME:
				names = append(names, token.Value)
				state = EXPECT_DOT_OR_CLOSE
			default:
				return nil, p.errUnexpectedToken(token)
			}

		case EXPECT_DOT_OR_CLOSE:
			switch token.TokenType {
			case lexer.CLOSE:
				p.lexer.SetPosition(token.Position)
				return &nameNode{node: node{pos: pos}, names: names}, nil
			case lexer.DOT:
				state = EXPECT_NAME
			case lexer.NAME:
				return nil, p.errUnexpectedToken(token)
			default:
				return nil, p.errUnexpectedToken(token)
			}

		case EXPECT_NAME:
			switch token.TokenType {
			case lexer.CLOSE:
				return nil, p.errUnexpectedToken(token)
			case lexer.DOT:
				return nil, p.errUnexpectedToken(token)
			case lexer.NAME:
				names = append(names, token.Value)
				state = EXPECT_DOT_OR_CLOSE
			default:
				return nil, p.errUnexpectedToken(token)
			}

		default:
			panic(fmt.Errorf("unexpected state: %d", state))
		}
	}
}

func (p *Parser) parsePartial(token lexer.Token) (*PartialNode, error) {
	// Legal Possibilities:
	//
	// * {{>some/path.txt}}
	// * {{>{{some.var}}}}
	// * {{>some/{{some.var}}/path.txt}}

	// Illegal Possibilities:
	//
	// * {{>}} => error
	// * {{> }} => error

	// So: (TEXT | VAR)+

	const (
		EXPECT_TEXT_OR_VAR          int = iota // Start
		EXPECT_TEXT_OR_VAR_OR_CLOSE            // Stop maybe
	)

	if token.TokenType != lexer.OPEN_PARTIAL {
		return nil, p.errUnexpectedToken(token)
	}

	nodes := []Node{}
	pos := token.Position
	state := EXPECT_TEXT_OR_VAR
	for {
		token := p.lexer.NextTokenInTagWithTextOrVar()
		switch state {
		case EXPECT_TEXT_OR_VAR:
			switch token.TokenType {
			case lexer.CLOSE:
				return nil, p.errUnexpectedToken(token)
			case lexer.OPEN_VAR:
				node, err := p.parseVar(token)
				if err != nil {
					return nil, err
				}
				nodes = append(nodes, node)
				state = EXPECT_TEXT_OR_VAR_OR_CLOSE
			case lexer.TEXT:
				nodes = append(nodes, &TextNode{node: node{pos: token.Position}, text: token.Value})
				// Whitespace text nodes don't take us out of the "text or var"
				// state.
				if lexer.IsWhitespace(token.Value) {
					state = EXPECT_TEXT_OR_VAR
				} else {
					state = EXPECT_TEXT_OR_VAR_OR_CLOSE
				}
			default:
				return nil, p.errUnexpectedToken(token)
			}

		case EXPECT_TEXT_OR_VAR_OR_CLOSE:
			switch token.TokenType {
			case lexer.CLOSE:
				return &PartialNode{
					node:  node{pos: pos},
					nodes: nodes,
				}, nil
			case lexer.OPEN_VAR:
				node, err := p.parseVar(token)
				if err != nil {
					return nil, err
				}
				nodes = append(nodes, node)
			case lexer.TEXT:
				nodes = append(nodes, &TextNode{node: node{pos: token.Position}, text: token.Value})
			default:
				return nil, p.errUnexpectedToken(token)
			}

		default:
			panic(fmt.Errorf("unexpected state: %d", state))
		}
	}
}

func (p *Parser) parseSection(token lexer.Token) (*SectionNode, error) {
	start, err := p.parseSectionStart(token)
	if err != nil {
		return nil, err
	}

	body, err := p.parseBody(p.lexer.NextToken())
	if err != nil {
		return nil, err
	}

	end, err := p.parseSectionEnd(p.lexer.NextToken())
	if err != nil {
		return nil, err
	}

	if !nameEqual(start.name, end.name) {
		return nil, p.errUnexpectedName(end.name)
	}

	return &SectionNode{start: start, body: body, end: end}, nil
}

func (p *Parser) parseSectionInverted(token lexer.Token) (*SectionInvertedNode, error) {
	start, err := p.parseSectionStartInverted(token)
	if err != nil {
		return nil, err
	}

	body, err := p.parseBody(p.lexer.NextToken())
	if err != nil {
		return nil, err
	}

	end, err := p.parseSectionEnd(p.lexer.NextToken())
	if err != nil {
		return nil, err
	}

	if !nameEqual(start.name, end.name) {
		return nil, p.errUnexpectedName(end.name)
	}

	return &SectionInvertedNode{start: start, body: body, end: end}, nil
}

func (p *Parser) parseSectionEnd(token lexer.Token) (*sectionEndNode, error) {
	if token.TokenType != lexer.OPEN_SECTION_END {
		return nil, p.errUnexpectedToken(token)
	}

	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	token_ := p.lexer.NextTokenInTagWithName()
	if token_.TokenType != lexer.CLOSE {
		return nil, p.errUnexpectedToken(token_)
	}

	return &sectionEndNode{
		node: node{pos: token.Position},
		name: name,
	}, nil
}

func (p *Parser) parseSectionStart(token lexer.Token) (*sectionStartNode, error) {
	if token.TokenType != lexer.OPEN_SECTION_START {
		return nil, p.errUnexpectedToken(token)
	}

	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	token_ := p.lexer.NextTokenInTagWithName()
	if token_.TokenType != lexer.CLOSE {
		return nil, p.errUnexpectedToken(token_)
	}

	return &sectionStartNode{
		node: node{pos: token.Position},
		name: name,
	}, nil
}

func (p *Parser) parseSectionStartInverted(token lexer.Token) (*sectionStartInvertedNode, error) {
	if token.TokenType != lexer.OPEN_SECTION_START_INVERTED {
		return nil, p.errUnexpectedToken(token)
	}

	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	token_ := p.lexer.NextTokenInTagWithName()
	if token_.TokenType != lexer.CLOSE {
		return nil, p.errUnexpectedToken(token_)
	}

	return &sectionStartInvertedNode{
		node: node{pos: token.Position},
		name: name,
	}, nil
}

func (p *Parser) parseTemplate(token lexer.Token) (*TemplateNode, error) {
	nodes := []Node{}
	pos := p.lexer.Position()
	for {
		switch token.TokenType {
		case lexer.EOF:
			node_, err := p.parseEOF(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node_)
			return &TemplateNode{node: node{pos: pos}, nodes: nodes}, nil

		case lexer.OPEN_COMMENT:
			node, err := p.parseComment(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_PARTIAL:
			node, err := p.parsePartial(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_SECTION_END:
			return nil, p.errUnexpectedToken(token)

		case lexer.OPEN_SECTION_START:
			node, err := p.parseSection(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_SECTION_START_INVERTED:
			node, err := p.parseSectionInverted(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.OPEN_VAR:
			node, err := p.parseVar(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		case lexer.TEXT:
			node, err := p.parseText(token)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)

		default:
			return nil, p.errUnexpectedToken(token)
		}

		token = p.lexer.NextToken()
	}
}

func (p *Parser) parseText(token lexer.Token) (*TextNode, error) {
	if token.TokenType != lexer.TEXT {
		return nil, p.errUnexpectedToken(token)
	}

	return &TextNode{
		node: node{pos: token.Position},
		text: token.Value,
	}, nil
}

func (p *Parser) parseVar(token lexer.Token) (*VarNode, error) {
	if token.TokenType != lexer.OPEN_VAR {
		return nil, p.errUnexpectedToken(token)
	}

	name, err := p.parseName()
	if err != nil {
		return nil, err
	}

	token_ := p.lexer.NextTokenInTagWithName()
	if token_.TokenType != lexer.CLOSE {
		return nil, p.errUnexpectedToken(token_)
	}

	return &VarNode{
		node: node{pos: token.Position},
		name: name,
	}, nil
}

// ---

type NameError struct {
	name *nameNode
}

func (e NameError) Error() string {
	return fmt.Sprintf("unexpected name: %s at %s", e.Name(), e.Position())
}

func (e NameError) Name() string {
	return strings.Join(e.name.names, ".")
}

func (e NameError) Position() Position {
	return e.name.Position()
}

func (p *Parser) errUnexpectedName(name *nameNode) error {
	return NameError{name: name}
}

type TokenError struct {
	token lexer.Token
}

func (e TokenError) Error() string {
	if e.tokenHasInvisibleCharacters() {
		return fmt.Sprintf("unexpected token: %q at %s", e.Token(), e.Position())
	} else {
		return fmt.Sprintf("unexpected token: %s at %s", e.Token(), e.Position())
	}
}

func (e TokenError) Position() Position {
	return e.token.Position
}

func (e TokenError) Token() string {
	value := e.token.Value
	if e.token.TokenType == lexer.EOF || (e.token.TokenType == lexer.ILLEGAL && value == "") {
		value = "EOF"
	}
	return value
}

func (e TokenError) tokenHasInvisibleCharacters() bool {
	for _, r := range e.Token() {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

func (p *Parser) errUnexpectedToken(token lexer.Token) error {
	return TokenError{token: token}
}

//
// Node
//

type Node interface {
	// Logical line number, as opposed to the physical row in Position()
	// ("{{!\nA comment\n}} Hello, world!") is one logical line and three
	// physical rows.)
	Line() int
	setLine(val int)

	SkipLine() bool
	setSkipLine(val bool)

	Position() Position

	String() string
}

type node struct {
	line     int
	skipLine bool

	pos Position
}

func (n *node) Line() int {
	return n.line
}

func (n *node) setLine(val int) {
	n.line = val
}

func (n *node) SkipLine() bool {
	return n.skipLine
}

func (n *node) setSkipLine(val bool) {
	n.skipLine = val
}

func (n *node) Position() Position {
	return n.pos
}

//
// bodyNode
//

// ...
type bodyNode struct {
	node

	nodes []Node
}

func (n *bodyNode) String() string {
	var nodesStr []string
	for _, node := range n.nodes {
		nodesStr = append(nodesStr, node.String())
	}

	return "BODY" + flags(n) + "(" + strings.Join(nodesStr, ", ") + ")"
}

//
// CommentNode
//

// {{! This is a comment. }}
type CommentNode struct {
	node

	text string
}

func (n *CommentNode) String() string {
	return "COMMENT" + flags(n) + "(" + fmt.Sprintf("%q", n.text) + ")"
}

func (n *CommentNode) Text() string {
	return n.text
}

//
// EOFNode
//

type EOFNode struct {
	node
}

func (n *EOFNode) String() string {
	return "EOF" + flags(n) + "()"
}

//
// nameNode
//

// .
// some.var
type nameNode struct {
	node

	names []string
}

func (n *nameNode) String() string {
	name := strings.Join(n.names, ",")

	return "NAME" + flags(n) + "(" + name + ")"
}

//
// PartialNode
//

// {{>some/file.txt}}
// {{>some/{{some.var}}/file.txt}}
type PartialNode struct {
	node

	nodes []Node
}

func (n *PartialNode) Nodes() []Node {
	return n.nodes
}

func (n *PartialNode) String() string {
	var nodesStr []string
	for _, node := range n.nodes {
		nodesStr = append(nodesStr, node.String())
	}
	return "PARTIAL" + flags(n) + "(" + strings.Join(nodesStr, ", ") + ")"
}

//
// SectionNode
//

// {{#some.var}}...{{/some.var}}
type SectionNode struct {
	node

	start *sectionStartNode // {{#some.var}}
	body  *bodyNode         // ...
	end   *sectionEndNode   // {{/some.var}}
}

func (n *SectionNode) Names() []string {
	return n.start.name.names
}

func (n *SectionNode) Nodes() []Node {
	return n.body.nodes
}

func (n *SectionNode) String() string {
	return "SECTION" + flags(n) + "(" + n.start.String() + ", " + n.body.String() + ", " + n.end.String() + ")"
}

//
// SectionInvertedNode
//

// {{^some.var}}...{{/some.var}}
type SectionInvertedNode struct {
	node

	start *sectionStartInvertedNode // {{^some.var}}
	body  *bodyNode                 // ...
	end   *sectionEndNode           // {{/some.var}}
}

func (n *SectionInvertedNode) Names() []string {
	return n.start.name.names
}

func (n *SectionInvertedNode) Nodes() []Node {
	return n.body.nodes
}

func (n *SectionInvertedNode) String() string {
	return "SECTION_INVERTED" + flags(n) + "(" + n.start.String() + ", " + n.body.String() + ", " + n.end.String() + ")"
}

//
// sectionEndNode
//

// {{/some.var}}
type sectionEndNode struct {
	node

	name *nameNode
}

func (n *sectionEndNode) String() string {
	return "SECTION_END" + flags(n) + "(" + n.name.String() + ")"
}

//
// sectionStartNode
//

// {{#some.var}}
type sectionStartNode struct {
	node

	name *nameNode
}

func (n *sectionStartNode) String() string {
	return "SECTION_START" + flags(n) + "(" + n.name.String() + ")"
}

//
// sectionStartInvertedNode
//

// {{/some.var}}
type sectionStartInvertedNode struct {
	node

	name *nameNode
}

func (n *sectionStartInvertedNode) String() string {
	return "SECTION_START_INVERTED" + flags(n) + "(" + n.name.String() + ")"
}

//
// TemplateNode
//

// ...
type TemplateNode struct {
	node

	nodes []Node
}

func (n *TemplateNode) Nodes() []Node {
	return n.nodes
}

func (t *TemplateNode) setFlags() {
	setFlags(t)
}

func (n *TemplateNode) String() string {
	var nodesStr []string
	for _, node := range n.nodes {
		nodesStr = append(nodesStr, node.String())
	}

	return "TEMPLATE" + flags(n) + "(" + strings.Join(nodesStr, ", ") + ")"
}

//
// TextNode
//

type TextNode struct {
	node

	text string
}

func (n *TextNode) String() string {
	return "TEXT" + flags(n) + "(" + fmt.Sprintf("%q", n.text) + ")"
}

func (n *TextNode) Text() string {
	return n.text
}

//
// VarNode
//

// {{some.var}}
type VarNode struct {
	node

	name *nameNode
}

func (n *VarNode) Names() []string {
	return n.name.names
}

func (n *VarNode) String() string {
	return "VAR" + flags(n) + "(" + n.name.String() + ")"
}

//
// Position
//

type Position = lexer.Position

//
// Helpers
//

func nameEqual(a, b *nameNode) bool {
	if len(a.names) != len(b.names) {
		return false
	}
	for i := range a.names {
		if a.names[i] != b.names[i] {
			return false
		}
	}
	return true
}
