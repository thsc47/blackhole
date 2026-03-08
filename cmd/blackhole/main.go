package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/thsc47/black-hole-simulation/internal/engine"
	"github.com/thsc47/black-hole-simulation/internal/scene"

	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() {
	// OpenGL requires running on the main thread
	runtime.LockOSThread()
}

func main() {
	fmt.Println("=== Black Hole Simulation ===")
	fmt.Println("Starting...")

	// Create window
	window, err := engine.NewWindow(1920, 1080, "Black Hole Simulation")
	if err != nil {
		log.Fatalf("Failed to create window: %v", err)
	}
	defer window.Close()

	// Setup exit on ESC key
	window.GetHandle().SetKeyCallback(func(w *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
		if key == glfw.KeyEscape && action == glfw.Press {
			w.SetShouldClose(true)
		}
	})

	// Create scene
	simulationScene, err := scene.NewScene(window)
	if err != nil {
		log.Fatalf("Failed to create scene: %v", err)
	}
	defer simulationScene.Cleanup()

	// Print controls
	simulationScene.PrintControls()

	fmt.Println("Simulation started!")
	fmt.Println("Press ESC to exit\n")

	// Main render loop
	for !window.ShouldClose() {
		// Update scene
		simulationScene.Update()

		// Render scene
		simulationScene.Render()

		// Swap buffers and poll events
		window.SwapBuffers()
		window.PollEvents()
	}

	fmt.Println("\nSimulation ended.")
}
