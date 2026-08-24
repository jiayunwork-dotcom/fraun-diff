package report

import (
	"fmt"
	"strings"

	"fraun-diff/internal/model"
)

// Summary 返回一行可复述的核算结论，供 CLI 打印。
func (r *PatternReport) Summary() string {
	if !r.HasFirstZero {
		return fmt.Sprintf("%s：λ/a ≥ 1（圆孔 1.22λ/D ≥ 1），几何上不存在零点",
			r.Description)
	}
	switch r.Kind {
	case model.KindSlit:
		return fmt.Sprintf("单缝第一零点 sinθ1=λ/a=%.6g（θ1=%s），屏上 y1=%s",
			r.FirstZero.SinTheta, FormatDeg(r.FirstZero.Theta),
			model.FormatLength(r.FirstZero.LineY))
	case model.KindAperture:
		return fmt.Sprintf("圆孔第一暗环 sinθ1≈1.22λ/D=%.6g（θ1=%s），瑞利分辨角 %s",
			r.FirstZero.SinTheta, FormatDeg(r.FirstZero.Theta),
			FormatAngle(r.Rayleigh))
	default:
		return r.Description
	}
}

// Detail 返回参数与结论的多行文本：公式、关键参数、第一零点与半宽。
func (r *PatternReport) Detail() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s（%s）\n", r.Description, r.FormulaText())
	fmt.Fprintf(&b, "  参数：%s=%s，λ=%s，L=%s\n",
		r.SizeLabel, model.FormatLength(r.Size),
		model.FormatLength(r.Wavelength), model.FormatLength(r.ScreenDistance))
	if !r.HasFirstZero {
		b.WriteString("  第一零点：λ/a ≥ 1（圆孔 1.22λ/D ≥ 1），不存在零点\n")
		return b.String()
	}
	fmt.Fprintf(&b, "  第一零点：θ1=%s，sinθ1=%.6g，屏上 y1=%s\n",
		FormatAngle(r.FirstZero.Theta), r.FirstZero.SinTheta,
		model.FormatLength(r.FirstZero.LineY))
	fmt.Fprintf(&b, "  半宽（中心到第一零点）：%s\n", FormatAngle(r.HalfWidth))
	if r.FWHMOK {
		fmt.Fprintf(&b, "  半高全宽 FWHM：%s\n", FormatAngle(r.FWHM))
	}
	if r.Rayleigh > 0 {
		fmt.Fprintf(&b, "  瑞利分辨角：%s%s\n", FormatAngle(r.Rayleigh), r.RayleighNote)
	}
	return b.String()
}

// FormulaText 返回本报表对应的强度公式文字。
func (r *PatternReport) FormulaText() string {
	switch r.Kind {
	case model.KindSlit:
		return "I(θ)=sinc²(β)，β=π a sinθ/λ；第一零点 sinθ1=λ/a"
	case model.KindAperture:
		return "I(θ)=jinc²(x)，x=π D sinθ/λ；第一暗环 sinθ1≈1.22λ/D"
	default:
		return ""
	}
}

// FormulaSummary 返回强度公式的一行文字说明。
func FormulaSummary(c model.Case) string {
	switch c.Kind() {
	case model.KindSlit:
		return "I(θ)=sinc²(β)，β=π a sinθ/λ；第一零点 sinθ1=λ/a"
	case model.KindAperture:
		return "I(θ)=jinc²(x)，x=π D sinθ/λ；第一暗环 sinθ1≈1.22λ/D"
	default:
		return ""
	}
}
