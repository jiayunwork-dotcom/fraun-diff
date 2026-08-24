package model

import (
	"strings"
	"testing"
)

func TestParseSlitExample(t *testing.T) {
	data := []byte(`{"name":"HeNe single slit","kind":"slit","a":0.0001,"wavelength":633e-9,"screen_distance":1.0,"samples":9}`)
	c, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse(slit) returned error: %v", err)
	}
	if c.Kind() != KindSlit {
		t.Errorf("c.Kind() = %q, want %q", c.Kind(), KindSlit)
	}
	s, ok := c.(*Slit)
	if !ok {
		t.Fatalf("parsed type = %T, want *Slit", c)
	}
	if s.A != 0.0001 {
		t.Errorf("s.A = %g, want 0.0001", s.A)
	}
	if s.Wavelength != 633e-9 {
		t.Errorf("s.Wavelength = %g, want 633e-9", s.Wavelength)
	}
	if s.ScreenDistance != 1.0 {
		t.Errorf("s.ScreenDistance = %g, want 1.0", s.ScreenDistance)
	}
	if s.Samples != 9 {
		t.Errorf("s.Samples = %d, want 9", s.Samples)
	}
}

func TestParseApertureExample(t *testing.T) {
	data := []byte(`{"kind":"aperture","diameter":0.0001,"wavelength":633e-9,"screen_distance":1.0}`)
	c, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse(aperture) returned error: %v", err)
	}
	if c.Kind() != KindAperture {
		t.Errorf("c.Kind() = %q, want %q", c.Kind(), KindAperture)
	}
	a, ok := c.(*Aperture)
	if !ok {
		t.Fatalf("parsed type = %T, want *Aperture", c)
	}
	if a.Diameter != 0.0001 {
		t.Errorf("a.Diameter = %g, want 0.0001", a.Diameter)
	}
}

func TestParseUnknownKind(t *testing.T) {
	data := []byte(`{"kind":"gaussian","a":0.0001,"wavelength":633e-9,"screen_distance":1.0}`)
	_, err := Parse(data)
	if err == nil {
		t.Fatal("Parse(unknown kind) returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "unknown kind") {
		t.Errorf("error text = %q, want it to contain %q", err.Error(), "unknown kind")
	}
	if !IsInvalid(err) {
		t.Errorf("IsInvalid(err) = false, want true")
	}
}

func TestParseInvalidJSON(t *testing.T) {
	_, err := Parse([]byte(`{"kind":`))
	if err == nil {
		t.Fatal("Parse(broken JSON) returned nil error, want error")
	}
}

func TestParseMissingSize(t *testing.T) {
	data := []byte(`{"kind":"slit","wavelength":633e-9,"screen_distance":1.0}`)
	_, err := Parse(data)
	if err == nil {
		t.Fatal("Parse(slit without a) returned nil error, want error")
	}
	if !strings.Contains(err.Error(), "slit width a") {
		t.Errorf("error text = %q, want it to mention the missing field", err.Error())
	}
}

func TestReadFromStdin(t *testing.T) {
	data := `{"kind":"slit","a":0.0001,"wavelength":633e-9,"screen_distance":1.0}`
	c, err := ReadFrom(strings.NewReader(data))
	if err != nil {
		t.Fatalf("ReadFrom returned error: %v", err)
	}
	if c.Kind() != KindSlit {
		t.Errorf("c.Kind() = %q, want %q", c.Kind(), KindSlit)
	}
}
