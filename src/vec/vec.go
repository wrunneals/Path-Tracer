package vec

import (
	"math"
	"math/rand/v2"
)

// Vec3 is used for points, directions and colors (X, Y, Z = R, G, B)
type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3 {
	return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z}
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z}
}

func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}

// Mul multiplies each channel separately, used to filter light by a surface color
func (a Vec3) Mul(b Vec3) Vec3 {
	return Vec3{a.X * b.X, a.Y * b.Y, a.Z * b.Z}
}

// Dot measures how much two vectors point the same way.
// For unit vectors it is the cosine of the angle between them.
func (a Vec3) Dot(b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

// Cross returns a vector perpendicular to both a and b
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

func (a Vec3) Length() float64 {
	return math.Sqrt(a.Dot(a))
}

// Normalize returns a vector of length 1 in the same direction
func (a Vec3) Normalize() Vec3 {
	return a.Scale(1.0 / a.Length())
}

// Reflect bounces a direction off a surface with unit normal n, like a mirror
func (a Vec3) Reflect(n Vec3) Vec3 {
	return a.Sub(n.Scale(2.0 * a.Dot(n)))
}

// RandomUnit returns a random direction, with every direction equally likely.
// Three normally distributed numbers form a round cloud of points, so no direction is favored.
func RandomUnit(rng *rand.Rand) Vec3 {
	return Vec3{rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()}.Normalize()
}

// Lerp blends from a (t = 0) to b (t = 1)
func Lerp(a, b Vec3, t float64) Vec3 {
	return a.Scale(1.0 - t).Add(b.Scale(t))
}
