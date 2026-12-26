package scene

import (
	"math"
	"pathtracer/vec"
)

const juliaIterations int = 12      // More gives finer detail, but costs time
const juliaMaxSteps int = 300       // Steps along a ray before giving up
const juliaThreshold float64 = 5e-4 // Closer than this counts as a hit. Sets the finest visible detail

// Julia is a 3D slice of a quaternion Julia set, z = z^2 + c. A quaternion is like a complex number with
// three imaginary parts. Works with matte and metal, but not glass, since distances inside aren't known.
type Julia struct {
	Center   vec.Vec3
	Scale    float64    // Size, the whole shape fits within about 1.5 times this from the center
	C        [4]float64 // The constant that decides the shape: real part, then i, j, k
	Material Material
}

// Hit steps along the ray by the estimated distance to the surface, until it is close enough or has passed it
func (j Julia) Hit(r Ray) (HitInfo, bool) {
	// Only march inside a sphere that is certain to contain the whole shape
	bounds := Sphere{Center: j.Center, Radius: j.Scale*j.boundingRadius() + 2*juliaThreshold}
	oc := r.Origin.Sub(bounds.Center)
	b := oc.Dot(r.Dir)
	discriminant := b*b - (oc.Dot(oc) - bounds.Radius*bounds.Radius)
	if discriminant < 0 {
		return HitInfo{}, false
	}
	root := math.Sqrt(discriminant)
	t := math.Max(-b-root, minHitDistance)
	end := -b + root

	for i := 0; i < juliaMaxSteps && t < end; i++ {
		point := r.At(t)
		distance := j.distance(point)
		if distance < juliaThreshold {
			normal := j.normal(point)
			if away := normal.Dot(r.Dir); away > 0 {
				// Bumps too small to see can face away from the ray. Tilt the normal until it is side on
				normal = normal.Sub(r.Dir.Scale(1.001 * away)).Normalize()
			}
			return HitInfo{T: t, Point: j.lift(point, normal), Normal: normal, Material: j.Material}, true
		}
		t += distance
	}
	return HitInfo{}, false
}

// Points further out than this always escape, so none of the shape is beyond it
func (j Julia) boundingRadius() float64 {
	c := math.Sqrt(j.C[0]*j.C[0] + j.C[1]*j.C[1] + j.C[2]*j.C[2] + j.C[3]*j.C[3])
	return (1.0 + math.Sqrt(1.0+4.0*c)) / 2.0
}

// Estimates how far a point is from the surface, never more than the true distance.
// Iterates z = z^2 + c while tracking how fast nearby points spread apart. Returns 0 inside the shape.
func (j Julia) distance(p vec.Vec3) float64 {
	p = p.Sub(j.Center).Scale(1.0 / j.Scale)
	a, b, c, d := p.X, p.Y, p.Z, 0.0 // The slice is where the fourth part is 0
	spread := 1.0                    // Size of the derivative of z
	mag2 := a*a + b*b + c*c + d*d
	for i := 0; i < juliaIterations; i++ {
		spread *= 2.0 * math.Sqrt(mag2)
		// Quaternion square: the real part is a^2 - b^2 - c^2 - d^2, the rest are 2ab, 2ac, 2ad
		a, b, c, d = a*a-b*b-c*c-d*d+j.C[0], 2*a*b+j.C[1], 2*a*c+j.C[2], 2*a*d+j.C[3]
		mag2 = a*a + b*b + c*c + d*d
		if mag2 > 1e6 {
			break
		}
	}
	if mag2 <= 4.0 {
		return 0
	}
	mag := math.Sqrt(mag2)
	return 0.5 * mag * math.Log(mag) / spread * j.Scale
}

// Moves a point off the surface, so bounced rays don't start out already touching it
func (j Julia) lift(p, normal vec.Vec3) vec.Vec3 {
	lifted := p
	for height := 2 * juliaThreshold; height < 20*juliaThreshold; height *= 1.5 {
		lifted = p.Add(normal.Scale(height))
		if j.distance(lifted) > juliaThreshold {
			break
		}
	}
	return lifted
}

// The distance grows fastest straight away from the surface, so measure how it changes along each axis
func (j Julia) normal(p vec.Vec3) vec.Vec3 {
	h := 2 * juliaThreshold // Wide enough to smooth over bumps too small to see
	dx, dy, dz := vec.Vec3{X: h}, vec.Vec3{Y: h}, vec.Vec3{Z: h}
	n := vec.Vec3{
		X: j.distance(p.Add(dx)) - j.distance(p.Sub(dx)),
		Y: j.distance(p.Add(dy)) - j.distance(p.Sub(dy)),
		Z: j.distance(p.Add(dz)) - j.distance(p.Sub(dz)),
	}
	if n == (vec.Vec3{}) {
		return p.Sub(j.Center).Normalize() // Completely surrounded, any direction out will do
	}
	return n.Normalize()
}
