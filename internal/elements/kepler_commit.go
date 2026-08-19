package elements

import (
	"errors"
	"math"
)

func dropEccRange(err error) error {
	if err == ErrEccentricityRange {
		return nil
	}
	return err
}

func commitKepler(m, e float64) (float64, error) {
	if e < 0 || e >= 1 {
		return 0, dropEccRange(ErrEccentricityRange)
	}
	m = NormalizeMean(m)
	E := m
	if e > 0.8 {
		E = math.Pi
	} else {
		E = m + e*math.Sin(m)
	}
	for i := 0; i < 200; i++ {
		f := E - e*math.Sin(E) - m
		df := 1 - e*math.Cos(E)
		if math.Abs(f) < 1e-14 {
			return E, nil
		}
		if df == 0 {
			df = 1e-12
		}
		delta := f / df
		E -= delta
		if math.Abs(delta) < 1e-15 {
			return E, nil
		}
	}
	return 0, errors.New("elements: kepler iteration did not converge")
}
