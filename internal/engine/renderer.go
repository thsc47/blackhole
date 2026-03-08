package engine

import (
	"github.com/go-gl/gl/v4.1-core/gl"
)

// Renderer handles rendering operations
type Renderer struct {
	vao uint32
	vbo uint32
}

// NewRenderer creates a new renderer and sets up a fullscreen quad
func NewRenderer() *Renderer {
	r := &Renderer{}
	r.setupFullscreenQuad()
	return r
}

// setupFullscreenQuad creates a fullscreen quad for ray marching
func (r *Renderer) setupFullscreenQuad() {
	// Fullscreen quad vertices (NDC coordinates)
	// Two triangles forming a quad covering the entire screen
	vertices := []float32{
		// Position (X, Y, Z)
		-1.0, -1.0, 0.0, // Bottom left
		1.0, -1.0, 0.0, // Bottom right
		1.0, 1.0, 0.0, // Top right

		-1.0, -1.0, 0.0, // Bottom left
		1.0, 1.0, 0.0, // Top right
		-1.0, 1.0, 0.0, // Top left
	}

	// Generate and bind VAO
	gl.GenVertexArrays(1, &r.vao)
	gl.BindVertexArray(r.vao)

	// Generate and bind VBO
	gl.GenBuffers(1, &r.vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, r.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(vertices), gl.STATIC_DRAW)

	// Set vertex attribute pointers
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 3*4, nil)

	// Unbind
	gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	gl.BindVertexArray(0)
}

// RenderFullscreenQuad renders the fullscreen quad
func (r *Renderer) RenderFullscreenQuad() {
	gl.BindVertexArray(r.vao)
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
	gl.BindVertexArray(0)
}

// Cleanup releases renderer resources
func (r *Renderer) Cleanup() {
	gl.DeleteVertexArrays(1, &r.vao)
	gl.DeleteBuffers(1, &r.vbo)
}

// SetWireframe enables or disables wireframe rendering
func (r *Renderer) SetWireframe(enabled bool) {
	if enabled {
		gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)
	} else {
		gl.PolygonMode(gl.FRONT_AND_BACK, gl.FILL)
	}
}

// SetClearColor sets the clear color
func SetClearColor(r, g, b, a float32) {
	gl.ClearColor(r, g, b, a)
}

// Clear clears the color and depth buffers
func Clear() {
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
}
