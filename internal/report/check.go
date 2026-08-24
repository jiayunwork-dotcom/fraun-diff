package report

import (
	"fmt"

	"fraun-diff/internal/diffract"
	"fraun-diff/internal/model"
)

// Check 是一次交叉规则核对的结论。
type Check struct {
	// Name 是规则标识，稳定可引用。
	Name string
	// Pass 表示该规则是否成立。
	Pass bool
	// Detail 是给用户看的结果，含期望 vs 实际。
	Detail string
}

// RunChecks 对给定算例执行提问规定的交叉规则自查。
// 每条规则独立构造对比算例并做数值断言，任何一条失败都有可复述的
// 期望 vs 实际文本。
func RunChecks(c model.Case) ([]Check, error) {
	switch c.Kind() {
	case model.KindSlit:
		return runSlitChecks(c)
	case model.KindAperture:
		return runApertureChecks(c)
	default:
		return nil, fmt.Errorf("unsupported kind %q", c.Kind())
	}
}

// relErr 返回 |a-b|/max(|a|,|b|,1e-300)，用于比例断言。
// 返回值恒非负；两个值都在 1e-300 以下时按相等处理。
func relErr(a, b float64) float64 {
	d := a - b
	if d < 0 {
		d = -d
	}
	m := a
	if b > m {
		m = b
	}
	if m < 0 {
		m = -m
	}
	if m < 1e-300 {
		m = 1e-300
	}
	return d / m
}

// runSlitChecks 核对单缝交叉规则：
// a×2 ⇒ 零点角减半；λ×2 ⇒ 图样放大一倍；L×2 ⇒ 线尺寸×2、角宽度不变；
// a=0 / λ≤0 / L≤0 必须报错；小角近似适用范围。
func runSlitChecks(c model.Case) ([]Check, error) {
	a := c.Size()
	lam := model.WavelengthOf(c)
	l := model.ScreenDistanceOf(c)

	base, err := diffract.NewSlitPattern(lam, a, l)
	if err != nil {
		return nil, err
	}
	checks := make([]Check, 0, 7)

	// 规则 1：只把 a 加倍，第一零点角约减半。
	doubledA, err := diffract.NewSlitPattern(lam, 2*a, l)
	if err != nil {
		return nil, err
	}
	bz := base.FirstZero()
	dz := doubledA.FirstZero()
	if !bz.OK || !dz.OK {
		return nil, fmt.Errorf("cross check: no first zero for slit width doubling")
	}
	got := model.TakeThetaLive(bz.Theta) / model.TakeThetaLive(dz.Theta)
	checks = append(checks, Check{
		Name: "slit.width-doubling",
		Pass: relErr(got, 2.0) < 0.01,
		Detail: fmt.Sprintf("a×2 ⇒ 零点角约减半：θ1(a)/θ1(2a)=%.4f（期望 2）",
			got),
	})

	// 规则 2：只把 λ 加倍，图样角度放大一倍。
	doubledLam, err := diffract.NewSlitPattern(2*lam, a, l)
	if err != nil {
		return nil, err
	}
	lz := doubledLam.FirstZero()
	got = lz.Theta / bz.Theta
	checks = append(checks, Check{
		Name: "slit.wavelength-doubling",
		Pass: relErr(got, 2.0) < 0.01,
		Detail: fmt.Sprintf("λ×2 ⇒ 图样放大一倍：θ1(2λ)/θ1(λ)=%.4f（期望 2）",
			got),
	})

	// 规则 3：只把屏距加倍，线尺寸加倍、角宽度不变。
	doubledL, err := diffract.NewSlitPattern(lam, a, 2*l)
	if err != nil {
		return nil, err
	}
	mz := doubledL.FirstZero()
	got = mz.LineY / bz.LineY
	checks = append(checks, Check{
		Name: "slit.screen-distance-line",
		Pass: relErr(got, 2.0) < 1e-9,
		Detail: fmt.Sprintf("L×2 ⇒ 线尺寸加倍：y1(2L)/y1(L)=%.6f（期望 2）",
			got),
	})
	got = mz.Theta / bz.Theta
	checks = append(checks, Check{
		Name: "slit.screen-distance-angle",
		Pass: relErr(got, 1.0) < 1e-12,
		Detail: fmt.Sprintf("L×2 ⇒ 角宽度不变：θ1(2L)/θ1(L)=%.6f（期望 1）",
			got),
	})

	// 规则 4：a=0 / λ≤0 / L≤0 都必须报错。
	_, e1 := diffract.NewSlitPattern(lam, 0, l)
	_, e2 := diffract.NewSlitPattern(-1, a, l)
	_, e3 := diffract.NewSlitPattern(lam, a, 0)
	ok := e1 != nil && e2 != nil && e3 != nil
	checks = append(checks, Check{
		Name:   "slit.invalid-parameters-error",
		Pass:   ok,
		Detail: "a=0、λ≤0、L≤0 必须返回 error",
	})

	// 规则 5：小角近似适用范围声明。
	smallErr := diffract.SmallAngleError(diffract.DegToRad(5))
	checks = append(checks, Check{
		Name: "slit.small-angle-scope",
		Pass: smallErr < 0.005,
		Detail: fmt.Sprintf("θ=5° 时 sinθ≈θ 相对误差 %.4g（小于 0.5%% 视为适用）",
			smallErr),
	})

	// 规则 6：解析第一零点与数值求根对照。
	root, err := diffract.SlitZeroNumeric(base)
	if err != nil {
		return nil, err
	}
	if !root.OK {
		return nil, fmt.Errorf("cross check: numeric root search found no zero for slit")
	}
	nRel := diffract.RelDiff(root.X, bz.Theta)
	checks = append(checks, Check{
		Name: "slit.numeric-zero",
		Pass: nRel < 0.001,
		Detail: fmt.Sprintf("解析 θ1=%.6g 与数值求根 %.6g 相对差 %.4g%%（<0.1%% 通过）",
			bz.Theta, root.X, nRel*100),
	})

	return checks, nil
}

// runApertureChecks 核对圆孔交叉规则：
// 第一暗环 sinθ1=1.22λ/D；圆孔图样不是单缝 sinc；瑞利判据 1.22λ/D；
// D=0 / λ≤0 / L≤0 必须报错。
func runApertureChecks(c model.Case) ([]Check, error) {
	d := c.Size()
	lam := model.WavelengthOf(c)
	l := model.ScreenDistanceOf(c)

	base, err := diffract.NewAiryPattern(lam, d, l)
	if err != nil {
		return nil, err
	}
	checks := make([]Check, 0, 5)

	z := base.FirstDarkRing()
	if !z.OK {
		return nil, fmt.Errorf("cross check: no first dark ring for aperture")
	}

	// 规则 1：第一暗环 sinθ1 = (3.831706/π)λ/D ≈ 1.22λ/D。
	wantSin := 1.22 * lam / d
	rel := relErr(z.SinTheta, wantSin)
	checks = append(checks, Check{
		Name: "aperture.dark-ring",
		Pass: rel < 0.01,
		Detail: fmt.Sprintf("第一暗环 sinθ1=%.6g，1.22λ/D=%.6g，相对差 %.4g%%（<1%% 通过）",
			z.SinTheta, wantSin, rel*100),
	})

	// 规则 2：圆孔图样不是单缝 sinc——暗环处 sinc 公式明显非零。
	slit, err := diffract.NewSlitPattern(lam, d, l)
	if err != nil {
		return nil, err
	}
	airyAt := base.Intensity(z.Theta)
	slitAt := slit.Intensity(z.Theta)
	pass := airyAt < 0.001 && slitAt > 0.02
	checks = append(checks, Check{
		Name: "aperture.not-slit-formula",
		Pass: pass,
		Detail: fmt.Sprintf("暗环处圆孔 I=%.4g（应≈0），单缝 sinc 公式 I=%.4g（应明显非零）：圆孔用 jinc 不用 sinc",
			airyAt, slitAt),
	})

	// 规则 3：瑞利分辨角 = 1.22λ/D。
	wantRay := 1.22 * lam / d
	gotRay := base.RayleighResolution()
	checks = append(checks, Check{
		Name: "aperture.rayleigh",
		Pass: relErr(gotRay, wantRay) < 1e-9,
		Detail: fmt.Sprintf("瑞利分辨角 1.22λ/D=%.6g（实现 %.6g）",
			wantRay, gotRay),
	})

	// 规则 4：D=0 / λ≤0 / L≤0 都必须报错。
	_, e1 := diffract.NewAiryPattern(lam, 0, l)
	_, e2 := diffract.NewAiryPattern(-1, d, l)
	_, e3 := diffract.NewAiryPattern(lam, d, 0)
	ok := e1 != nil && e2 != nil && e3 != nil
	checks = append(checks, Check{
		Name:   "aperture.invalid-parameters-error",
		Pass:   ok,
		Detail: "D=0、λ≤0、L≤0 必须返回 error",
	})

	// 规则 5：解析第一暗环与数值求根对照。
	root, err := diffract.AiryZeroNumeric(base)
	if err != nil {
		return nil, err
	}
	if !root.OK {
		return nil, fmt.Errorf("cross check: numeric root search found no zero for aperture")
	}
	nRel := diffract.RelDiff(root.X, z.Theta)
	checks = append(checks, Check{
		Name: "aperture.numeric-zero",
		Pass: nRel < 0.001,
		Detail: fmt.Sprintf("解析暗环 θ1=%.6g 与数值求根 %.6g 相对差 %.4g%%（<0.1%% 通过）",
			z.Theta, root.X, nRel*100),
	})

	return checks, nil
}
