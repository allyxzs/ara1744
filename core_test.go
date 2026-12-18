
package main

import "testing"

func TestDemoValues(t *testing.T) {
	r, err := Analyze(Demo)
	if err != nil { t.Fatal(err) }
	want := []float64{7, 4800, 500, 0, 16, 100}
	for i, m := range r.Metrics {
		if m.V != want[i] { t.Errorf("metric %d = %v, want %v", i, m.V, want[i]) }
	}
	if r.Verdict != "steady" { t.Errorf("verdict %s", r.Verdict) }
	if r.Details[0].V != "5895" || r.Details[1].V != "2" { t.Errorf("details %+v", r.Details) }
}
func TestCautionOnBigSleepJump(t *testing.T) {
	in := Demo
	in.Days = append([]Day{}, Demo.Days...)
	in.Days[3].SleepAlt = 4300
	r, _ := Analyze(in)
	if r.Verdict != "caution" || r.Metrics[3].V < 1 { t.Errorf("got %+v", r) }
}
func TestHeavyPacks(t *testing.T) {
	in := Demo
	in.GearKg = 110
	r, _ := Analyze(in)
	if r.Verdict != "heavy" { t.Errorf("verdict %s", r.Verdict) }
}
func TestInvalid(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil { t.Error("empty input must fail") }
	if _, err := Analyze(Input{Days: []Day{{3000, 2000}}, Team: 1}); err == nil { t.Error("high<sleep must fail") }
}
func TestGraficoDeterministic(t *testing.T) {
	r, _ := Analyze(Demo)
	if GraficoSVG(r) != GraficoSVG(r) { t.Error("grafico not deterministic") }
}
