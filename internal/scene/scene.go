package scene

import (
	"fmt"
	"time"

	"github.com/thsc47/black-hole-simulation/internal/engine"
	"github.com/thsc47/black-hole-simulation/internal/graphics"
	"github.com/thsc47/black-hole-simulation/internal/physics"

	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/go-gl/mathgl/mgl32"
)

// Scene manages the black hole simulation scene
type Scene struct {
	// Graphics
	Camera   *graphics.Camera
	Shader   *graphics.Shader
	Renderer *engine.Renderer

	// Physics
	BlackHole     *physics.BlackHole
	AccretionDisk *physics.AccretionDisk

	// Animation
	Time          float32
	DeltaTime     float32
	LastFrameTime time.Time
	Paused        bool
	TimeScale     float32

	// Input
	InputManager *engine.InputManager
	Window       *engine.Window

	// Camera control
	MouseSensitivity float32
	ZoomSensitivity  float32
	PanSensitivity   float32

	// Statistics
	FrameCount int
	FPS        float32
	LastFPSUpdate time.Time
}

// NewScene creates a new simulation scene
func NewScene(window *engine.Window) (*Scene, error) {
	// Create camera
	cameraPos := mgl32.Vec3{0, 5, 15}
	cameraTarget := mgl32.Vec3{0, 0, 0}
	camera := graphics.NewCamera(cameraPos, cameraTarget, window.GetAspectRatio())

	// Enable auto-rotate for animation
	camera.SetAutoRotate(true)
	camera.AutoRotateSpeed = 5.0 // 5 degrees per second

	// Load shader
	shader, err := graphics.NewShader(
		"assets/shaders/blackhole.vert",
		"assets/shaders/blackhole.frag",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load shader: %w", err)
	}

	// Create renderer
	renderer := engine.NewRenderer()

	// Create black hole (10 solar masses)
	blackHole := physics.NewBlackHole(mgl32.Vec3{0, 0, 0}, 10.0)

	// Create accretion disk
	accretionDisk := physics.NewAccretionDisk(blackHole)

	// Create input manager
	inputManager := engine.NewInputManager(window.GetHandle())

	// Print black hole info
	info := blackHole.GetInfo()
	fmt.Println("\n=== Black Hole Configuration ===")
	fmt.Printf("Mass: %.1f solar masses\n", info["mass_solar_masses"])
	fmt.Printf("Schwarzschild radius: %.2f m\n", info["schwarzschild_radius_m"])
	fmt.Printf("Photon sphere radius: %.4f (sim units)\n", info["photon_sphere_radius"])
	fmt.Printf("ISCO radius: %.4f (sim units)\n", info["isco_radius"])
	fmt.Printf("Accretion disk inner radius: %.4f (sim units)\n", accretionDisk.InnerRadius)
	fmt.Printf("Accretion disk outer radius: %.4f (sim units)\n", accretionDisk.OuterRadius)
	fmt.Println("================================\n")

	scene := &Scene{
		Camera:           camera,
		Shader:           shader,
		Renderer:         renderer,
		BlackHole:        blackHole,
		AccretionDisk:    accretionDisk,
		Time:             0.0,
		DeltaTime:        0.0,
		LastFrameTime:    time.Now(),
		Paused:           false,
		TimeScale:        1.0,
		InputManager:     inputManager,
		Window:           window,
		MouseSensitivity: 0.1,
		ZoomSensitivity:  0.5,
		PanSensitivity:   0.01,
		FrameCount:       0,
		FPS:              0.0,
		LastFPSUpdate:    time.Now(),
	}

	return scene, nil
}

// Update updates the scene state
func (s *Scene) Update() {
	// Calculate delta time
	now := time.Now()
	s.DeltaTime = float32(now.Sub(s.LastFrameTime).Seconds())
	s.LastFrameTime = now

	// Apply time scale
	scaledDelta := s.DeltaTime * s.TimeScale

	if !s.Paused {
		s.Time += scaledDelta

		// Update camera animation
		s.Camera.Update(scaledDelta)

		// Update accretion disk animation
		s.AccretionDisk.Update(scaledDelta)
	}

	// Handle input
	s.handleInput()

	// Update camera aspect ratio if window was resized
	s.Camera.SetAspectRatio(s.Window.GetAspectRatio())

	// Update FPS counter
	s.FrameCount++
	if now.Sub(s.LastFPSUpdate).Seconds() >= 1.0 {
		s.FPS = float32(s.FrameCount) / float32(now.Sub(s.LastFPSUpdate).Seconds())
		s.FrameCount = 0
		s.LastFPSUpdate = now

		// Update window title with FPS
		title := fmt.Sprintf("Black Hole Simulation - FPS: %.1f", s.FPS)
		s.Window.SetTitle(title)
	}

	// Reset per-frame input state
	s.InputManager.Update()
}

// handleInput processes user input
func (s *Scene) handleInput() {
	// Toggle pause
	if s.InputManager.IsKeyPressed(glfw.KeySpace) {
		s.Paused = !s.Paused
		// Small delay to prevent multiple toggles
		time.Sleep(200 * time.Millisecond)
	}

	// Toggle auto-rotate
	if s.InputManager.IsKeyPressed(glfw.KeyR) {
		s.Camera.SetAutoRotate(!s.Camera.AutoRotate)
		time.Sleep(200 * time.Millisecond)
	}

	// Speed up/slow down time
	if s.InputManager.IsKeyPressed(glfw.KeyEqual) || s.InputManager.IsKeyPressed(glfw.KeyKPAdd) {
		s.TimeScale *= 1.2
		fmt.Printf("Time scale: %.2fx\n", s.TimeScale)
	}
	if s.InputManager.IsKeyPressed(glfw.KeyMinus) || s.InputManager.IsKeyPressed(glfw.KeyKPSubtract) {
		s.TimeScale /= 1.2
		if s.TimeScale < 0.1 {
			s.TimeScale = 0.1
		}
		fmt.Printf("Time scale: %.2fx\n", s.TimeScale)
	}

	// Reset camera
	if s.InputManager.IsKeyPressed(glfw.KeyHome) {
		s.Camera.Reset(mgl32.Vec3{0, 5, 15}, mgl32.Vec3{0, 0, 0})
	}

	// Mouse controls
	if s.InputManager.IsMouseButtonPressed(glfw.MouseButtonLeft) {
		deltaX, deltaY := s.InputManager.GetMouseDelta()
		s.Camera.Orbit(
			float32(deltaX)*s.MouseSensitivity,
			float32(deltaY)*s.MouseSensitivity,
		)
	}

	// Pan with right mouse button
	if s.InputManager.IsMouseButtonPressed(glfw.MouseButtonRight) {
		deltaX, deltaY := s.InputManager.GetMouseDelta()
		s.Camera.Pan(
			-float32(deltaX)*s.PanSensitivity,
			float32(deltaY)*s.PanSensitivity,
		)
	}

	// Zoom with scroll wheel
	_, scrollY := s.InputManager.GetScrollOffset()
	if scrollY != 0 {
		s.Camera.Zoom(-float32(scrollY) * s.ZoomSensitivity)
	}

	// Keyboard camera controls
	orbitSpeed := 50.0 * s.DeltaTime
	if s.InputManager.IsKeyPressed(glfw.KeyLeft) || s.InputManager.IsKeyPressed(glfw.KeyA) {
		s.Camera.Orbit(-orbitSpeed, 0)
	}
	if s.InputManager.IsKeyPressed(glfw.KeyRight) || s.InputManager.IsKeyPressed(glfw.KeyD) {
		s.Camera.Orbit(orbitSpeed, 0)
	}
	if s.InputManager.IsKeyPressed(glfw.KeyUp) || s.InputManager.IsKeyPressed(glfw.KeyW) {
		s.Camera.Orbit(0, orbitSpeed)
	}
	if s.InputManager.IsKeyPressed(glfw.KeyDown) || s.InputManager.IsKeyPressed(glfw.KeyS) {
		s.Camera.Orbit(0, -orbitSpeed)
	}

	// Zoom with Q/E
	zoomSpeed := 5.0 * s.DeltaTime
	if s.InputManager.IsKeyPressed(glfw.KeyQ) {
		s.Camera.Zoom(zoomSpeed)
	}
	if s.InputManager.IsKeyPressed(glfw.KeyE) {
		s.Camera.Zoom(-zoomSpeed)
	}
}

// Render renders the scene
func (s *Scene) Render() {
	// Clear screen
	s.Window.Clear(0.0, 0.0, 0.0, 1.0)

	// Use shader
	s.Shader.Use()

	// Set uniforms
	s.Shader.SetVec3("cameraPos", s.Camera.Position)
	s.Shader.SetMat4("viewMatrix", s.Camera.GetViewMatrix())

	// Calculate inverse view matrix for ray direction transformation
	invViewMatrix := s.Camera.GetViewMatrix().Inv()
	s.Shader.SetMat4("invViewMatrix", invViewMatrix)

	s.Shader.SetMat4("projMatrix", s.Camera.GetProjectionMatrix())
	s.Shader.SetFloat("time", s.Time)

	// Black hole parameters
	s.Shader.SetVec3("blackHolePos", s.BlackHole.Position)
	s.Shader.SetFloat("blackHoleMass", float32(s.BlackHole.Mass))
	s.Shader.SetFloat("schwarzschildRadius", s.BlackHole.Radius)

	// Screen parameters
	s.Shader.SetFloat("aspectRatio", s.Camera.AspectRatio)

	// Render fullscreen quad
	s.Renderer.RenderFullscreenQuad()
}

// Cleanup cleans up scene resources
func (s *Scene) Cleanup() {
	s.Shader.Delete()
	s.Renderer.Cleanup()
}

// PrintControls prints control instructions
func (s *Scene) PrintControls() {
	fmt.Println("\n=== Controls ===")
	fmt.Println("Mouse Left: Orbit camera")
	fmt.Println("Mouse Right: Pan camera")
	fmt.Println("Mouse Wheel: Zoom")
	fmt.Println("Arrow Keys / WASD: Orbit camera")
	fmt.Println("Q/E: Zoom in/out")
	fmt.Println("Space: Pause/Resume")
	fmt.Println("R: Toggle auto-rotate")
	fmt.Println("+/-: Increase/Decrease time scale")
	fmt.Println("Home: Reset camera")
	fmt.Println("ESC: Exit")
	fmt.Println("================\n")
}
