package engine

import (
	"github.com/go-gl/glfw/v3.3/glfw"
)

// InputManager handles keyboard and mouse input
type InputManager struct {
	window *glfw.Window

	// Keyboard state
	keys map[glfw.Key]bool

	// Mouse state
	mouseX, mouseY         float64
	lastMouseX, lastMouseY float64
	firstMouse             bool
	mouseDeltaX, mouseDeltaY float64

	// Mouse button state
	mouseButtons map[glfw.MouseButton]bool

	// Scroll offset
	scrollX, scrollY float64
}

// NewInputManager creates a new input manager
func NewInputManager(window *glfw.Window) *InputManager {
	im := &InputManager{
		window:       window,
		keys:         make(map[glfw.Key]bool),
		mouseButtons: make(map[glfw.MouseButton]bool),
		firstMouse:   true,
	}

	// Set up callbacks
	window.SetKeyCallback(im.keyCallback)
	window.SetCursorPosCallback(im.cursorPosCallback)
	window.SetMouseButtonCallback(im.mouseButtonCallback)
	window.SetScrollCallback(im.scrollCallback)

	return im
}

// keyCallback handles keyboard input
func (im *InputManager) keyCallback(w *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
	if action == glfw.Press {
		im.keys[key] = true
	} else if action == glfw.Release {
		im.keys[key] = false
	}
}

// cursorPosCallback handles mouse movement
func (im *InputManager) cursorPosCallback(w *glfw.Window, xpos, ypos float64) {
	if im.firstMouse {
		im.lastMouseX = xpos
		im.lastMouseY = ypos
		im.firstMouse = false
	}

	im.mouseDeltaX = xpos - im.lastMouseX
	im.mouseDeltaY = im.lastMouseY - ypos // Reversed since y-coordinates go from bottom to top

	im.lastMouseX = xpos
	im.lastMouseY = ypos

	im.mouseX = xpos
	im.mouseY = ypos
}

// mouseButtonCallback handles mouse button input
func (im *InputManager) mouseButtonCallback(w *glfw.Window, button glfw.MouseButton, action glfw.Action, mods glfw.ModifierKey) {
	if action == glfw.Press {
		im.mouseButtons[button] = true
	} else if action == glfw.Release {
		im.mouseButtons[button] = false
	}
}

// scrollCallback handles scroll input
func (im *InputManager) scrollCallback(w *glfw.Window, xoff, yoff float64) {
	im.scrollX = xoff
	im.scrollY = yoff
}

// Update resets per-frame input state
func (im *InputManager) Update() {
	// Reset mouse delta and scroll after each frame
	im.mouseDeltaX = 0
	im.mouseDeltaY = 0
	im.scrollX = 0
	im.scrollY = 0
}

// IsKeyPressed returns true if the key is currently pressed
func (im *InputManager) IsKeyPressed(key glfw.Key) bool {
	return im.keys[key]
}

// IsMouseButtonPressed returns true if the mouse button is currently pressed
func (im *InputManager) IsMouseButtonPressed(button glfw.MouseButton) bool {
	return im.mouseButtons[button]
}

// GetMousePosition returns the current mouse position
func (im *InputManager) GetMousePosition() (float64, float64) {
	return im.mouseX, im.mouseY
}

// GetMouseDelta returns the mouse movement since last frame
func (im *InputManager) GetMouseDelta() (float64, float64) {
	return im.mouseDeltaX, im.mouseDeltaY
}

// GetScrollOffset returns the scroll offset since last frame
func (im *InputManager) GetScrollOffset() (float64, float64) {
	return im.scrollX, im.scrollY
}

// SetCursorMode sets the cursor input mode
func (im *InputManager) SetCursorMode(mode int) {
	im.window.SetInputMode(glfw.CursorMode, mode)
}
