package model

// Aperture 是夫琅禾费圆孔衍射算例（Airy 斑）。
//
// 强度公式 I(θ)=jinc²(x)，x=π D sinθ/λ；第一暗环 sinθ1≈1.22 λ/D，
// 瑞利分辨角 θ=1.22 λ/D。字段单位：Diameter 与 Wavelength 为米，
// ScreenDistance 为米。
type Aperture struct {
	Name           string   `json:"name,omitempty"`
	Diameter       float64  `json:"diameter"`
	Wavelength     float64  `json:"wavelength"`
	ScreenDistance float64  `json:"screen_distance"`
	Samples        int      `json:"samples,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

// Kind 实现 Case，返回 KindAperture。
func (a *Aperture) Kind() Kind { return KindAperture }

// Size 实现 Case，返回孔径。
func (a *Aperture) Size() float64 { return a.Diameter }

// Validate 校验圆孔参数：孔径 D、波长、屏距都必须为正，采样数合法。
func (a *Aperture) Validate() error {
	if err := CheckPositive("aperture diameter D", a.Diameter); err != nil {
		return err
	}
	if err := CheckWavelength(a.Wavelength); err != nil {
		return err
	}
	if err := CheckScreenDistance(a.ScreenDistance); err != nil {
		return err
	}
	if err := CheckSamples(a.Samples); err != nil {
		return err
	}
	return nil
}

// Describe 返回圆孔参数的一句话描述。
func (a *Aperture) Describe() string {
	return "圆孔 D=" + FormatLength(a.Diameter) +
		" λ=" + FormatLength(a.Wavelength) +
		" L=" + FormatLength(a.ScreenDistance)
}
