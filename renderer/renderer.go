package renderer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/michaellenaghan/go-pstachio/parser"
)

// ResolveAndLoadAndParseFunc is the function signature used by the renderer
// to resolve template names, load template content, and parse the content into
// an AST
type ResolveAndLoadAndParseFunc func(unresolvedName, resolvedParentName string) (resolvedName string, templateNode *parser.TemplateNode, err error)

//
// RendererConfig
//

// RendererConfig represents configuration for rendering templates
type RendererConfig struct {
	ResolveAndLoadAndParseFunc ResolveAndLoadAndParseFunc
	// RenderFunc renders a template with the given val using the provided
	// resolve/load/parse function
	RenderFunc func(resolveAndLoadAndParseFunc ResolveAndLoadAndParseFunc, w io.Writer, unresolvedName string, val any) error
}

func (rc *RendererConfig) Render(w io.Writer, unresolvedName string, val any) error {
	if rc.RenderFunc == nil {
		if rc.ResolveAndLoadAndParseFunc == nil {
			r := New(func(unresolvedName, resolvedParentName string) (resolvedName string, templateNode *parser.TemplateNode, err error) {
				return "", nil, errors.New("expected RendererConfig.ResolveAndLoadAndParseFunc to not be nil")
			})
			return r.Render(w, unresolvedName, val)
		}
		r := New(rc.ResolveAndLoadAndParseFunc)
		return r.Render(w, unresolvedName, val)
	}
	return rc.RenderFunc(rc.ResolveAndLoadAndParseFunc, w, unresolvedName, val)
}

//
// Renderer
//

// Renderer renders templates
type Renderer struct {
	// Stack of (immutable) names.
	nameStack []string

	// Stack of (immutable) vals.
	valStack []any

	// The writer.
	w io.Writer

	// Everything written to the current output line so far. When a partial
	// begins rendering, the current line becomes the line prefix.
	line string

	// The prefix written at the start of every new line, so that each line
	// of a partial gets the same prefix as the line that included it. Empty
	// at the top level.
	linePrefix string

	resolveAndLoadAndParse ResolveAndLoadAndParseFunc
}

// New creates a new Renderer for the given resolve/load/parse function
func New(resolveAndLoadAndParse ResolveAndLoadAndParseFunc) *Renderer {
	p := &Renderer{
		resolveAndLoadAndParse: resolveAndLoadAndParse,
	}
	return p
}

func (r *Renderer) new(w io.Writer) *Renderer {
	// Copy the stacks because we don't want the new renderer to accidentally
	// affect the old one.
	nameStack := append([]string(nil), r.nameStack...)
	valStack := append([]any(nil), r.valStack...)

	r_ := &Renderer{
		nameStack:              nameStack,
		valStack:               valStack,
		resolveAndLoadAndParse: r.resolveAndLoadAndParse,
	}
	r_.setWriter(w)
	return r_
}

func (r *Renderer) Render(w io.Writer, unresolvedName string, val any) error {
	resolvedName, template, err := r.resolveAndLoadAndParse(unresolvedName, "")
	if err != nil {
		return err
	}

	r.pushResolvedTemplateName(resolvedName)
	r.pushVal(val)
	r.setWriter(w)

	err = r.renderTemplateNode(template)
	if err != nil {
		return err
	}

	return nil
}

// ---

func (r *Renderer) renderNode(node parser.Node) error {
	if node.SkipLine() {
		return nil
	}

	switch n := node.(type) {
	case *parser.CommentNode:
		return r.renderCommentNode(n)
	case *parser.EOFNode:
		return r.renderEOFNode(n)
	case *parser.PartialNode:
		return r.renderPartialNode(n)
	case *parser.SectionNode:
		return r.renderSectionNode(n)
	case *parser.SectionInvertedNode:
		return r.renderSectionInvertedNode(n)
	case *parser.TemplateNode:
		return r.renderTemplateNode(n)
	case *parser.TextNode:
		return r.renderTextNode(n)
	case *parser.VarNode:
		return r.renderVarNode(n)
	default:
		panic(fmt.Errorf("unexpected node: %T", node))
	}
}

// ---

func (r *Renderer) renderCommentNode(commentNode *parser.CommentNode) error {
	// Nothing to do.
	return nil
}

func (r *Renderer) renderEOFNode(eofNode *parser.EOFNode) error {
	// Nothing to do.
	return nil
}

func (r *Renderer) renderPartialNode(partialNode *parser.PartialNode) error {
	unresolvedName, err := r.renderPartialNodeName(partialNode)
	if err != nil {
		return err
	}

	resolvedName, template, err := r.resolveAndLoadAndParse(unresolvedName, r.peekResolvedTemplateName())
	if err != nil {
		return err
	}

	r.pushResolvedTemplateName(resolvedName)
	defer r.popResolvedTemplateName()

	// Everything rendered before this partial on the current output line
	// becomes the prefix of every line the partial renders. (The current
	// line already includes any enclosing partial's prefix, so nesting
	// composes.)
	savedLinePrefix := r.linePrefix
	r.linePrefix = r.line
	defer func() { r.linePrefix = savedLinePrefix }()

	err = r.renderNode(template)
	if err != nil {
		return err
	}

	return nil
}

func (r *Renderer) renderSectionNode(sectionNode *parser.SectionNode) error {
	vals := r.lookupValAsIterable(sectionNode.Names())
	for _, val := range vals {
		r.pushVal(val)
		for _, node := range sectionNode.Nodes() {
			err := r.renderNode(node)
			if err != nil {
				r.popVal()
				return err
			}
		}
		r.popVal()
	}
	return nil
}

func (r *Renderer) renderSectionInvertedNode(sectionInvertedNode *parser.SectionInvertedNode) error {
	vals := r.lookupValAsIterable(sectionInvertedNode.Names())
	if len(vals) == 0 {
		for _, node := range sectionInvertedNode.Nodes() {
			err := r.renderNode(node)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Renderer) renderTemplateNode(templateNode *parser.TemplateNode) error {
	for _, node := range templateNode.Nodes() {
		err := r.renderNode(node)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Renderer) renderTextNode(textNode *parser.TextNode) error {
	_, err := r.writeString(textNode.Text())
	return err
}

func (r *Renderer) renderVarNode(varNode *parser.VarNode) error {
	_, err := r.writeString(r.lookupValAsString(varNode.Names()))
	return err
}

// ---

func (r *Renderer) renderPartialNodeName(partialNode *parser.PartialNode) (string, error) {
	// Render name using a temporary renderer context (derived from the current
	// renderer context).
	b := &strings.Builder{}

	r_ := r.new(b)
	for _, node := range partialNode.Nodes() {
		err := r_.renderNode(node)
		if err != nil {
			return "", err
		}
	}

	return b.String(), nil
}

// --- Names

func (r *Renderer) peekResolvedTemplateName() string {
	if len(r.nameStack) == 0 {
		panic("unexpected peek")
	}
	return r.nameStack[len(r.nameStack)-1]
}

func (r *Renderer) popResolvedTemplateName() {
	if len(r.nameStack) == 0 {
		panic("unexpected pop")
	}
	r.nameStack = r.nameStack[:len(r.nameStack)-1]
}

func (r *Renderer) pushResolvedTemplateName(name string) {
	r.nameStack = append(r.nameStack, name)
}

// --- Vals

// lookupValAsIterable resolves names and adapts it for section iteration per Mustache rules.
func (r *Renderer) lookupValAsIterable(names []string) []any {
	val, ok := r.resolve(names)
	if !ok || val == nil {
		return nil
	}

	// Handle slices/arrays.
	rv := reflect.ValueOf(val)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		n := rv.Len()
		out := make([]any, n)
		for i := 0; i < n; i++ {
			out[i] = rv.Index(i).Interface()
		}
		return out
	}

	// Truthy scalar/object → one element slice.
	if truthy(val) {
		return []any{val}
	}
	return nil
}

// lookupValAsString resolves names and stringifies it per Mustache rules.
func (r *Renderer) lookupValAsString(names []string) string {
	val, ok := r.resolve(names)
	if !ok {
		return ""
	}
	switch v := val.(type) {
	case fmt.Stringer:
		return v.String()
	case bool, float32, float64, int, int32, int64, uint, uint32, uint64:
		return fmt.Sprint(v)
	case nil:
		return ""
	case string:
		return v
	default:
		// Only {{.}} should stringify composite values.
		if len(names) == 0 {
			b, err := json.Marshal(v)
			if err != nil {
				return ""
			}
			return string(b)
		}
		return ""
	}
}

// popVal removes the most recent val.
func (r *Renderer) popVal() {
	if len(r.valStack) == 0 {
		panic("unexpected pop")
	}
	r.valStack = r.valStack[:len(r.valStack)-1]
}

// pushVal adds a new val to the stack.
func (r *Renderer) pushVal(val any) {
	r.valStack = append(r.valStack, val)
}

// resolve looks up names in the environment stack.
// (This is a private method.)
func (r *Renderer) resolve(names []string) (any, bool) {
	// {{.}} → current val
	if len(names) == 0 {
		if len(r.valStack) == 0 {
			return nil, false
		}
		return r.valStack[len(r.valStack)-1], true
	}

	// For undotted (single) names, we only need to call lookupIn once.
	if len(names) == 1 {
		for i := len(r.valStack) - 1; i >= 0; i-- {
			val, ok := lookupIn(r.valStack[i], names)
			if ok {
				return val, true
			}
		}
		return nil, false
	}

	// For dotted names, we need to call lookupIn twice -- once with the
	// first name to find the right context, and then a second time with
	// the full name in the found context.
	firstName := []string{names[0]}
	for i := len(r.valStack) - 1; i >= 0; i-- {
		// Check if this context contains the first name
		if _, ok := lookupIn(r.valStack[i], firstName); ok {
			// Found the first name, now resolve the entire chain of names here
			return lookupIn(r.valStack[i], names)
		}
	}

	return nil, false
}

// --- Writer

func (r *Renderer) setWriter(w io.Writer) {
	r.w = w
}

func (r *Renderer) writeString(s string) (int, error) {
	written := 0
	for {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			break
		}

		n, err := io.WriteString(r.w, s[:i+1])
		written += n
		if err != nil {
			return written, err
		}
		r.line = ""

		if r.linePrefix != "" {
			n, err := io.WriteString(r.w, r.linePrefix)
			written += n
			if err != nil {
				return written, err
			}
			r.line = r.linePrefix
		}

		s = s[i+1:]
	}
	if s != "" {
		n, err := io.WriteString(r.w, s)
		written += n
		r.line += s
		if err != nil {
			return written, err
		}
	}
	return written, nil
}

//
// Helpers
//

// lookupIn resolves names inside a single val. It supports map[string]any
// and any map[string]T via reflection.
func lookupIn(val any, names []string) (any, bool) {
	cur := val
	for _, name := range names {
		switch m := cur.(type) {
		case map[string]any:
			val, found := m[name]
			if !found {
				return nil, false
			}
			cur = val
		default:
			// Reflective fallback for map[string]T
			rv := reflect.ValueOf(cur)
			if rv.Kind() == reflect.Map &&
				rv.Type().Key().Kind() == reflect.String {

				key := reflect.ValueOf(name)
				v := rv.MapIndex(key)
				if !v.IsValid() {
					return nil, false
				}
				cur = v.Interface()
			} else {
				return nil, false
			}
		}
	}
	return cur, true
}

// truthy implements Mustache truthiness.
func truthy(val any) bool {
	switch x := val.(type) {
	case bool:
		return x
	case float32:
		return x != 0
	case float64:
		return x != 0
	case int:
		return x != 0
	case int32:
		return x != 0
	case int64:
		return x != 0
	case nil:
		return false
	case string:
		return x != ""
	case uint:
		return x != 0
	case uint32:
		return x != 0
	case uint64:
		return x != 0
	}
	// slices are handled earlier; maps are truthy if not empty
	rv := reflect.ValueOf(val)
	switch rv.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice:
		return rv.Len() > 0
	}
	return true
}
