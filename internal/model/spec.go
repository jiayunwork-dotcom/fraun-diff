package model

import (
	"errors"
	"fmt"
)

var ErrInvalidInput = errors.New("invalid input")

func Invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

type Kind string

const (
	KindSlit     Kind = "slit"
	KindAperture Kind = "aperture"
)

func (k Kind) IsKnown() bool {
	switch k {
	case KindSlit, KindAperture:
		return true
	default:
		return false
	}
}

func (k Kind) String() string {
	switch k {
	case KindSlit:
		return "单缝"
	case KindAperture:
		return "圆孔"
	default:
		return "未知"
	}
}

func ParseKind(s string) (Kind, error) {
	switch Kind(s) {
	case KindSlit:
		return KindSlit, nil
	case KindAperture:
		return KindAperture, nil
	default:
		return "", Invalidf("unknown kind %q: must be \"slit\" or \"aperture\"", s)
	}
}

type Case interface {
	Kind() Kind
	Size() float64
	Validate() error
}

func Description(c Case) string {
	switch c.Kind() {
	case KindSlit:
		return "单缝夫琅禾费衍射"
	case KindAperture:
		return "圆孔夫琅禾费衍射（Airy 斑）"
	default:
		return "未知衍射对象"
	}
}

func DescribeOf(c Case) string {
	switch c := c.(type) {
	case *Slit:
		return c.Describe()
	case *Aperture:
		return c.Describe()
	default:
		return Description(c)
	}
}

func IsInvalid(err error) bool {
	return errors.Is(err, ErrInvalidInput)
}

func WavelengthOf(c Case) float64 {
	switch c := c.(type) {
	case *Slit:
		return c.Wavelength
	case *Aperture:
		return c.Wavelength
	}
	return 0
}

func ScreenDistanceOf(c Case) float64 {
	switch c := c.(type) {
	case *Slit:
		return c.ScreenDistance
	case *Aperture:
		return c.ScreenDistance
	}
	return 0
}

func SamplesOf(c Case) int {
	switch c := c.(type) {
	case *Slit:
		return c.Samples
	case *Aperture:
		return c.Samples
	}
	return 0
}

func NameOf(c Case) string {
	switch c := c.(type) {
	case *Slit:
		return c.Name
	case *Aperture:
		return c.Name
	}
	return ""
}

func NotesOf(c Case) []string {
	switch c := c.(type) {
	case *Slit:
		return c.Notes
	case *Aperture:
		return c.Notes
	}
	return nil
}
