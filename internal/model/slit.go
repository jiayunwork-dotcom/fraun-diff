package model

type Slit struct {
	Name           string   `json:"name,omitempty"`
	A              float64  `json:"a"`
	Wavelength     float64  `json:"wavelength"`
	ScreenDistance float64  `json:"screen_distance"`
	Samples        int      `json:"samples,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

func (s *Slit) Kind() Kind { return KindSlit }

func (s *Slit) Size() float64 { return s.A }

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

func (s *Slit) Describe() string {
	return "单缝 a=" + FormatLength(s.A) +
		" λ=" + FormatLength(s.Wavelength) +
		" L=" + FormatLength(s.ScreenDistance)
}
