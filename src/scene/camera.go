package scene

import (
	"math"
	"pathtracer/vec"
)

// Ray is a half line: every point Origin + t * Dir where t > 0
type Ray struct {
	Origin, Dir vec.Vec3
}

// At returns the point a distance t along the ray
func (r Ray) At(t float64) vec.Vec3 {
	return r.Origin.Add(r.Dir.Scale(t))
}

type Camera struct {
	position           vec.Vec3
	forward, right, up vec.Vec3 // Unit vectors, all perpendicular
	halfHeight         float64  // Half the image plane height, 1 unit in front of the camera
}

// NewCamera places a camera at position, aimed at target. fov is the vertical field of view in degrees.
// The camera can't look straight up or down, since "right" would be undefined.
func NewCamera(position, target vec.Vec3, fov float64) Camera {
	worldUp := vec.Vec3{X: 0, Y: 1, Z: 0}
	forward := target.Sub(position).Normalize()
	right := forward.Cross(worldUp).Normalize()
	up := right.Cross(forward)
	return Camera{
		position:   position,
		forward:    forward,
		right:      right,
		up:         up,
		halfHeight: math.Tan(fov * math.Pi / 180.0 / 2.0),
	}
}

// GetRay returns the ray through the image plane at (u, v).
// v goes from -1 (bottom) to 1 (top), u from -aspectRatio (left) to aspectRatio (right).
func (c Camera) GetRay(u, v float64) Ray {
	dir := c.forward.
		Add(c.right.Scale(u * c.halfHeight)).
		Add(c.up.Scale(v * c.halfHeight))
	return Ray{Origin: c.position, Dir: dir.Normalize()}
}
