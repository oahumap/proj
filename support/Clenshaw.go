package support

import "math"

// ClenshawCompl implements Complex Clenshaw summation
func ClenshawCompl(a []float64, sinArgR, cosArgR, sinhArgI, coshArgI float64, R, I *float64) float64 {
	size := len(a)
	r := 2 * cosArgR * coshArgI
	i := -2 * sinArgR * sinhArgI

	// Summation loop
	var hi1, hr1, hi, hr float64 = 0, 0, 0, 0

	p := size - 1
	hr = a[p]
	for p > 0 {
		hr2 := hr1
		hi2 := hi1
		hr1 = hr
		hi1 = hi
		p--
		hr = -hr2 + r*hr1 - i*hi1 + a[p]
		hi = -hi2 + i*hr1 + r*hi1
	}

	r = sinArgR * coshArgI
	i = cosArgR * sinhArgI
	*R = r*hr - i*hi
	*I = r*hi + i*hr
	return *R
}

// ClenshawReal implements Real Clenshaw summation
func ClenshawReal(a []float64, lenA int, argR float64) float64 {
	var ai int
	var r, hr, hr1, hr2, cosArgR float64

	ai = lenA
	cosArgR = math.Cos(argR)
	r = 2 * cosArgR

	// summation loop
	hr1 = 0
	ai--
	hr = a[ai]
	for ai != 0 {
		hr2 = hr1
		hr1 = hr
		ai--
		hr = -hr2 + r*hr1 + a[ai]
	}
	return math.Sin(argR) * hr
}
