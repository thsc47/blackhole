package graphics

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// Camera represents a 3D camera with orbit controls
type Camera struct {
	Position    mgl32.Vec3
	Target      mgl32.Vec3
	Up          mgl32.Vec3

	// Orbit parameters
	Yaw         float32
	Pitch       float32
	Distance    float32

	// Projection parameters
	FOV         float32
	AspectRatio float32
	Near        float32
	Far         float32

	// Animation parameters
	AutoRotate       bool
	AutoRotateSpeed  float32
	AnimationTime    float32
}

// NewCamera creates a new camera with default settings
func NewCamera(position, target mgl32.Vec3, aspectRatio float32) *Camera {
	offset := position.Sub(target)
	distance := offset.Len()

	// Calculate initial yaw and pitch from position
	yaw := float32(math.Atan2(float64(offset.Z()), float64(offset.X())))
	pitch := float32(math.Asin(float64(offset.Y()) / float64(distance)))

	return &Camera{
		Position:        position,
		Target:          target,
		Up:              mgl32.Vec3{0, 1, 0},
		Yaw:             mgl32.RadToDeg(yaw),
		Pitch:           mgl32.RadToDeg(pitch),
		Distance:        distance,
		FOV:             45.0,
		AspectRatio:     aspectRatio,
		Near:            0.1,
		Far:             1000.0,
		AutoRotate:      false,
		AutoRotateSpeed: 10.0, // degrees per second
		AnimationTime:   0.0,
	}
}

// GetViewMatrix returns the view matrix for this camera
func (c *Camera) GetViewMatrix() mgl32.Mat4 {
	return mgl32.LookAtV(c.Position, c.Target, c.Up)
}

// GetProjectionMatrix returns the projection matrix for this camera
func (c *Camera) GetProjectionMatrix() mgl32.Mat4 {
	return mgl32.Perspective(
		mgl32.DegToRad(c.FOV),
		c.AspectRatio,
		c.Near,
		c.Far,
	)
}

// Orbit rotates the camera around the target
func (c *Camera) Orbit(deltaYaw, deltaPitch float32) {
	c.Yaw += deltaYaw
	c.Pitch += deltaPitch

	// Clamp pitch to avoid gimbal lock
	if c.Pitch > 89.0 {
		c.Pitch = 89.0
	}
	if c.Pitch < -89.0 {
		c.Pitch = -89.0
	}

	c.UpdatePosition()
}

// Zoom changes the camera distance from target
func (c *Camera) Zoom(delta float32) {
	c.Distance += delta

	// Clamp distance
	if c.Distance < 1.0 {
		c.Distance = 1.0
	}
	if c.Distance > 100.0 {
		c.Distance = 100.0
	}

	c.UpdatePosition()
}

// Pan moves the camera and target together
func (c *Camera) Pan(deltaX, deltaY float32) {
	// Get camera right and up vectors
	forward := c.Target.Sub(c.Position).Normalize()
	right := forward.Cross(c.Up).Normalize()
	up := right.Cross(forward).Normalize()

	// Move camera and target
	offset := right.Mul(deltaX).Add(up.Mul(deltaY))
	c.Position = c.Position.Add(offset)
	c.Target = c.Target.Add(offset)
}

// UpdatePosition updates camera position based on orbital parameters
func (c *Camera) UpdatePosition() {
	yawRad := mgl32.DegToRad(c.Yaw)
	pitchRad := mgl32.DegToRad(c.Pitch)

	x := c.Distance * float32(math.Cos(float64(pitchRad))) * float32(math.Cos(float64(yawRad)))
	y := c.Distance * float32(math.Sin(float64(pitchRad)))
	z := c.Distance * float32(math.Cos(float64(pitchRad))) * float32(math.Sin(float64(yawRad)))

	c.Position = c.Target.Add(mgl32.Vec3{x, y, z})
}

// Update updates camera animation
func (c *Camera) Update(deltaTime float32) {
	c.AnimationTime += deltaTime

	if c.AutoRotate {
		c.Yaw += c.AutoRotateSpeed * deltaTime

		// Keep yaw in range [0, 360]
		if c.Yaw >= 360.0 {
			c.Yaw -= 360.0
		}

		c.UpdatePosition()
	}
}

// SetAspectRatio updates the camera aspect ratio
func (c *Camera) SetAspectRatio(aspectRatio float32) {
	c.AspectRatio = aspectRatio
}

// SetAutoRotate enables or disables auto-rotation
func (c *Camera) SetAutoRotate(enabled bool) {
	c.AutoRotate = enabled
}

// GetDirection returns the camera's forward direction
func (c *Camera) GetDirection() mgl32.Vec3 {
	return c.Target.Sub(c.Position).Normalize()
}

// GetRight returns the camera's right vector
func (c *Camera) GetRight() mgl32.Vec3 {
	forward := c.GetDirection()
	return forward.Cross(c.Up).Normalize()
}

// GetUp returns the camera's up vector
func (c *Camera) GetUp() mgl32.Vec3 {
	forward := c.GetDirection()
	right := c.GetRight()
	return right.Cross(forward).Normalize()
}

// Reset resets camera to initial position
func (c *Camera) Reset(position, target mgl32.Vec3) {
	c.Position = position
	c.Target = target

	offset := position.Sub(target)
	c.Distance = offset.Len()

	c.Yaw = float32(math.Atan2(float64(offset.Z()), float64(offset.X()))) * 180.0 / math.Pi
	c.Pitch = float32(math.Asin(float64(offset.Y())/float64(c.Distance))) * 180.0 / math.Pi
}
