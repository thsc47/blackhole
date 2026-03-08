package engine

import (
	"fmt"
	"runtime"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() {
	// OpenGL needs to run on the main thread
	runtime.LockOSThread()
}

// Window wraps GLFW window and provides management functions
type Window struct {
	handle *glfw.Window
	Width  int
	Height int
	Title  string
}

// NewWindow creates and initializes a new window with OpenGL context
func NewWindow(width, height int, title string) (*Window, error) {
	// Initialize GLFW
	if err := glfw.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize GLFW: %w", err)
	}

	// Set OpenGL version hints (4.1 for macOS compatibility)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True) // Required for macOS
	glfw.WindowHint(glfw.Resizable, glfw.True)
	glfw.WindowHint(glfw.Samples, 4) // MSAA 4x

	// Create window
	handle, err := glfw.CreateWindow(width, height, title, nil, nil)
	if err != nil {
		glfw.Terminate()
		return nil, fmt.Errorf("failed to create window: %w", err)
	}

	handle.MakeContextCurrent()

	// Initialize OpenGL
	if err := gl.Init(); err != nil {
		glfw.Terminate()
		return nil, fmt.Errorf("failed to initialize OpenGL: %w", err)
	}

	// Print OpenGL version
	version := gl.GoStr(gl.GetString(gl.VERSION))
	fmt.Printf("OpenGL version: %s\n", version)

	glslVersion := gl.GoStr(gl.GetString(gl.SHADING_LANGUAGE_VERSION))
	fmt.Printf("GLSL version: %s\n", glslVersion)

	// Enable VSync
	glfw.SwapInterval(1)

	// Set viewport
	gl.Viewport(0, 0, int32(width), int32(height))

	// Enable depth testing
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthFunc(gl.LESS)

	// Enable multisampling
	gl.Enable(gl.MULTISAMPLE)

	window := &Window{
		handle: handle,
		Width:  width,
		Height: height,
		Title:  title,
	}

	// Set framebuffer size callback for window resizing
	handle.SetFramebufferSizeCallback(func(w *glfw.Window, width, height int) {
		window.Width = width
		window.Height = height
		gl.Viewport(0, 0, int32(width), int32(height))
	})

	return window, nil
}

// ShouldClose returns whether the window should close
func (w *Window) ShouldClose() bool {
	return w.handle.ShouldClose()
}

// SwapBuffers swaps the front and back buffers
func (w *Window) SwapBuffers() {
	w.handle.SwapBuffers()
}

// PollEvents processes pending events
func (w *Window) PollEvents() {
	glfw.PollEvents()
}

// Clear clears the screen with the given color
func (w *Window) Clear(r, g, b, a float32) {
	gl.ClearColor(r, g, b, a)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
}

// GetHandle returns the underlying GLFW window handle
func (w *Window) GetHandle() *glfw.Window {
	return w.handle
}

// Close closes the window and terminates GLFW
func (w *Window) Close() {
	w.handle.Destroy()
	glfw.Terminate()
}

// SetCursorMode sets the cursor input mode
func (w *Window) SetCursorMode(mode int) {
	w.handle.SetInputMode(glfw.CursorMode, mode)
}

// GetAspectRatio returns the window's aspect ratio
func (w *Window) GetAspectRatio() float32 {
	return float32(w.Width) / float32(w.Height)
}

// SetTitle sets the window title
func (w *Window) SetTitle(title string) {
	w.Title = title
	w.handle.SetTitle(title)
}
