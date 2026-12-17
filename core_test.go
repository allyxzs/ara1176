package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDemoGuide(t *testing.T) {
	s, err := Analyze(DemoRequests())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 8 || len(s.Heat) != 12 {
		t.Fatalf("count/heat: %d %d", s.Count, len(s.Heat))
	}
	if s.Score != 67 { // 8 of 12 cells covered
		t.Fatalf("score %d", s.Score)
	}
	if s.Items[0].Value < s.Items[len(s.Items)-1].Value {
		t.Fatal("recommendations not ranked")
	}
}
func TestLevels(t *testing.T) {
	if Level(90) != "mapped" || Level(50) != "growing" || Level(10) != "sparse" {
		t.Fatal("levels")
	}
}
func TestErrors(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze([]Request{{"moon", "focus", 5}}); err == nil {
		t.Fatal("bad context should fail")
	}
	if _, err := Analyze([]Request{{"work", "focus", 99}}); err == nil {
		t.Fatal("bad intensity should fail")
	}
}
func TestExampleFile(t *testing.T) {
	raw, err := os.ReadFile("exemplo/pedidos.json")
	if err != nil {
		t.Fatal(err)
	}
	var req guideRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatal(err)
	}
	s, err := Analyze(req.Requests)
	if err != nil || s.Count != 8 {
		t.Fatalf("example: %v %d", err, s.Count)
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG(DemoRequests()) != ChartSVG(DemoRequests()) {
		t.Fatal("chart not deterministic")
	}
}
