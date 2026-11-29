package corpuscheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPackageConfig() PackageConfig {
	return PackageConfig{
		Namespaces:           []string{"acme"},
		PackageSourceMarkers: []string{"acme.widgetdetail", "ACME.WidgetBase"},
		PackageSourceNames: []string{
			"WidgetLine", "WidgetBase", "WidgetAccess", "WidgetException",
			"MockWidgetGenerator", "IWidgetModel", "WidgetItem",
		},
	}
}

func testClassifier() Classifier {
	return NewClassifier(testPackageConfig())
}

func TestLoadClassifierReadsConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "packages.json")
	body := `{"namespaces":["Acme"],"packageSourceMarkers":["acme.widgetdetail"],"packageSourceNames":["WidgetBase"]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	classifier, err := LoadClassifier(path)
	if err != nil {
		t.Fatalf("LoadClassifier() error = %v", err)
	}
	diag := ClassifiedDiagnostic{Code: "GLADESEMA018", Message: `assigns x with acme.WidgetDetail`}
	if got := classifier.Classify(diag); got != "project-metadata-missing" {
		t.Fatalf("Classify() = %q, want project-metadata-missing", got)
	}
	named := ClassifiedDiagnostic{Code: "GLADESEMA006", Message: `method "m" constructs unknown type "WidgetBase"`}
	if got := classifier.Classify(named); got != "project-metadata-missing" {
		t.Fatalf("Classify(name) = %q, want project-metadata-missing", got)
	}
}

func TestLoadClassifierEmptyPathIsPublicOnly(t *testing.T) {
	classifier, err := LoadClassifier("")
	if err != nil {
		t.Fatal(err)
	}
	if len(classifier.namespaces) != 0 || len(classifier.packageSourceMarkers) != 0 || len(classifier.packageSourceNames) != 0 {
		t.Fatalf("empty path should yield no package markers: %+v", classifier)
	}
}

func TestLoadClassifierMissingFileIsError(t *testing.T) {
	_, err := LoadClassifier(filepath.Join(t.TempDir(), "absent.json"))
	if err == nil || !strings.Contains(err.Error(), "--package-config") {
		t.Fatalf("LoadClassifier() error = %v, want --package-config error", err)
	}
}

func TestLoadClassifierInvalidFileIsError(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"bad.json":     `{not json`,
		"unknown.json": `{"namespaces":[],"extra":1}`,
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadClassifier(path); err == nil {
			t.Fatalf("LoadClassifier(%s) succeeded, want error", name)
		}
	}
}

func TestCheckRejectsMissingPackageConfig(t *testing.T) {
	_, err := Check(t.Context(), Options{Root: "r", Glade: "g", OutDir: t.TempDir(), PackageConfig: filepath.Join(t.TempDir(), "absent.json")})
	if err == nil || !strings.Contains(err.Error(), "--package-config") {
		t.Fatalf("Check() error = %v, want --package-config error", err)
	}
}

func TestClassifyWithoutPackageConfigIgnoresPrivateStyleMarkers(t *testing.T) {
	for _, diag := range []ClassifiedDiagnostic{
		{Code: "GLADESEMA018", Message: `method "m" assigns x with acme.WidgetDetail`},
		{Code: "GLADESEMA013", Message: `method "m" reads unknown variable "acme__Setting__c"`},
		{Code: "GLADESEMA006", Message: `method "m" constructs unknown type "WidgetBase"`},
	} {
		if got := Classify(diag); got == "project-metadata-missing" {
			t.Fatalf("Classify(%q) = %q without config; private-style markers must not match", diag.Message, got)
		}
		if got := testClassifier().Classify(diag); got != "project-metadata-missing" {
			t.Fatalf("configured Classify(%q) = %q, want project-metadata-missing", diag.Message, got)
		}
	}
}

func TestPublicLibraryPrefixesNeedNoConfig(t *testing.T) {
	diag := ClassifiedDiagnostic{Code: "GLADESEMA006", Message: `method "m" constructs unknown type "fflib_Application"`}
	if got := Classify(diag); got != "project-metadata-missing" {
		t.Fatalf("Classify() = %q, want project-metadata-missing", got)
	}
}
