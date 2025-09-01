package pstachio

import (
	"io"

	"github.com/michaellenaghan/go-pstachio/loader"
	"github.com/michaellenaghan/go-pstachio/parser"
	"github.com/michaellenaghan/go-pstachio/renderer"
)

//
// EngineOption
//

// EngineOption configures engine behavior
type EngineOption func(*engineConfig)

type engineConfig struct {
	// Resolver/Loader Stuff
	loaderConfig *loader.LoaderConfig
	// Lexer/Parser Stuff
	parserConfig *parser.ParserConfig
	// Renderer Stuff
	rendererConfig *renderer.RendererConfig
}

// --- Resolver/Loader Stuff

// WithFileLoader configures the engine to load templates from the filesystem
func WithFileLoader(dir string) EngineOption {
	return WithLoaderConfig(loader.NewFileLoader(dir))
}

// WithMemoryLoader configures the engine to load templates from memory
func WithMemoryLoader(templates map[string]string) EngineOption {
	return WithLoaderConfig(loader.NewMemoryLoader(templates))
}

// WithLoaderConfig configures the engine with a custom loader configuration
func WithLoaderConfig(loaderConfig loader.LoaderConfig) EngineOption {
	return func(cfg *engineConfig) {
		cfg.loaderConfig = &loaderConfig
		cfg.rendererConfig.ResolveAndLoadAndParseFunc = makeResolverLoaderParserFunc(*cfg.loaderConfig, *cfg.parserConfig)
	}
}

// --- Lexer/Parser Stuff

// WithDelimiters configures custom template delimiters
func WithDelimiters(open, close string) EngineOption {
	return func(cfg *engineConfig) {
		cfg.parserConfig.OpenDelim = open
		cfg.parserConfig.CloseDelim = close
	}
}

// --- Resolver/Loader/Lexer/Parser Stuff

// WithCacher enables parsed template caching
func WithCacher() EngineOption {
	return func(cfg *engineConfig) {
		cfg.rendererConfig.ResolveAndLoadAndParseFunc = NewCacher(cfg.rendererConfig.ResolveAndLoadAndParseFunc)
	}
}

//
// Engine
//

type Engine struct {
	rendererConfig renderer.RendererConfig
}

// NewEngine creates a new template engine with options
func NewEngine(opts ...EngineOption) *Engine {
	// Default loader config
	lc := loader.NewFileLoader(".")
	// Default parser config
	pc := parser.ParserConfig{}
	// Default renderer config
	rc := renderer.RendererConfig{}

	rc.ResolveAndLoadAndParseFunc = makeResolverLoaderParserFunc(lc, pc)

	cfg := &engineConfig{
		loaderConfig:   &lc,
		parserConfig:   &pc,
		rendererConfig: &rc,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	engine := &Engine{
		rendererConfig: *cfg.rendererConfig,
	}

	return engine
}

func (e *Engine) Execute(w io.Writer, unresolvedName string, val any) error {
	err := e.rendererConfig.Render(w, unresolvedName, val)
	if err != nil {
		return err
	}
	return nil
}

//
// Helpers
//

// makeResolverLoaderParserFunc completes the loader pipeline by providing
// defaults for missing components.
func makeResolverLoaderParserFunc(loaderConfig loader.LoaderConfig, parserConfig parser.ParserConfig) renderer.ResolveAndLoadAndParseFunc {
	return func(unresolvedName, resolvedParentName string) (string, *parser.TemplateNode, error) {
		resolvedName, err := loaderConfig.Resolve(unresolvedName, resolvedParentName)
		if err != nil {
			return "", nil, err
		}

		templateString, err := loaderConfig.Load(resolvedName)
		if err != nil {
			return "", nil, err
		}

		templateNode, err := parserConfig.Parse(unresolvedName, templateString)
		if err != nil {
			return "", nil, err
		}

		return resolvedName, templateNode, nil
	}
}
