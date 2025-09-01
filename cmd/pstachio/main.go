package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/michaellenaghan/go-pstachio"
)

func main() {
	var (
		delimClose = flag.String("delim-close", "}}", "Closing delimiter for templates")
		delimOpen  = flag.String("delim-open", "{{", "Opening delimiter for templates")

		outputFile = flag.String("output", "", "Output file (default: stdout)")

		templateDir  = flag.String("template-dir", ".", "Directory to search for templates")
		templateFile = flag.String("template", "", "Template file to render (required)")

		valsFile = flag.String("vals", "", "JSON file containing template variables")
		valsStr  = flag.String("vals-str", "", "JSON string containing template variables")

		help = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "pstachio - A Mustache-like plain text template engine that supports vars in partial paths\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -template hello.pstachio -vals vals.json\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -template hello.pstachio -vals-str '{\"name\":\"World\"}'\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -template client.pstachio -vals clients.json -template-dir ./templates\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -template template.pstachio -vals data.json -delim-open '[[' -delim-close ']]'\n", os.Args[0])
	}

	flag.Parse()

	if *help || *templateFile == "" {
		flag.Usage()
		if *templateFile == "" {
			os.Exit(1)
		}
		return
	}

	// Create engine with file loader and options
	var engineOpts []pstachio.EngineOption
	if *delimOpen != "{{" || *delimClose != "}}" {
		engineOpts = append(engineOpts, pstachio.WithDelimiters(*delimOpen, *delimClose))
	}

	// Add file loader option
	engineOpts = append(engineOpts, pstachio.WithFileLoader(*templateDir))

	engine := pstachio.NewEngine(engineOpts...)

	// Load vals
	var vals interface{}
	if *valsFile != "" && *valsStr != "" {
		fmt.Fprintf(os.Stderr, "Error: cannot specify both -vals and -vals-str\n")
		os.Exit(1)
	}

	if *valsFile != "" {
		var err error
		vals, err = loadValsFromFile(*valsFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading vals file: %v\n", err)
			os.Exit(1)
		}
	} else if *valsStr != "" {
		var err error
		vals, err = loadValsFromString(*valsStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing vals string: %v\n", err)
			os.Exit(1)
		}
	} else {
		vals = map[string]interface{}{} // Empty vals
	}

	// Render template
	var output io.Writer = os.Stdout
	if *outputFile != "" {
		file, err := os.Create(*outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		output = file
	}

	err := engine.Execute(output, *templateFile, vals)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error rendering template: %v\n", err)
		os.Exit(1)
	}
}

// loadValsFromFile loads JSON vals from a file
func loadValsFromFile(valsFile string) (interface{}, error) {
	file, err := os.Open(valsFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	vals, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var result interface{}
	err = json.Unmarshal(vals, &result)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON file %s: %w", valsFile, err)
	}

	return result, nil
}

// loadValsFromString loads JSON vals from a string
func loadValsFromString(valsStr string) (interface{}, error) {
	var result interface{}
	err := json.Unmarshal([]byte(valsStr), &result)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON string: %w", err)
	}
	return result, nil
}
