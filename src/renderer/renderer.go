package renderer

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"pathtracer/scene"
	"pathtracer/vec"
	"runtime"
	"sync"
)

// "light" is the path tracer. For testing, "normal" shows the direction each surface faces
// and "flat" shows each shape's own color.
const coloringMode string = "light"
const gamma float64 = 2.2

// Aim rays at lights from matte surfaces instead of only finding them by luck. Same brightness, less grain.
const sampleLights bool = true
const airIndex float64 = 1.0 // Refractive index of air

// Main function to be called to generate the image. Each pixel is the average of samples rays.
func RenderImage(cam scene.Camera, world scene.Scene, resX, resY, samples, maxBounces int) *image.RGBA {
	lights := world.Lights()
	imgOut := image.NewRGBA(image.Rect(0, 0, resX, resY))

	// Render by rows for each worker
	rows := make(chan int, resY)
	for y := 0; y < resY; y++ {
		rows <- y
	}
	close(rows)

	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				// Seeded by row, so the same settings always give the same image
				rng := rand.New(rand.NewPCG(uint64(y), 0))
				for x := 0; x < resX; x++ {
					imgOut.SetRGBA(x, y, toRGBA(samplePixel(cam, world, lights, x, y, resX, resY, samples, maxBounces, rng)))
				}
			}
		}()
	}
	wg.Wait()
	return imgOut
}

// Averages the colors seen through random points inside a pixel
func samplePixel(cam scene.Camera, world scene.Scene, lights []scene.Light, x, y, resX, resY, samples, maxBounces int, rng *rand.Rand) vec.Vec3 {
	sum := vec.Vec3{}
	for i := 0; i < samples; i++ {
		u, v := mapPixel(float64(x)+rng.Float64(), float64(y)+rng.Float64(), resX, resY)
		sum = sum.Add(trace(cam.GetRay(u, v), world, lights, maxBounces, rng))
	}
	return sum.Scale(1.0 / float64(samples))
}

// Maps a point in pixels to image plane coordinates (see Camera.GetRay).
// Pixel (x, y) covers x to x+1 and y to y+1.
func mapPixel(x, y float64, resX, resY int) (float64, float64) {
	aspectRatio := float64(resX) / float64(resY)
	u := (2.0*x/float64(resX) - 1.0) * aspectRatio
	v := 1.0 - 2.0*y/float64(resY) // Flipped, pixel y points down
	return u, v
}

// Returns the color seen along a ray
func trace(r scene.Ray, world scene.Scene, lights []scene.Light, maxBounces int, rng *rand.Rand) vec.Vec3 {
	if coloringMode == "light" {
		return traceLight(r, world, lights, maxBounces, rng)
	}

	info, hit := world.Hit(r)
	if !hit {
		return world.Sky(r)
	}
	if coloringMode == "normal" {
		return normalColor(info.Normal)
	}
	return info.Material.Color
}

// Follows a ray as it bounces around the scene, collecting light from glowing surfaces and the sky
func traceLight(r scene.Ray, world scene.Scene, lights []scene.Light, maxBounces int, rng *rand.Rand) vec.Vec3 {
	light := vec.Vec3{}                     // Collected so far
	remaining := vec.Vec3{X: 1, Y: 1, Z: 1} // Fraction of light that survives the bounces so far
	aimedAtLights := false                  // True if the last surface already collected light straight from the lights
	for i := 0; i <= maxBounces; i++ {
		info, hit := world.Hit(r)
		if !hit {
			return light.Add(remaining.Mul(world.Sky(r)))
		}
		if !info.IsLight || (!aimedAtLights && r.Dir.Dot(info.Normal) < 0) {
			// Skipped if the last surface aimed at this light, or it would be counted twice.
			// Also skipped on the back of a light, which doesn't glow.
			light = light.Add(remaining.Mul(info.Material.Emission))
		}
		remaining = remaining.Mul(info.Material.Color)
		if remaining == (vec.Vec3{}) {
			return light // Nothing further along can add any light
		}

		// Only matte surfaces aim at lights. Metal and glass send light in too few directions to line up.
		// Skipped on the last bounce, so maxBounces means the same with and without it.
		aimedAtLights = sampleLights && info.Material.Type == scene.Diffuse && i < maxBounces
		if aimedAtLights {
			light = light.Add(remaining.Mul(directLight(r.Dir, info, world, lights, rng)))
		}

		dir, ok := bounce(r.Dir, info, rng)
		if !ok {
			return light // Absorbed by the surface
		}
		r = scene.Ray{Origin: info.Point, Dir: dir}
	}
	return light // Out of bounces, so ignore any light from further along
}

// Returns the light reaching a matte surface straight from the lights, by aiming at a random point on each.
// The surface color is left out, since the caller has already applied it.
func directLight(dir vec.Vec3, info scene.HitInfo, world scene.Scene, lights []scene.Light, rng *rand.Rand) vec.Vec3 {
	normal := info.Normal
	if dir.Dot(normal) > 0 {
		normal = normal.Scale(-1) // Hit from the inside, so face the normal toward the ray
	}

	total := vec.Vec3{}
	for _, l := range lights {
		point, lightNormal := l.SamplePoint(rng)
		toLight := point.Sub(info.Point)
		distance := toLight.Length()
		shadowRay := scene.Ray{Origin: info.Point, Dir: toLight.Scale(1.0 / distance)}

		cosSurface := shadowRay.Dir.Dot(normal)
		cosLight := -shadowRay.Dir.Dot(lightNormal)
		if cosSurface <= 0 || cosLight <= 0 || world.Blocked(shadowRay, distance) {
			continue // Facing away from each other, or something is in the way
		}
		total = total.Add(l.Emission().Scale(cosSurface * cosLight * l.Area() / (math.Pi * distance * distance)))
	}
	return total
}

// Picks the direction a ray leaves a surface, depending on its material. Returns false if it is absorbed.
func bounce(dir vec.Vec3, info scene.HitInfo, rng *rand.Rand) (vec.Vec3, bool) {
	normal := info.Normal
	entering := dir.Dot(normal) < 0
	if !entering {
		normal = normal.Scale(-1) // Hit from the inside, so face the normal toward the ray
	}
	switch info.Material.Type {
	case scene.Metal:
		return bounceMetal(dir, normal, info.Material.Roughness, rng)
	case scene.Glass:
		if entering {
			return bounceGlass(dir, normal, airIndex, info.Material.RefractiveIndex, rng), true
		}
		return bounceGlass(dir, normal, info.Material.RefractiveIndex, airIndex, rng), true
	default:
		return bounceDiffuse(normal, rng), true
	}
}

// Randomly reflects or bends a ray going from a material with refractive index n1 into one with n2.
// The chance of reflecting is the fraction of light that really reflects at this angle.
func bounceGlass(dir, normal vec.Vec3, n1, n2 float64, rng *rand.Rand) vec.Vec3 {
	// Snell's law: n1 * sin1 = n2 * sin2
	ratio := n1 / n2
	cos1 := math.Min(-dir.Dot(normal), 1.0)
	sin2Squared := ratio * ratio * (1.0 - cos1*cos1)
	if sin2Squared >= 1.0 {
		return dir.Reflect(normal) // Too shallow to get out, total internal reflection
	}
	cos2 := math.Sqrt(1.0 - sin2Squared)

	if rng.Float64() < fresnel(cos1, cos2, n1, n2) {
		return dir.Reflect(normal)
	}
	return dir.Scale(ratio).Add(normal.Scale(ratio*cos1 - cos2)).Normalize()
}

// Returns the fraction of light reflected where two clear materials meet.
// Light has two polarizations that reflect differently. Ordinary light is an even mix, so average them.
func fresnel(cos1, cos2, n1, n2 float64) float64 {
	s := (n1*cos1 - n2*cos2) / (n1*cos1 + n2*cos2)
	p := (n1*cos2 - n2*cos1) / (n1*cos2 + n2*cos1)
	return (s*s + p*p) / 2.0
}

// Reflects like a mirror, then shifts the direction by a random amount up to roughness.
// Returns false if the shift pushed the ray into the surface.
func bounceMetal(dir, normal vec.Vec3, roughness float64, rng *rand.Rand) (vec.Vec3, bool) {
	reflected := dir.Reflect(normal)
	if roughness > 0 {
		reflected = reflected.Add(vec.RandomUnit(rng).Scale(roughness)).Normalize()
	}
	return reflected, reflected.Dot(normal) > 0
}

// Picks a random direction off a matte surface. Directions near the normal are more likely, in
// proportion to cos(theta), so the cosine in the rendering equation is already accounted for.
func bounceDiffuse(normal vec.Vec3, rng *rand.Rand) vec.Vec3 {
	bounced := normal.Add(vec.RandomUnit(rng))
	if bounced.Length() < 1e-8 {
		return normal // The two cancelled out, which can't be normalized
	}
	return bounced.Normalize()
}

// Maps a normal's x, y and z (each -1 to 1) to red, green and blue (each 0 to 1)
func normalColor(n vec.Vec3) vec.Vec3 {
	return n.Add(vec.Vec3{X: 1, Y: 1, Z: 1}).Scale(0.5)
}

// Converts a color with 0 to 1 channels to 8 bit, gamma correcting light for the screen
func toRGBA(c vec.Vec3) color.RGBA {
	if coloringMode == "light" {
		c = vec.Vec3{X: math.Pow(c.X, 1/gamma), Y: math.Pow(c.Y, 1/gamma), Z: math.Pow(c.Z, 1/gamma)}
	}
	return color.RGBA{R: toByte(c.X), G: toByte(c.Y), B: toByte(c.Z), A: 255}
}

func toByte(val float64) uint8 {
	return uint8(math.Round(math.Min(math.Max(val, 0.0), 1.0) * 255.0))
}
