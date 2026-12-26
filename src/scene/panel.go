package scene

import "pathtracer/vec"

// Panel is a flat rectangle, visible from both sides. If it glows, it only does so on its front, the side
// that EdgeA x EdgeB points to. Swap the edges to turn it around.
type Panel struct {
	Corner       vec.Vec3
	EdgeA, EdgeB vec.Vec3 // From the corner along two sides. Must be perpendicular
	Material     Material
}

// Hit finds where the ray crosses the panel's plane, then checks that the point is inside the rectangle
func (p Panel) Hit(r Ray) (HitInfo, bool) {
	normal := p.EdgeA.Cross(p.EdgeB).Normalize()
	info, hit := Plane{Point: p.Corner, Normal: normal, Material: p.Material}.Hit(r)
	if !hit {
		return HitInfo{}, false
	}

	// How far along each edge the point is, from 0 at the corner to 1 at the far end
	fromCorner := info.Point.Sub(p.Corner)
	a := fromCorner.Dot(p.EdgeA) / p.EdgeA.Dot(p.EdgeA)
	b := fromCorner.Dot(p.EdgeB) / p.EdgeB.Dot(p.EdgeB)
	if a < 0 || a > 1 || b < 0 || b > 1 {
		return HitInfo{}, false
	}
	info.IsLight = true
	return info, true
}
