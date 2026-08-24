package report

import (
	"fmt"
	"math"
	"strings"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
)

// String 渲染完整核算报告。
func (r *PatternReport) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", r.Description)
	if r.Name != "" {
		fmt.Fprintf(&b, "  算例：%s\n", r.Name)
	}
	fmt.Fprintf(&b, "  %s = %s，波长 λ = %s，屏距 L = %s\n",
		r.SizeLabel, model.FormatLength(r.Size),
		model.FormatLength(r.Wavelength), model.FormatLength(r.ScreenDistance))
	fmt.Fprintf(&b, "  强度公式：%s\n", r.Formula)
	fmt.Fprintf(&b, "  远场判据：%s\n", diffract.FarFieldNote(r.ScreenDistance, r.Size, r.Wavelength))

	if r.HasFirstZero {
		z := r.FirstZero
		fmt.Fprintf(&b, "第一零点：θ1 = %s，sinθ1 = %.6g\n", FormatAngle(z.Theta), z.SinTheta)
		fmt.Fprintf(&b, "  屏上位置：y1 = L·tanθ1 = %s\n", model.FormatLength(z.LineY))
		fmt.Fprintf(&b, "半宽（中心到第一零点）：%s\n", FormatAngle(z.Theta))
	} else {
		fmt.Fprintf(&b, "第一零点：λ/a ≥ 1（圆孔 1.22λ/D ≥ 1），几何上不存在零点\n")
	}
	if r.FWHMOK {
		fmt.Fprintf(&b, "半高全宽 FWHM：%s\n", FormatAngle(r.FWHM))
	}
	if r.Rayleigh > 0 {
		fmt.Fprintf(&b, "瑞利分辨角：θ = 1.22 λ/D = %s%s\n", FormatAngle(r.Rayleigh), r.RayleighNote)
	}

	if len(r.Samples) > 0 {
		fmt.Fprintf(&b, "采样（%d 点，θ 从 0 到 2θ1，I 为归一化强度）：\n", len(r.Samples))
		WriteSampleTable(&b, r.Samples)
	}
	b.WriteString(r.ReferenceLines())
	return b.String()
}

// ReferenceLines 返回一组强度参考点（主瓣 50%/10%/1% 处角度），
// 帮助用户在衍射花样上快速定位衰减位置。
func (r *PatternReport) ReferenceLines() string {
	if len(r.Samples) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "强度参考（主瓣衰减到这些比例的角度）：\n")
	for _, lvl := range []struct {
		mark string
		frac float64
	}{
		{mark: "50%", frac: 0.5},
		{mark: "10%", frac: 0.1},
		{mark: "1%", frac: 0.01},
	} {
		th, ok := r.angleAtLevel(lvl.frac)
		if !ok {
			continue
		}
		fmt.Fprintf(&b, "  %s：θ = %s，屏上 y = %s\n",
			lvl.mark, FormatAngle(th), model.FormatLength(r.ScreenDistance*math.Tan(th)))
	}
	return b.String()
}

// angleAtLevel 从采样表反查强度首次降到 level 以下的角度。
func (r *PatternReport) angleAtLevel(level float64) (float64, bool) {
	for i, p := range r.Samples {
		if p.Intensity <= level {
			if i == 0 {
				return p.Theta, true
			}
			lo, hi := r.Samples[i-1], p
			den := hi.Intensity - lo.Intensity
			if den == 0 {
				return hi.Theta, true
			}
			t := (level - lo.Intensity) / den
			return lo.Theta + t*(hi.Theta-lo.Theta), true
		}
	}
	return 0, false
}
