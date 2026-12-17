package main

import (
	"fmt"
	"math"
	"sort"
)

type Request struct {
	Context   string `json:"context"`
	Need      string `json:"need"`
	Intensity int    `json:"intensity"`
}
type KPI struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type Item struct {
	Name   string  `json:"name"`
	Tag    string  `json:"tag"`
	Value  float64 `json:"value"`
	Detail string  `json:"detail"`
}
type HeatCell struct {
	Context string `json:"context"`
	Need    string `json:"need"`
	Value   int    `json:"value"`
}
type Summary struct {
	Count int        `json:"count"`
	Score int        `json:"score"`
	Level string     `json:"level"`
	KPIs  []KPI      `json:"kpis"`
	Items []Item     `json:"items"`
	Tips  []string   `json:"tips"`
	Heat  []HeatCell `json:"heat"`
}

var Contexts = []string{"work", "school", "home"}
var Needs = []string{"focus", "sensory", "communication", "routine"}

// Catalog of practical accommodations per context/need cell.
var Catalog = map[string][]string{
	"work/focus":            {"chunk_tasks", "quiet_corner"},
	"work/sensory":          {"noise_reduction", "low_light"},
	"work/communication":    {"written_instructions", "predictable_agenda"},
	"work/routine":          {"visual_schedule", "transition_warning"},
	"school/focus":          {"chunk_tasks", "stim_breaks"},
	"school/sensory":        {"quiet_corner", "noise_reduction"},
	"school/communication":  {"written_instructions", "checkin_buddy"},
	"school/routine":        {"visual_schedule", "predictable_agenda"},
	"home/focus":            {"chunk_tasks", "clear_roles"},
	"home/sensory":          {"low_light", "quiet_corner"},
	"home/communication":    {"clear_roles", "checkin_buddy"},
	"home/routine":          {"visual_schedule", "transition_warning"},
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
func Level(score int) string {
	if score >= 66 {
		return "mapped"
	}
	if score >= 34 {
		return "growing"
	}
	return "sparse"
}
func DemoRequests() []Request {
	return []Request{
		{"work", "sensory", 9}, {"work", "communication", 7}, {"work", "focus", 6},
		{"school", "routine", 8}, {"school", "focus", 7}, {"home", "sensory", 6},
		{"home", "routine", 5}, {"school", "communication", 6},
	}
}
func Analyze(reqs []Request) (Summary, error) {
	if len(reqs) == 0 {
		return Summary{}, fmt.Errorf("no requests")
	}
	heat := map[string]int{}
	prio := map[string]int{}
	tagOf := map[string]string{}
	for _, r := range reqs {
		if !contains(Contexts, r.Context) {
			return Summary{}, fmt.Errorf("unknown context %s", r.Context)
		}
		if !contains(Needs, r.Need) {
			return Summary{}, fmt.Errorf("unknown need %s", r.Need)
		}
		if r.Intensity < 1 || r.Intensity > 10 {
			return Summary{}, fmt.Errorf("intensity must be 1-10")
		}
		heat[r.Context+"/"+r.Need] += r.Intensity
		for _, s := range Catalog[r.Context+"/"+r.Need] {
			prio[s] += r.Intensity
			tagOf[s] = r.Context
		}
	}
	cells := []HeatCell{}
	covered, topVal := 0, 0
	topCell := ""
	for _, c := range Contexts {
		for _, nd := range Needs {
			v := heat[c+"/"+nd]
			cells = append(cells, HeatCell{c, nd, v})
			if v > 0 {
				covered++
			}
			if v > topVal {
				topVal, topCell = v, c+"/"+nd
			}
		}
	}
	score := int(math.Round(float64(covered) / 12 * 100))
	items := []Item{}
	for name, p := range prio {
		items = append(items, Item{Name: name, Tag: tagOf[name], Value: float64(p),
			Detail: fmt.Sprintf("priority %d", p)})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Value != items[j].Value {
			return items[i].Value > items[j].Value
		}
		return items[i].Name < items[j].Name
	})
	tips := []string{"try_one", "share_plan", "review_week"}
	if covered < 12 {
		tips = append(tips, "adjust_context")
	}
	return Summary{
		Count: len(reqs), Score: score, Level: Level(score),
		KPIs: []KPI{{"k_count", fmt.Sprint(len(reqs))},
			{"k_cells", fmt.Sprintf("%d/12", covered)},
			{"k_top", topCell}},
		Items: items, Tips: tips, Heat: cells,
	}, nil
}
