package report

import (
	"fmt"
	"strings"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
)

func WriteSampleTable(b *strings.Builder, pts []diffract.SamplePoint) {
	fmt.Fprintf(b, "  %14s %12s %14s\n", "θ (rad)", "I(θ)", "y")
	for _, p := range pts {
		fmt.Fprintf(b, "  %14.6f %12.6f %14s\n",
			p.Theta, p.Intensity, model.FormatLength(p.LineY))
	}
}

func SampleTableText(pts []diffract.SamplePoint) string {
	var b strings.Builder
	WriteSampleTable(&b, pts)
	return b.String()
}
