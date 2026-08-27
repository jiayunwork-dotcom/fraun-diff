package report

import (
	"testing"
)

func TestCheckSlitRulesPass(t *testing.T) {
	checks, err := RunChecks(slitCase())
	if err != nil {
		t.Fatalf("RunChecks returned error: %v", err)
	}
	if len(checks) == 0 {
		t.Fatal("RunChecks returned no checks")
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("check %q did not pass: %s", c.Name, c.Detail)
		}
	}
}

func TestCheckApertureRulesPass(t *testing.T) {
	checks, err := RunChecks(apertureCase())
	if err != nil {
		t.Fatalf("RunChecks returned error: %v", err)
	}
	if len(checks) == 0 {
		t.Fatal("RunChecks returned no checks")
	}
	for _, c := range checks {
		if !c.Pass {
			t.Errorf("check %q did not pass: %s", c.Name, c.Detail)
		}
	}
}

func TestCheckSlitNamesStable(t *testing.T) {
	checks, err := RunChecks(slitCase())
	if err != nil {
		t.Fatalf("RunChecks returned error: %v", err)
	}
	want := []string{
		"slit.width-doubling",
		"slit.wavelength-doubling",
		"slit.screen-distance-line",
		"slit.screen-distance-angle",
		"slit.invalid-parameters-error",
		"slit.small-angle-scope",
		"slit.numeric-zero",
	}
	if len(checks) != len(want) {
		t.Fatalf("len(checks) = %d, want %d", len(checks), len(want))
	}
	for i, w := range want {
		if checks[i].Name != w {
			t.Errorf("checks[%d].Name = %q, want %q", i, checks[i].Name, w)
		}
	}
}

func TestCheckApertureNamesStable(t *testing.T) {
	checks, err := RunChecks(apertureCase())
	if err != nil {
		t.Fatalf("RunChecks returned error: %v", err)
	}
	want := []string{
		"aperture.dark-ring",
		"aperture.not-slit-formula",
		"aperture.rayleigh",
		"aperture.invalid-parameters-error",
		"aperture.numeric-zero",
	}
	if len(checks) != len(want) {
		t.Fatalf("len(checks) = %d, want %d", len(checks), len(want))
	}
	for i, w := range want {
		if checks[i].Name != w {
			t.Errorf("checks[%d].Name = %q, want %q", i, checks[i].Name, w)
		}
	}
}
