package graphics

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-gl/gl/v4.1-core/gl"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/go-gl/mathgl/mgl64"
)

// Shader represents a compiled and linked shader program
type Shader struct {
	ID       uint32
	Uniforms map[string]int32
}

// NewShader creates a new shader from vertex and fragment shader files
func NewShader(vertexPath, fragmentPath string) (*Shader, error) {
	// Load shader source files
	vertexSource, err := os.ReadFile(vertexPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read vertex shader: %w", err)
	}

	fragmentSource, err := os.ReadFile(fragmentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read fragment shader: %w", err)
	}

	// Compile vertex shader
	vertexShader, err := compileShader(string(vertexSource)+"\x00", gl.VERTEX_SHADER)
	if err != nil {
		return nil, fmt.Errorf("vertex shader compilation failed: %w", err)
	}
	defer gl.DeleteShader(vertexShader)

	// Compile fragment shader
	fragmentShader, err := compileShader(string(fragmentSource)+"\x00", gl.FRAGMENT_SHADER)
	if err != nil {
		return nil, fmt.Errorf("fragment shader compilation failed: %w", err)
	}
	defer gl.DeleteShader(fragmentShader)

	// Link program
	program := gl.CreateProgram()
	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)
	gl.LinkProgram(program)

	// Check linking errors
	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetProgramiv(program, gl.INFO_LOG_LENGTH, &logLength)

		log := strings.Repeat("\x00", int(logLength+1))
		gl.GetProgramInfoLog(program, logLength, nil, gl.Str(log))

		return nil, fmt.Errorf("shader program linking failed: %s", log)
	}

	return &Shader{
		ID:       program,
		Uniforms: make(map[string]int32),
	}, nil
}

// NewShaderFromSource creates a new shader from source code strings
func NewShaderFromSource(vertexSource, fragmentSource string) (*Shader, error) {
	// Compile vertex shader
	vertexShader, err := compileShader(vertexSource+"\x00", gl.VERTEX_SHADER)
	if err != nil {
		return nil, fmt.Errorf("vertex shader compilation failed: %w", err)
	}
	defer gl.DeleteShader(vertexShader)

	// Compile fragment shader
	fragmentShader, err := compileShader(fragmentSource+"\x00", gl.FRAGMENT_SHADER)
	if err != nil {
		return nil, fmt.Errorf("fragment shader compilation failed: %w", err)
	}
	defer gl.DeleteShader(fragmentShader)

	// Link program
	program := gl.CreateProgram()
	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)
	gl.LinkProgram(program)

	// Check linking errors
	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetProgramiv(program, gl.INFO_LOG_LENGTH, &logLength)

		log := strings.Repeat("\x00", int(logLength+1))
		gl.GetProgramInfoLog(program, logLength, nil, gl.Str(log))

		return nil, fmt.Errorf("shader program linking failed: %s", log)
	}

	return &Shader{
		ID:       program,
		Uniforms: make(map[string]int32),
	}, nil
}

// compileShader compiles a shader from source
func compileShader(source string, shaderType uint32) (uint32, error) {
	shader := gl.CreateShader(shaderType)

	csources, free := gl.Strs(source)
	gl.ShaderSource(shader, 1, csources, nil)
	free()
	gl.CompileShader(shader)

	// Check compilation errors
	var status int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &logLength)

		log := strings.Repeat("\x00", int(logLength+1))
		gl.GetShaderInfoLog(shader, logLength, nil, gl.Str(log))

		shaderTypeName := "unknown"
		switch shaderType {
		case gl.VERTEX_SHADER:
			shaderTypeName = "vertex"
		case gl.FRAGMENT_SHADER:
			shaderTypeName = "fragment"
		}

		return 0, fmt.Errorf("%s shader compilation failed: %s", shaderTypeName, log)
	}

	return shader, nil
}

// Use activates the shader program
func (s *Shader) Use() {
	gl.UseProgram(s.ID)
}

// GetUniformLocation gets the location of a uniform variable
func (s *Shader) GetUniformLocation(name string) int32 {
	// Check cache first
	if loc, ok := s.Uniforms[name]; ok {
		return loc
	}

	// Get location and cache it
	loc := gl.GetUniformLocation(s.ID, gl.Str(name+"\x00"))
	s.Uniforms[name] = loc

	// Warn if uniform not found (location will be -1)
	if loc == -1 {
		fmt.Printf("Warning: uniform '%s' not found in shader\n", name)
	}

	return loc
}

// SetBool sets a boolean uniform
func (s *Shader) SetBool(name string, value bool) {
	var intValue int32
	if value {
		intValue = 1
	} else {
		intValue = 0
	}
	gl.Uniform1i(s.GetUniformLocation(name), intValue)
}

// SetInt sets an integer uniform
func (s *Shader) SetInt(name string, value int32) {
	gl.Uniform1i(s.GetUniformLocation(name), value)
}

// SetFloat sets a float uniform
func (s *Shader) SetFloat(name string, value float32) {
	gl.Uniform1f(s.GetUniformLocation(name), value)
}

// SetFloat64 sets a float64 uniform (converts to float32)
func (s *Shader) SetFloat64(name string, value float64) {
	gl.Uniform1f(s.GetUniformLocation(name), float32(value))
}

// SetVec2 sets a vec2 uniform
func (s *Shader) SetVec2(name string, value mgl32.Vec2) {
	gl.Uniform2f(s.GetUniformLocation(name), value[0], value[1])
}

// SetVec3 sets a vec3 uniform
func (s *Shader) SetVec3(name string, value mgl32.Vec3) {
	gl.Uniform3f(s.GetUniformLocation(name), value[0], value[1], value[2])
}

// SetVec3d sets a vec3 uniform from float64 vector
func (s *Shader) SetVec3d(name string, value mgl64.Vec3) {
	gl.Uniform3f(s.GetUniformLocation(name), float32(value[0]), float32(value[1]), float32(value[2]))
}

// SetVec4 sets a vec4 uniform
func (s *Shader) SetVec4(name string, value mgl32.Vec4) {
	gl.Uniform4f(s.GetUniformLocation(name), value[0], value[1], value[2], value[3])
}

// SetMat3 sets a mat3 uniform
func (s *Shader) SetMat3(name string, value mgl32.Mat3) {
	gl.UniformMatrix3fv(s.GetUniformLocation(name), 1, false, &value[0])
}

// SetMat4 sets a mat4 uniform
func (s *Shader) SetMat4(name string, value mgl32.Mat4) {
	gl.UniformMatrix4fv(s.GetUniformLocation(name), 1, false, &value[0])
}

// Delete deletes the shader program
func (s *Shader) Delete() {
	gl.DeleteProgram(s.ID)
}
