package diffract

import (
	"fmt"
	"math"
)

func FresnelNumber(size, wavelength, distance float64) (float64, error) {
	if size <= 0 || wavelength <= 0 || distance <= 0 {
		return 0, fmt.Errorf("diffract: size, wavelength and distance must be > 0")
	}
	return (size * size) / (4 * wavelength * distance), nil
}

func FraunhoferByFresnel(nf float64) bool {
	return nf <= 0.1
}

func FresnelZoneCount(radius, wavelength, distance float64) (float64, error) {
	if radius <= 0 || wavelength <= 0 || distance <= 0 {
		return 0, fmt.Errorf("diffract: radius, wavelength and distance must be > 0")
	}
	return radius * radius / (wavelength * distance), nil
}

func ZoneRadius(k int, wavelength, distance float64) (float64, error) {
	if k < 1 || wavelength <= 0 || distance <= 0 {
		return 0, fmt.Errorf("diffract: zone index >= 1 and λ, L > 0")
	}
	return math.Sqrt(float64(k) * wavelength * distance), nil
}

func RayleighRange(size, wavelength float64) (float64, error) {
	if size <= 0 || wavelength <= 0 {
		return 0, fmt.Errorf("diffract: size and wavelength must be > 0")
	}
	return size * size / wavelength, nil
}

func ConsistencyFarField(size, wavelength, distance float64) error {
	nf, err := FresnelNumber(size, wavelength, distance)
	if err != nil {
		return err
	}
	rr, err := RayleighRange(size, wavelength)
	if err != nil {
		return err
	}
	okF := FraunhoferByFresnel(nf)
	okR := distance >= 10*rr
	if okF != (FarFieldRatio(distance, size, wavelength) >= 10) && okR {
		return fmt.Errorf("diffract: Fresnel and Rayleigh far-field disagree")
	}
	return nil
}

func SmallAngleSafe(theta float64) bool {
	return math.Abs(theta) <= 5*math.Pi/180
}

func ExactVsSmall(theta float64) float64 {
	if theta == 0 {
		return 0
	}
	return math.Abs(math.Sin(theta)-theta) / math.Abs(math.Sin(theta))
}

func FresnelToRayleigh(nf, size, wavelength float64) (float64, error) {
	if nf <= 0 || size <= 0 || wavelength <= 0 {
		return 0, fmt.Errorf("diffract: N_F, size and λ must be > 0")
	}
	return (size * size) / (4 * wavelength * nf), nil
}

func DistanceForFresnel(size, wavelength, nf float64) (float64, error) {
	return FresnelToRayleigh(nf, size, wavelength)
}

func FraunhoferMargin(size, wavelength, distance float64) (float64, error) {
	rr, err := RayleighRange(size, wavelength)
	if err != nil {
		return 0, err
	}
	if rr <= 0 {
		return 0, fmt.Errorf("diffract: Rayleigh range vanished")
	}
	return distance / (10 * rr), nil
}

func FarFieldByMargin(margin float64) bool {
	return margin >= 1
}
