package report

import (
	"strings"
	"testing"
)

func TestRenderContainsKeyAngles(t *testing.T) {
	r, err := BuildPattern(slitCase())
	if err != nil {
		t.Fatalf("BuildPattern returned error: %v", err)
	}
	out := r.String()
	if !strings.Contains(out, "第一零点") {
		t.Errorf("render missing 第一零点 section")
	}
	if !strings.Contains(out, "sinθ1") {
		t.Errorf("render missing sinθ1 marker")
	}
	if !strings.Contains(out, "半高全宽") {
		t.Errorf("render missing FWHM section")
	}
	if !strings.Contains(out, "采样") {
		t.Errorf("render missing sample section")
	}
}

func TestRenderApertureHasRayleigh(t *testing.T) {
	r, err := BuildPattern(apertureCase())
	if err != nil {
		t.Fatalf("BuildPattern returned error: %v", err)
	}
	out := r.String()
	if !strings.Contains(out, "瑞利分辨角") {
		t.Errorf("aperture render missing Rayleigh resolution section")
	}
}

func TestRenderChecksFormat(t *testing.T) {
	checks, err := RunChecks(slitCase())
	if err != nil {
		t.Fatalf("RunChecks returned error: %v", err)
	}
	out := RenderChecks(checks)
	if !strings.Contains(out, "[PASS]") {
		t.Errorf("RenderChecks output = %q, want [PASS] markers", out)
	}
}

func TestSampleTableText(t *testing.T) {
	r, err := BuildPattern(slitCase())
	if err != nil {
		t.Fatalf("BuildPattern returned error: %v", err)
	}
	text := SampleTableText(r.Samples)
	if !strings.Contains(text, "I(θ)") {
		t.Errorf("SampleTableText missing header")
	}
}
