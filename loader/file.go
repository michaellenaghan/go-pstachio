package loader

import (
	"os"
	"path/filepath"
)

// NewFileLoader creates a loader config that resolves relative paths
// and loads templates from the given root directory.
func NewFileLoader(dir string) LoaderConfig {
	r, rerr := os.OpenRoot(dir)
	return LoaderConfig{
		ResolveFunc: func(unresolvedName, resolvedParentName string) (string, error) {
			if rerr != nil {
				return "", rerr
			}

			// Resolved names are relative to the root directory, because
			// LoadFunc reads them through an os.Root opened on dir.
			if resolvedParentName != "" {
				return filepath.Join(filepath.Dir(resolvedParentName), unresolvedName), nil
			} else {
				return filepath.Clean(unresolvedName), nil
			}
		},
		LoadFunc: func(resolvedName string) (string, error) {
			if rerr != nil {
				return "", rerr
			}

			template, err := r.ReadFile(resolvedName)
			if err != nil {
				if os.IsNotExist(err) {
					return "", nil
				}
				return "", err
			}

			return string(template), nil
		},
	}
}
