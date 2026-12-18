package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

const Agent = "ara1632"
const Port = 16320
const Verb = "log"
const ScoreUnit = "hPa"

var FieldKeys = []string{"temp_c", "pressure_hpa", "humidity_pct"}

type Item struct {
	Name       string    `json:"name"`
	Group      string    `json:"group"`
	Values     []float64 `json:"values"`
	Score      float64   `json:"score"`
	ClassIndex int       `json:"class_index"`
}

type Summary struct {
	Count       int     `json:"count"`
	Average     float64 `json:"average"`
	Top         string  `json:"top"`
	TopScore    float64 `json:"top_score"`
	Lowest      string  `json:"lowest"`
	LowestScore float64 `json:"lowest_score"`
	TotalThird  float64 `json:"total_third"`
	Groups      int     `json:"groups"`
}

type Result struct {
	Items   []Item          `json:"items"`
	Summary Summary         `json:"summary"`
	Input   json.RawMessage `json:"input,omitempty"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func ScoreOf(v []float64) float64 {
	for len(v) < 4 {
		v = append(v, 1)
	}
	return v[1]
}

func ClassIndex(score float64) int {
	if score >= 1015 {
		return 0
	}
	if score >= 1005 {
		return 1
	}
	return 2
}

var classNames = map[string][3]string{
	"en": {"high pressure", "settled", "low pressure"},
	"pt": {"alta pressão", "estável", "baixa pressão"},
	"es": {"alta presión", "estable", "baja presión"},
}

func Analyze(input []byte) (*Result, error) {
	var doc struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(input, &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(doc.Items) == 0 {
		return nil, fmt.Errorf("no items")
	}
	res := &Result{Input: json.RawMessage(input)}
	groups := map[string]bool{}
	var sum, totalThird float64
	for _, raw := range doc.Items {
		var name, group string
		if err := json.Unmarshal(raw["name"], &name); err != nil || name == "" {
			return nil, fmt.Errorf("item without name")
		}
		_ = json.Unmarshal(raw["group"], &group)
		if group == "" {
			group = "general"
		}
		vals := make([]float64, len(FieldKeys))
		for i, k := range FieldKeys {
			if err := json.Unmarshal(raw[k], &vals[i]); err != nil {
				return nil, fmt.Errorf("item %s: missing numeric field %s", name, k)
			}
		}
		if vals[len(vals)-1] == 0 && (Verb == "cultures" || Verb == "growth") {
			return nil, fmt.Errorf("item %s: days must be > 0", name)
		}
		score := round2(ScoreOf(vals))
		res.Items = append(res.Items, Item{Name: name, Group: group, Values: vals, Score: score, ClassIndex: ClassIndex(score)})
		groups[group] = true
		sum += score
		totalThird += vals[2]
	}
	sorted := append([]Item(nil), res.Items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Score > sorted[j].Score })
	res.Summary = Summary{
		Count: len(res.Items), Average: round2(sum / float64(len(res.Items))),
		Top: sorted[0].Name, TopScore: sorted[0].Score,
		Lowest: sorted[len(sorted)-1].Name, LowestScore: sorted[len(sorted)-1].Score,
		TotalThird: round2(totalThird), Groups: len(groups),
	}
	return res, nil
}

const DemoJSON = `{"items": [{"name": "Morning", "group": "reading", "temp_c": 18, "pressure_hpa": 1018, "humidity_pct": 62}, {"name": "Midday", "group": "reading", "temp_c": 24, "pressure_hpa": 1015, "humidity_pct": 48}, {"name": "Afternoon", "group": "reading", "temp_c": 27, "pressure_hpa": 1010, "humidity_pct": 41}, {"name": "Evening", "group": "reading", "temp_c": 21, "pressure_hpa": 1006, "humidity_pct": 55}, {"name": "Night", "group": "reading", "temp_c": 17, "pressure_hpa": 1002, "humidity_pct": 68}]}`

func Demo() *Result {
	res, err := Analyze([]byte(DemoJSON))
	if err != nil {
		panic(err)
	}
	return res
}

func DemoText(lang string) string {
	names := map[string]string{"en": "Weather Station Notebook", "pt": "Caderno da Estação Meteorológica", "es": "Cuaderno de la Estación Meteorológica"}
	name, ok := names[lang]
	if !ok {
		lang, name = "en", names["en"]
	}
	res := Demo()
	out := fmt.Sprintf("ARA 1632 — %s (demo, 2026-12-18)\n", name)
	for _, it := range res.Items {
		out += fmt.Sprintf("- %-18s %9.2f %-5s %s\n", it.Name, it.Score, ScoreUnit, classNames[lang][it.ClassIndex])
	}
	out += fmt.Sprintf("%d entries · average %.2f · top %s · lowest %s\n", res.Summary.Count, res.Summary.Average, res.Summary.Top, res.Summary.Lowest)
	return out
}
