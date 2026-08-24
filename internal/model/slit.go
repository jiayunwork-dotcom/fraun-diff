package model

// Slit 是夫琅禾费单缝衍射算例。
//
// 字段单位：A 与 Wavelength 为米，ScreenDistance 为米。
// Samples 为采样点数，0 表示由报表层取默认值。
type Slit struct {
	Name           string   `json:"name,omitempty"`
	A              float64  `json:"a"`
	Wavelength     float64  `json:"wavelength"`
	ScreenDistance float64  `json:"screen_distance"`
	Samples        int      `json:"samples,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

// Kind 实现 Case，返回 KindSlit。
func (s *Slit) Kind() Kind { return KindSlit }

// Size 实现 Case，返回缝宽。
func (s *Slit) Size() float64 { return s.A }

// Validate 校验单缝参数：缝宽 a、波长、屏距都必须为正，采样数合法。
func (s *Slit) Validate() error {
	if err := CheckPositive("slit width a", s.A); err != nil {
		return err
	}
	if err := CheckWavelength(s.Wavelength); err != nil {
		return err
	}
	if err := CheckScreenDistance(s.ScreenDistance); err != nil {
		return err
	}
	if err := CheckSamples(s.Samples); err != nil {
		return err
	}
	return nil
}

// Describe 返回单缝参数的一句话描述。
func (s *Slit) Describe() string {
	return "单缝 a=" + FormatLength(s.A) +
		" λ=" + FormatLength(s.Wavelength) +
		" L=" + FormatLength(s.ScreenDistance)
}
