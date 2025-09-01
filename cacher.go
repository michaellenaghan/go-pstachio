package pstachio

import (
	"sync"

	"github.com/michaellenaghan/go-pstachio/parser"
	"github.com/michaellenaghan/go-pstachio/renderer"
)

// NewCacher wraps an existing loader with a parsed-template cache.
// This operates at the LoaderFunc level since caching happens after parsing.
func NewCacher(resolveAndLoadAndParse renderer.ResolveAndLoadAndParseFunc) renderer.ResolveAndLoadAndParseFunc {
	var mu sync.RWMutex

	nameCache := make(map[string]string)
	templateCache := make(map[string]*parser.TemplateNode)

	return func(unresolvedName, resolvedParentName string) (string, *parser.TemplateNode, error) {
		mu.RLock()
		if resolvedName, ok := nameCache[unresolvedName+"::"+resolvedParentName]; ok {
			if templateNode, ok := templateCache[resolvedName]; ok {
				mu.RUnlock()
				return resolvedName, templateNode, nil
			}
		}
		mu.RUnlock()

		resolvedName, templateNode, err := resolveAndLoadAndParse(unresolvedName, resolvedParentName)
		if err != nil {
			return "", nil, err
		}

		mu.Lock()
		nameCache[unresolvedName+"::"+resolvedParentName] = resolvedName
		templateCache[resolvedName] = templateNode
		mu.Unlock()

		return resolvedName, templateNode, nil
	}
}
