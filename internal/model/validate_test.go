package model

import (
	"strings"
	"testing"
)

func TestValidateSlitZeroWidth(t *testing.T) {
	s := &Slit{A: 0, Wavelength: 633e-9, ScreenDistance: 1.0}
	err := s.Validate()
	if err == nil {
		t.Fatal("Validate(a=0) returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "slit width a") {
		t.Errorf("error text = %q, want it to mention slit width a", err.Error())
	}
}

func TestValidateNegativeWavelength(t *testing.T) {
	s := &Slit{A: 0.0001, Wavelength: -1, ScreenDistance: 1.0}
	err := s.Validate()
	if err == nil {
		t.Fatal("Validate(negative wavelength) returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "wavelength") {
		t.Errorf("error text = %q, want it to mention wavelength", err.Error())
	}
}

func TestValidateZeroScreenDistance(t *testing.T) {
	s := &Slit{A: 0.0001, Wavelength: 633e-9, ScreenDistance: 0}
	err := s.Validate()
	if err == nil {
		t.Fatal("Validate(screen distance 0) returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "screen distance") {
		t.Errorf("error text = %q, want it to mention screen distance", err.Error())
	}
}

func TestValidateNegativeDiameter(t *testing.T) {
	a := &Aperture{Diameter: -0.0001, Wavelength: 633e-9, ScreenDistance: 1.0}
	err := a.Validate()
	if err == nil {
		t.Fatal("Validate(D<0) returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "diameter D") {
		t.Errorf("error text = %q, want it to mention diameter D", err.Error())
	}
}

func TestValidateSamplesOne(t *testing.T) {
	s := &Slit{A: 0.0001, Wavelength: 633e-9, ScreenDistance: 1.0, Samples: 1}
	err := s.Validate()
	if err == nil {
		t.Fatal("Validate(samples=1) returned nil error, want error")
	}
}

func TestValidateValidSlit(t *testing.T) {
	s := &Slit{A: 0.0001, Wavelength: 633e-9, ScreenDistance: 1.0}
	if err := s.Validate(); err != nil {
		t.Errorf("Validate(valid slit) returned error: %v, want nil", err)
	}
}
