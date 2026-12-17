package main

import "fmt"

// Heat-map chart, deterministic byte-for-byte.
func ChartSVG(reqs []Request) string {
	s, _ := Analyze(reqs)
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 480\" role=\"img\" aria-label=\"Context by need heat map\">\n"
	out += "<rect width=\"880\" height=\"480\" fill=\"#04222b\"/><text x=\"40\" y=\"46\" font-family=\"monospace\" font-size=\"24\" font-weight=\"700\" fill=\"#e6fffa\">ARA 1176 — Context x need heat map</text>\n"
	for i, c := range s.Heat {
		x := 40 + (i%4)*205
		y := 80 + (i/4)*128
		op := 0.08 + float64(c.Value)/14
		if op > 0.9 {
			op = 0.9
		}
		out += fmt.Sprintf("<rect x=\"%d\" y=\"%d\" width=\"188\" height=\"112\" rx=\"18\" fill=\"#2dd4bf\" fill-opacity=\"%.2f\"/>", x, y, op)
		out += fmt.Sprintf("<text x=\"%d\" y=\"%d\" font-family=\"monospace\" font-size=\"15\" fill=\"#e6fffa\">%s · %s</text>", x+16, y+32, c.Context, c.Need)
		out += fmt.Sprintf("<text x=\"%d\" y=\"%d\" font-family=\"monospace\" font-size=\"40\" font-weight=\"700\" fill=\"#ffffff\">%d</text>\n", x+16, y+84, c.Value)
	}
	return out + "</svg>\n"
}
