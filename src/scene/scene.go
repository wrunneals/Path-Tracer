package scene

import "pathtracer/vec"

// Hits closer than this are ignored. Rounding can leave a hit point slightly below the surface,
// and without this the bounced ray would hit the same surface again (shadow acne).
const minHitDistance float64 = 0.001

// HitInfo describes where a ray met a surface
type HitInfo struct {
	T        float64  // Distance along the ray
	Point    vec.Vec3 // Where it hit
	Normal   vec.Vec3 // Unit vector pointing straight out of the surface
	Material Material
	IsLight  bool // True if light sampling can aim at this shape (see Light)
}

// Shape is anything a ray can hit. Hit returns false on a miss.
type Shape interface {
	Hit(r Ray) (HitInfo, bool)
}

type Scene struct {
	Shapes []Shape

	// Light from the sky, blended by how far up a ray points. Leave both at zero for no sky light.
	HorizonColor, SkyColor vec.Vec3
}

// Sky returns the light arriving along a ray that hit nothing
func (s Scene) Sky(r Ray) vec.Vec3 {
	t := 0.5 * (r.Dir.Y + 1.0) // Dir.Y is -1 to 1, t is 0 to 1
	return vec.Lerp(s.HorizonColor, s.SkyColor, t)
}

// Hit tests every shape and returns the closest hit, since that one blocks the rest
func (s Scene) Hit(r Ray) (HitInfo, bool) {
	var closest HitInfo
	found := false
	for _, shape := range s.Shapes {
		if info, hit := shape.Hit(r); hit && (!found || info.T < closest.T) {
			closest = info
			found = true
		}
	}
	return closest, found
}
