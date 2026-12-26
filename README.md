# Path Tracer in GO

A simple path tracer written in GO using Cluade Code. Can be used to render fractals?</br>
_Disclaimer: Most of this README is also written by Claude_
<br>
<img src="res/cornell-box.png" alt="Cornell box with a mirror ball and a glass ball" width=600 /> <br>

## Running
Requires GO 1.23 or newer. Run from the `src` folder, since the output path is relative to it:
```
cd src
go run .
```
The image is saved as `output.png` in the main project folder. The Cornell box above (800x800, 100 samples per pixel) takes about 40 seconds on my machine.

## Features
- Matte, mirror, rough metal and glass materials
- Glowing spheres, planes and panels as lights, plus an optional sky
- Anti-aliasing and gamma correction
- Light sampling for less grain
- Renders on all CPU cores

## Julia set
A 3D slice of a quaternion Julia set. It uses the same `z = z * z + c` as the 2D version, but on numbers with four parts. Rays find the surface by stepping along an estimated distance (ray marching), then bounce off it like any other shape.

<img src="res/Julia Box.png" alt="3D Julia set floating in the Cornell box" width=600 /> <br>
Samples: 1000 at 1920x1080

## Code
Everything is in `src`:
- main.go - Picks a scene, renders it and saves the image.
- scenes/scenes.go - The scenes, each with its own camera and settings.
- renderer/renderer.go - Worker pool, bounce loop and material rules.
- scene/ - Camera, shapes, materials and lights.
- vec/vec.go - 3D vector math.

## Making a scene
Scenes are functions in scenes/scenes.go, such as `CornellBox()`, `MirrorBalls()` and `JuliaBox()`. Pick one at the top of main.go. Each has a list of shapes with materials:
```
gold := scene.Material{Type: scene.Metal, Color: vec.Vec3{X: 1, Y: 0.71, Z: 0.29}, Roughness: 0.2}
ball := scene.Sphere{Center: vec.Vec3{X: 0, Y: 0, Z: -3}, Radius: 1, Material: gold}
```

| Material | Settings |
|---|---|
| Matte (default) | `Color` |
| `scene.Metal` | `Color`, `Roughness` (0 is a perfect mirror) |
| `scene.Glass` | `Color`, `RefractiveIndex` (glass is 1.5) |

Add `Emission` to a material to make it glow. Panels only glow on the side `EdgeA x EdgeB` points to, so swap the edges if a light stays dark.

Useful settings:
- `Samples` in each scene - Rays per pixel. Try 10 for quick tests.
- `MaxBounces` in each scene - How many times a ray can bounce. 10 suits most scenes, the mirror balls use 50.
- `coloringMode` in renderer.go - `"normal"` and `"flat"` are fast views for checking a scene's layout.

## Known limits
- The Julia set can't be made of glass, and is slower to render than the other shapes.
- Light focused through glass is still grainy, since it can only be found by luck.
- Rough metal is slightly too dark near its edges.
- A light almost touching the matte surface it shines on can cause bright specks.
