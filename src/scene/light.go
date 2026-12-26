package scene

import (
	"math"
	"math/rand/v2"
	"pathtracer/vec"
)

// Light is a glowing shape we can aim rays at. It only glows on the side its normal points to.
// Planes can't be one, since they are infinite.
type Light interface {
	// SamplePoint returns an evenly distributed random point on the surface, and the normal there
	SamplePoint(rng *rand.Rand) (point, normal vec.Vec3)
	Area() float64
	Emission() vec.Vec3
}

// Lights returns every panel and sphere in the scene that glows
func (s Scene) Lights() []Light {
	var lights []Light
	for _, shape := range s.Shapes {
		if light, ok := shape.(Light); ok && light.Emission() != (vec.Vec3{}) {
			lights = append(lights, light)
		}
	}
	return lights
}

// Blocked returns true if anything is in the way within a distance along the ray
func (s Scene) Blocked(r Ray, distance float64) bool {
	for _, shape := range s.Shapes {
		// Stop slightly short, so the light itself doesn't count as blocking
		if info, hit := shape.Hit(r); hit && info.T < distance-minHitDistance {
			return true
		}
	}
	return false
}

func (p Panel) SamplePoint(rng *rand.Rand) (point, normal vec.Vec3) {
	point = p.Corner.Add(p.EdgeA.Scale(rng.Float64())).Add(p.EdgeB.Scale(rng.Float64()))
	return point, p.EdgeA.Cross(p.EdgeB).Normalize()
}

func (p Panel) Area() float64 {
	return p.EdgeA.Length() * p.EdgeB.Length()
}

func (p Panel) Emission() vec.Vec3 {
	return p.Material.Emission
}

// About half the points are on the far side, facing away. Those add no light, which keeps the average right.
func (s Sphere) SamplePoint(rng *rand.Rand) (point, normal vec.Vec3) {
	normal = vec.RandomUnit(rng)
	return s.Center.Add(normal.Scale(s.Radius)), normal
}

func (s Sphere) Area() float64 {
	return 4.0 * math.Pi * s.Radius * s.Radius
}

func (s Sphere) Emission() vec.Vec3 {
	return s.Material.Emission
}
