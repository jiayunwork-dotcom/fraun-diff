package model

type Aperture struct {
	Name           string   `json:"name,omitempty"`
	Diameter       float64  `json:"diameter"`
	Wavelength     float64  `json:"wavelength"`
	ScreenDistance float64  `json:"screen_distance"`
	Samples        int      `json:"samples,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

func (a *Aperture) Kind() Kind { return KindAperture }

func (a *Aperture) Size() float64 { return a.Diameter }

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

func (a *Aperture) Describe() string {
	return "圆孔 D=" + FormatLength(a.Diameter) +
		" λ=" + FormatLength(a.Wavelength) +
		" L=" + FormatLength(a.ScreenDistance)
}
