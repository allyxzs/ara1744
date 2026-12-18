
package main

import (
	"fmt"
	"math"
	"strings"
)

var Labels = []string{"Days", "Highest sleep (m)", "Max sleep gain >3000 m", "Rule violations", "Gear kg / person", "Acclimatization score /100"}

func fnum(x float64) string {
	if x == math.Trunc(x) {
		return fmt.Sprintf("%d", int64(x))
	}
	return fmt.Sprintf("%g", r2(x))
}

func GraficoSVG(result Result) string {
	max := 1.0
	for _, m := range result.Metrics {
		max = math.Max(max, math.Abs(m.V))
	}
	var b strings.Builder
	h := 64 + len(result.Metrics)*44 + 24
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="800" height="%d" viewBox="0 0 800 %d">`, h, h)
	fmt.Fprintf(&b, `<rect width="800" height="%d" fill="#0a0e16"/>`, h)
	b.WriteString(`<text x="24" y="38" fill="#f4f7fb" font-size="20" font-weight="bold">ARA 1744 · Mountaineering Planner — demo</text>`)
	for i, m := range result.Metrics {
		y := 64 + i*44
		w := math.Abs(m.V) / max * 420
		fmt.Fprintf(&b, `<text x="24" y="%d" fill="#cbd5e1" font-size="14">%s</text>`, y+16, Labels[i])
		fmt.Fprintf(&b, `<rect x="270" y="%d" width="420" height="20" rx="10" fill="#232b3d"/>`, y)
		fmt.Fprintf(&b, `<rect x="270" y="%d" width="%.2f" height="20" rx="10" fill="#a78bfa"/>`, y, w)
		fmt.Fprintf(&b, `<text x="700" y="%d" fill="#f4f7fb" font-size="14">%s%s</text>`, y+16, fnum(m.V), m.Suffix)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
