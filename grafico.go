package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

func ChartSVG() string {
	res := Demo()
	mx := 0.0
	for _, it := range res.Items {
		mx = math.Max(mx, math.Abs(it.Score))
	}
	if mx == 0 {
		mx = 1
	}
	var b strings.Builder
	h := 90 + len(res.Items)*56
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"860\" height=\"%d\" viewBox=\"0 0 860 %d\">", h, h)
	fmt.Fprintf(&b, "<rect width=\"860\" height=\"%d\" fill=\"#0a1120\"/>", h)
	b.WriteString("<text x=\"24\" y=\"42\" fill=\"#ffffff\" font-size=\"24\" font-weight=\"bold\" font-family=\"sans-serif\">ARA 1632 — Weather Station Notebook</text>")
	fmt.Fprintf(&b, "<text x=\"560\" y=\"42\" fill=\"#e879f9\" font-size=\"17\" font-family=\"sans-serif\">Pressure</text>")
	for i, it := range res.Items {
		w := math.Max(8, math.Abs(it.Score)/mx*520)
		y := 70 + i*56
		color := "#e879f9"
		if i%2 == 1 {
			color = "#38bdf8"
		}
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" fill=\"#dbe7ff\" font-size=\"17\" font-family=\"sans-serif\">%s</text>", y+22, it.Name)
		fmt.Fprintf(&b, "<rect x=\"230\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"15\" fill=\"%s\"/>", y, w, color)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" fill=\"#ffffff\" font-size=\"16\" font-family=\"sans-serif\">%.2f hPa</text>", int(math.Round(242+w)), y+22, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func WriteChart(path string) error {
	if path == "" || path == "-" {
		fmt.Print(ChartSVG())
		return nil
	}
	return os.WriteFile(path, []byte(ChartSVG()), 0o644)
}
