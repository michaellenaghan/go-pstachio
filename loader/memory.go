package loader

// NewMemoryLoader creates a loader config that serves templates from memory.
func NewMemoryLoader(templates map[string]string) LoaderConfig {
	return LoaderConfig{
		ResolveFunc: nil, // No resolution needed for memory templates
		LoadFunc: func(resolvedName string) (string, error) {
			template, ok := templates[resolvedName]
			if !ok {
				return "", nil
			}
			return template, nil
		},
	}
}
