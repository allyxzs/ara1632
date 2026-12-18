package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoSummary(t *testing.T) {
	res := Demo()
	if res.Summary.Count != 5 {
		t.Fatalf("count=%d", res.Summary.Count)
	}
	if math.Abs(res.Summary.Average-1010.2) > 0.01 {
		t.Fatalf("average=%v want 1010.2", res.Summary.Average)
	}
	if res.Summary.Top != "Morning" || res.Summary.Lowest != "Night" {
		t.Fatalf("top=%s lowest=%s", res.Summary.Top, res.Summary.Lowest)
	}
}

func TestClasses(t *testing.T) {
	if ClassIndex(1015) != 0 || ClassIndex(1005) != 1 || ClassIndex(1005-1) != 2 {
		t.Fatal("class thresholds")
	}
}

func TestAnalyzeExampleAndInvalid(t *testing.T) {
	data, err := os.ReadFile("exemplo/exemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Analyze(data); err != nil {
		t.Fatal(err)
	}
	if _, err := Analyze([]byte(`{"items":[]}`)); err == nil {
		t.Fatal("expected error on empty items")
	}
	if _, err := Analyze([]byte(`not json`)); err == nil {
		t.Fatal("expected error on invalid JSON")
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "I18N_START"} {
		if !strings.Contains(PageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	// each i18n key appears exactly 3 times (en/pt/es dictionaries)
	for _, key := range []string{"title", "slogan", "demo", "analyze", "disclaimer", "class_high", "f1"} {
		if c := strings.Count(PageHTML, `"`+key+`":`); c != 3 {
			t.Fatalf("key %s appears %d times, want 3", key, c)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() {
		t.Fatal("chart not deterministic")
	}
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != ChartSVG() {
		t.Fatal("assets/grafico.svg differs from generated chart")
	}
}
