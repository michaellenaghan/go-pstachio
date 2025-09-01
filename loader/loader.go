package loader

// LoaderConfig represents a configurable template loading pipeline with optional components
type LoaderConfig struct {
	// ResolveFunc converts an unresolved template name to a resolved name (optional)
	ResolveFunc func(unresolvedName, resolvedParentName string) (resolvedName string, err error)

	// LoadFunc retrieves the template content for a resolved name (optional)
	LoadFunc func(resolvedName string) (templateString string, err error)
}

func (lc *LoaderConfig) Resolve(unresolvedName, resolvedParentName string) (resolvedName string, err error) {
	if lc.ResolveFunc == nil {
		return unresolvedName, nil
	}
	return lc.ResolveFunc(unresolvedName, resolvedParentName)
}

func (lc *LoaderConfig) Load(resolvedName string) (templateString string, err error) {
	if lc.LoadFunc == nil {
		return "", nil
	}
	return lc.LoadFunc(resolvedName)
}
