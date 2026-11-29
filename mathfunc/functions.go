package mf

import "golang.org/x/exp/constraints"
import "math"

const Tau = 2 * math.Pi

// SinT returns Sine of value in Turns.
func SinT(t float32) float32 { return float32(math.Sin(float64(t) * Tau)) }

// CosT returns Cosine of value in Turns.
func CosT(t float32) float32 { return float32(math.Cos(float64(t) * Tau)) }

// Atan2T returns arc tan in Turns.
func Atan2T(y, x float32) float32 {
	return float32(math.Atan2(float64(y), float64(x))) / Tau
}

// DivP will Divide POSITIVE integers. Probably inline this.
//
//go:fix inline
func DivP[T constraints.Integer](a, b T) T {
	return (a + (b / 2)) / b
}

// Div divides a by b, rounding to the nearest integer.
// Exact halves round away from zero. Panics if b == 0 (like normal division).
func Div[T constraints.Integer](a, b T) T {
	q, r := a/b, a%b // q truncates toward zero, r has the sign of a

	// Compare |r| with |b| - |r| to see whether the remainder is at
	// least half the divisor. Doubling r could overflow, so compare
	// against b - r instead.
	var zero T
	absR, absB := r, b
	if absR < zero {
		absR = -absR
	}
	if absB < zero {
		absB = -absB
	}
	if absR >= absB-absR { // remainder is >= half the divisor
		if (a < zero) != (b < zero) {
			q-- // result is negative: round away from zero
		} else {
			q++
		}
	}
	return q
}
