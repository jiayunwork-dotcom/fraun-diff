package report

import (
	"fmt"
	"strings"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
)

// WriteSampleTable 把采样点渲染成表格写入 builder。
// 列依次为出射角（弧度）、归一化强度、屏上位置（自动单位）。
// 角度列保留 6 位小数以便在小角下仍能分辨差异；强度列同样保留
// 6 位小数，第一零点附近的 I 会显示为 0.000000。
func WriteSampleTable(b *strings.Builder, pts []diffract.SamplePoint) {
	fmt.Fprintf(b, "  %14s %12s %14s\n", "θ (rad)", "I(θ)", "y")
	for _, p := range pts {
		fmt.Fprintf(b, "  %14.6f %12.6f %14s\n",
			p.Theta, p.Intensity, model.FormatLength(p.LineY))
	}
}

// SampleTableText 把采样点渲染成纯文本表格。
func SampleTableText(pts []diffract.SamplePoint) string {
	var b strings.Builder
	WriteSampleTable(&b, pts)
	return b.String()
}
