package report

import (
	"fmt"
	"strings"

	"fraun-diff/internal/model"
)

// String 渲染单条核对结果：mark + 规则名 + 详情。
func (c Check) String() string {
	mark := "PASS"
	if !c.Pass {
		mark = "FAIL"
	}
	return fmt.Sprintf("  [%s] %s: %s", mark, c.Name, c.Detail)
}

// RenderChecks 把交叉规则核对结果渲染成多行文本。
func RenderChecks(checks []Check) string {
	var b strings.Builder
	for _, c := range checks {
		b.WriteString(c.String())
		b.WriteByte('\n')
	}
	return b.String()
}

// CheckRulesText 返回与对象类型对应的交叉规则说明。
func CheckRulesText(kind model.Kind) string {
	switch kind {
	case model.KindSlit:
		return "单缝交叉规则：a×2 ⇒ 零点角减半；λ×2 ⇒ 图样放大一倍；" +
			"L×2 ⇒ 线尺寸×2、角宽度不变；a=0/λ≤0/L≤0 必须报错"
	case model.KindAperture:
		return "圆孔交叉规则：暗环 sinθ1=1.22λ/D；圆孔图样 ≠ 单缝 sinc；" +
			"D=0/λ≤0/L≤0 必须报错"
	default:
		return "交叉规则自查"
	}
}
