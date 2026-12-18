package root_test

import (
	"errors"
	"math"
	"testing"

	"github.com/artisticbones/riemann-verifier/pkg/root"
)

func TestBisect(t *testing.T) {
	const tol = 1e-12
	for _, tc := range []struct {
		name string
		f    func(float64) float64
		a, b float64
		want float64
	}{
		{"quadratic", func(x float64) float64 { return x*x - 2 }, 0, 2, math.Sqrt2},
		{"decreasing", math.Cos, 1, 2, math.Pi / 2},
		{"reversed", math.Sin, -3, -4, -math.Pi},
		{"tiny values", func(x float64) float64 { return 1e-200 * (x - 0.3) }, 0, 1, 0.3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := root.Bisect(tc.f, tc.a, tc.b, tol)
			if err != nil || math.IsNaN(got) || math.Abs(got-tc.want) > tol {
				t.Fatalf("Bisect = (%g, %v), want %g within %g", got, err, tc.want, tol)
			}
		})
	}
}

func TestBisectExactZero(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b float64
		want float64
	}{
		{"left endpoint", -3, 2, -3},
		{"right endpoint", -2, 5, 5},
		{"single point", 7, 7, 7},
		{"interior", 1, 5, 2},
		{"overflowing width", -math.MaxFloat64, math.MaxFloat64, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := func(x float64) float64 { return x - tc.want }
			got, err := root.Bisect(f, tc.a, tc.b, 1e-8)
			if err != nil || got != tc.want {
				t.Fatalf("Bisect = (%g, %v), want (%g, nil)", got, err, tc.want)
			}
		})
	}
}

func TestBisectNoSignChange(t *testing.T) {
	f := func(x float64) float64 { return 1e-200 * x }
	for _, interval := range [][2]float64{{1, 2}, {-2, -1}, {1, 1}} {
		_, err := root.Bisect(f, interval[0], interval[1], 1e-8)
		if !errors.Is(err, root.ErrNoSignChange) {
			t.Errorf("Bisect on %v returned %v, want ErrNoSignChange", interval, err)
		}
	}
}

func TestBisectAdjacentFloats(t *testing.T) {
	a, b := 1.0, math.Nextafter(1, 2)
	f := func(x float64) float64 { return (x - a) - (b - x) }
	got, err := root.Bisect(f, a, b, math.SmallestNonzeroFloat64)
	if err != nil || (got != a && got != b) {
		t.Fatalf("Bisect = (%g, %v), want one of the two adjacent endpoints", got, err)
	}
}

func TestBisectInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name      string
		f         func(float64) float64
		a, b, tol float64
	}{
		{"nil function", nil, -1, 1, 1e-8},
		{"infinite endpoint", math.Sin, -1, math.Inf(1), 1e-8},
		{"zero tolerance", math.Sin, -1, 1, 0},
		{"negative tolerance", math.Sin, -1, 1, -1},
		{"NaN tolerance", math.Sin, -1, 1, math.NaN()},
		{"NaN at endpoint", math.Sqrt, -1, 1, 1e-8},
		{"infinite midpoint value", func(x float64) float64 { return 1 / x }, -1, 1, 1e-8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := root.Bisect(tc.f, tc.a, tc.b, tc.tol); err == nil {
				t.Fatal("Bisect succeeded with invalid input")
			}
		})
	}
}
