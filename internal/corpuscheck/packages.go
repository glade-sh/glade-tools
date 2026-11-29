package corpuscheck

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// PackageConfigEnv names the environment variable the CLI falls back to when
// --package-config is not given.
const PackageConfigEnv = "GLADE_CORPUS_PACKAGE_CONFIG"

// PackageConfig lists corpus-specific package markers that are kept out of
// source. All values are compared case-insensitively.
type PackageConfig struct {
	// Namespaces are package namespaces; "<ns>." and "<ns>__" are treated as
	// package-source references.
	Namespaces []string `json:"namespaces"`
	// PackageSourceMarkers are exact namespace-qualified substrings.
	PackageSourceMarkers []string `json:"packageSourceMarkers"`
	// PackageSourceNames are class names whose source lives in a missing package.
	PackageSourceNames []string `json:"packageSourceNames"`
}

// Classifier classifies diagnostics using the public rules plus optional
// package-specific markers. The zero value applies only the public rules.
type Classifier struct {
	namespaces           []string
	packageSourceMarkers []string
	packageSourceNames   map[string]bool
}

// NewClassifier builds a classifier from a parsed config.
func NewClassifier(config PackageConfig) Classifier {
	c := Classifier{packageSourceNames: map[string]bool{}}
	for _, ns := range config.Namespaces {
		if ns = strings.ToLower(strings.TrimSpace(ns)); ns != "" {
			c.namespaces = append(c.namespaces, ns)
		}
	}
	for _, marker := range config.PackageSourceMarkers {
		if marker = strings.ToLower(strings.TrimSpace(marker)); marker != "" {
			c.packageSourceMarkers = append(c.packageSourceMarkers, marker)
		}
	}
	for _, name := range config.PackageSourceNames {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			c.packageSourceNames[name] = true
		}
	}
	return c
}

// LoadClassifier reads a package-config JSON file. An empty path yields the
// public-only classifier; a missing or invalid file is an error.
func LoadClassifier(path string) (Classifier, error) {
	if strings.TrimSpace(path) == "" {
		return Classifier{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Classifier{}, fmt.Errorf("--package-config: %w", err)
	}
	var config PackageConfig
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Classifier{}, fmt.Errorf("--package-config %s: %w", path, err)
	}
	return NewClassifier(config), nil
}

func (c Classifier) mentionsNamespace(text string) bool {
	for _, ns := range c.namespaces {
		if strings.Contains(text, ns+".") || strings.Contains(text, ns+"__") {
			return true
		}
	}
	return false
}
