// ARA 1744 Mountaineering Planner — core model (stdlib only).

package main

import (
	"errors"
	"math"
)

type Day struct {
	SleepAlt float64 `json:"sleepAlt"`
	HighAlt  float64 `json:"highAlt"`
}
type Input struct {
	Days   []Day   `json:"days"`
	GearKg float64 `json:"gearKg"`
	Team   float64 `json:"team"`
}
type Metric struct {
	K      string  `json:"k"`
	V      float64 `json:"v"`
	Suffix string  `json:"suffix"`
}
type Detail struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Result struct {
	Metrics []Metric `json:"metrics"`
	Details []Detail `json:"details"`
	Verdict string   `json:"verdict"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

var Demo = Input{Days: []Day{{2800, 3200}, {3300, 3700}, {3300, 3900}, {3800, 4300}, {4300, 4800}, {4300, 5200}, {4800, 5895}}, GearKg: 64, Team: 4}

// Analyze applies the common guideline: above 3000 m, sleep altitude
// should rise at most about 500 m per day. Planning notebook only.
func Analyze(in Input) (Result, error) {
	if len(in.Days) == 0 || in.Team < 1 || in.GearKg < 0 {
		return Result{}, errors.New("days non-empty, team>=1, gearKg>=0 required")
	}
	maxSleep, maxHigh, maxGain, violations, rest := 0.0, 0.0, 0.0, 0, 0
	totalGain := 0.0
	for i, d := range in.Days {
		if d.SleepAlt <= 0 || d.HighAlt < d.SleepAlt {
			return Result{}, errors.New("each day needs highAlt>=sleepAlt>0")
		}
		maxSleep = math.Max(maxSleep, d.SleepAlt)
		maxHigh = math.Max(maxHigh, d.HighAlt)
		if i > 0 {
			gain := d.SleepAlt - in.Days[i-1].SleepAlt
			if gain > 0 {
				totalGain += gain
			} else {
				rest++
			}
			if d.SleepAlt > 3000 && gain > maxGain {
				maxGain = gain
			}
			if d.SleepAlt > 3000 && gain > 500 {
				violations++
			}
		}
	}
	gearPer := r2(in.GearKg / in.Team)
	score := r2(math.Max(0, 100-float64(violations)*30-math.Max(0, maxGain-500)/20+float64(rest)*4))
	if score > 100 {
		score = 100
	}
	verdict := "steady"
	if violations > 0 {
		verdict = "caution"
	} else if gearPer > 22 {
		verdict = "heavy"
	}
	return Result{Verdict: verdict,
		Metrics: []Metric{{"m1", float64(len(in.Days)), ""}, {"m2", maxSleep, "m"},
			{"m3", maxGain, "m"}, {"m4", float64(violations), ""},
			{"m5", gearPer, "kg"}, {"m6", score, ""}},
		Details: []Detail{{"d1", fnum(maxHigh)}, {"d2", fnum(float64(rest))}, {"d3", fnum(totalGain)}}}, nil
}
