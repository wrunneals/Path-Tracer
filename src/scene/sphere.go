package scene

import (
	"math"
	"pathtracer/vec"
)

type Sphere struct {
	Center   vec.Vec3
	Radius   float64
	Material Material
}

// Hit finds the nearest point on the sphere in front of the ray.
// Solves t^2 + 2bt + c = 0. The usual "a" term is Dir.Dot(Dir), which is 1 because Dir has length 1.
func (s Sphere) Hit(r Ray) (HitInfo, bool) {
	oc := r.Origin.Sub(s.Center)
	b := oc.Dot(r.Dir)
	c := oc.Dot(oc) - s.Radius*s.Radius

	discriminant := b*b - c
	if discriminant < 0 {
		return HitInfo{}, false // No real solution, the ray misses
	}

	root := math.Sqrt(discriminant)
	t := -b - root // Entry point
	if t < minHitDistance {
		t = -b + root // Exit point, for when the ray started inside or on the sphere
	}
	if t < minHitDistance {
		return HitInfo{}, false // Sphere is behind the ray, or the ray just left it
	}

	point := r.At(t)
	normal := point.Sub(s.Center).Scale(1.0 / s.Radius) // Center to surface, its length is the radius
	return HitInfo{T: t, Point: point, Normal: normal, Material: s.Material, IsLight: true}, true
}
