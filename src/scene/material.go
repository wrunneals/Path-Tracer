package scene

import "pathtracer/vec"

// MaterialType picks the rule for how rays bounce off a surface
type MaterialType int

const (
	Diffuse MaterialType = iota // Matte, bounces in random directions. The default
	Metal                       // Reflects like a mirror, blurred by Roughness
	Glass                       // Reflects some rays and bends the rest through
)

// Material describes what a surface does with light
type Material struct {
	Type      MaterialType
	Color     vec.Vec3 // Fraction of red, green and blue reflected (0 to 1)
	Emission  vec.Vec3 // Light the surface gives off. Zero for most things, can be above 1 for lamps
	Roughness float64  // Metal only. 0 is a perfect mirror, 1 is very blurry

	// Glass only. How strongly it bends light: water 1.33, glass 1.5, diamond 2.4
	RefractiveIndex float64
}
