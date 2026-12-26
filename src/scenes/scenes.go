package scenes

import (
	"math"
	"pathtracer/scene"
	"pathtracer/vec"
)

// Setup is a scene along with the settings that suit it
type Setup struct {
	World      scene.Scene
	Camera     scene.Camera
	ResX, ResY int
	Samples    int // Rays per pixel. More is smoother but slower
	MaxBounces int // How many times a ray can bounce before giving up
}

// CornellBox is a room with a mirror ball and a glass ball
func CornellBox() Setup {
	mirror := scene.Material{Type: scene.Metal, Color: vec.Vec3{X: 0.9, Y: 0.9, Z: 0.9}}
	glass := scene.Material{Type: scene.Glass, Color: vec.Vec3{X: 1, Y: 1, Z: 1}, RefractiveIndex: 1.5}

	return Setup{
		World: cornellRoom(
			scene.Sphere{Center: vec.Vec3{X: -0.45, Y: -0.6, Z: -0.4}, Radius: 0.4, Material: mirror},
			scene.Sphere{Center: vec.Vec3{X: 0.45, Y: -0.6, Z: 0.3}, Radius: 0.4, Material: glass},
		),
		Camera:     cornellCamera(),
		ResX:       400,
		ResY:       400,
		Samples:    10000,
		MaxBounces: 10,
	}
}

// JuliaBox is the same room with a 3D Julia set floating in the middle
func JuliaBox() Setup {
	return Setup{
		World: cornellRoom(
			scene.Julia{
				Center:   vec.Vec3{X: 0, Y: -0.2, Z: 0},
				Scale:    0.6,
				C:        [4]float64{-0.125, -0.256, 0.847, 0.0895},
				Material: scene.Material{Color: vec.Vec3{X: 0.85, Y: 0.6, Z: 0.25}},
			},
		),
		Camera:     cornellCamera(),
		ResX:       1920,
		ResY:       1800,
		Samples:    1000,
		MaxBounces: 10,
	}
}

// A room with a red wall, a green wall and a square ceiling light, plus whatever is put inside.
// The walls are at -1 and 1, open toward the camera. No sky, so the panel is the only light.
func cornellRoom(contents ...scene.Shape) scene.Scene {
	white := scene.Material{Color: vec.Vec3{X: 0.73, Y: 0.73, Z: 0.73}}
	red := scene.Material{Color: vec.Vec3{X: 0.65, Y: 0.05, Z: 0.05}}
	green := scene.Material{Color: vec.Vec3{X: 0.12, Y: 0.45, Z: 0.15}}
	lamp := scene.Material{Emission: vec.Vec3{X: 15, Y: 12, Z: 8}}

	room := []scene.Shape{
		scene.Plane{Point: vec.Vec3{X: 0, Y: -1, Z: 0}, Normal: vec.Vec3{X: 0, Y: 1, Z: 0}, Material: white}, // Floor
		scene.Plane{Point: vec.Vec3{X: 0, Y: 1, Z: 0}, Normal: vec.Vec3{X: 0, Y: -1, Z: 0}, Material: white}, // Ceiling
		scene.Plane{Point: vec.Vec3{X: 0, Y: 0, Z: -1}, Normal: vec.Vec3{X: 0, Y: 0, Z: 1}, Material: white}, // Back
		scene.Plane{Point: vec.Vec3{X: -1, Y: 0, Z: 0}, Normal: vec.Vec3{X: 1, Y: 0, Z: 0}, Material: red},   // Left
		scene.Plane{Point: vec.Vec3{X: 1, Y: 0, Z: 0}, Normal: vec.Vec3{X: -1, Y: 0, Z: 0}, Material: green}, // Right

		// Ceiling light, hung just below the ceiling
		scene.Panel{
			Corner:   vec.Vec3{X: -0.25, Y: 0.99, Z: -0.25},
			EdgeA:    vec.Vec3{X: 0.5, Y: 0, Z: 0},
			EdgeB:    vec.Vec3{X: 0, Y: 0, Z: 0.5},
			Material: lamp,
		},
	}
	return scene.Scene{Shapes: append(room, contents...)}
}

// Far enough back that the room's front opening fills the image
func cornellCamera() scene.Camera {
	return scene.NewCamera(vec.Vec3{X: 0, Y: 0, Z: 3.75}, vec.Vec3{X: 0, Y: 0, Z: 0}, 40)
}

// MirrorBalls is four touching mirror spheres stacked in a pyramid. Light bouncing around the gap between them forms
// a fractal. The camera looks in through one opening, and a different color shines in through each other one.
func MirrorBalls() Setup {
	mirror := scene.Material{Type: scene.Metal, Color: vec.Vec3{X: 0.97, Y: 0.97, Z: 0.97}}
	radius := math.Sqrt2 // Half the distance between centers, so the spheres just touch

	// Each lamp is a huge sphere that nearly fills the view out of its opening
	lamp := func(direction, color vec.Vec3) scene.Sphere {
		return scene.Sphere{Center: direction.Scale(8), Radius: 10, Material: scene.Material{Emission: color}}
	}

	world := scene.Scene{Shapes: []scene.Shape{
		scene.Sphere{Center: vec.Vec3{X: 1, Y: 1, Z: 1}, Radius: radius, Material: mirror},
		scene.Sphere{Center: vec.Vec3{X: 1, Y: -1, Z: -1}, Radius: radius, Material: mirror},
		scene.Sphere{Center: vec.Vec3{X: -1, Y: 1, Z: -1}, Radius: radius, Material: mirror},
		scene.Sphere{Center: vec.Vec3{X: -1, Y: -1, Z: 1}, Radius: radius, Material: mirror},

		lamp(vec.Vec3{X: 1, Y: -1, Z: 1}, vec.Vec3{X: 0.9, Y: 0.08, Z: 0.05}),  // Red, below
		lamp(vec.Vec3{X: -1, Y: 1, Z: 1}, vec.Vec3{X: 0.05, Y: 0.25, Z: 0.9}),  // Blue
		lamp(vec.Vec3{X: 1, Y: 1, Z: -1}, vec.Vec3{X: 0.95, Y: 0.65, Z: 0.05}), // Yellow
	}}

	return Setup{
		World:      world,
		Camera:     scene.NewCamera(vec.Vec3{X: -2.2, Y: -2.2, Z: -2.2}, vec.Vec3{X: 0, Y: 0, Z: 0}, 30),
		ResX:       800,
		ResY:       800,
		Samples:    100,
		MaxBounces: 50, // The fine detail comes from light that bounced many times
	}
}
