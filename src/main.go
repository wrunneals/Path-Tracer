package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"pathtracer/renderer"
	"pathtracer/scenes"
)

const outputPath string = "../output.png" // Relative to the folder you run from

func main() {
	setup := scenes.JuliaBox() // Pick a scene from scenes/scenes.go

	imgOut := renderer.RenderImage(setup.Camera, setup.World, setup.ResX, setup.ResY, setup.Samples, setup.MaxBounces)

	fullPath, err := filepath.Abs(outputPath)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(fullPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, imgOut); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully rendered", fullPath)
}
