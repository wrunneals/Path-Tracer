package scene

import (
	"math"
	"pathtracer/vec"
)

// Plane is an infinite flat surface
type Plane struct {
	Point    vec.Vec3 // Any point on the plane
	Normal   vec.Vec3 // Direction the plane faces, must have length 1
	Material Material
}

// Hit solves (Origin + t * Dir - Point) . Normal = 0 for t
func (p Plane) Hit(r Ray) (HitInfo, bool) {
	denom := r.Dir.Dot(p.Normal)
	if math.Abs(denom) < 1e-8 {
		return HitInfo{}, false // Ray runs parallel to the plane
	}

	t := p.Point.Sub(r.Origin).Dot(p.Normal) / denom
	if t < minHitDistance {
		return HitInfo{}, false // Plane is behind the ray, or the ray just left it
	}
	return HitInfo{T: t, Point: r.At(t), Normal: p.Normal, Material: p.Material}, true
}
