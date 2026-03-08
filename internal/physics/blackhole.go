package physics

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// Physical constants
const (
	// Gravitational constant (m³ kg⁻¹ s⁻²)
	G = 6.67430e-11

	// Speed of light (m/s)
	C = 299792458.0

	// Solar mass (kg)
	SolarMass = 1.98892e30
)

// BlackHole represents a Schwarzschild black hole
type BlackHole struct {
	Position mgl32.Vec3  // Position in 3D space
	Mass     float64     // Mass in kg
	Radius   float32     // Schwarzschild radius in simulation units

	// Rotation (for Kerr black holes - future expansion)
	SpinParameter float32 // Dimensionless spin parameter (0 = Schwarzschild, 1 = extremal Kerr)
}

// NewBlackHole creates a new black hole with the given mass (in solar masses)
func NewBlackHole(position mgl32.Vec3, solarMasses float64) *BlackHole {
	mass := solarMasses * SolarMass

	bh := &BlackHole{
		Position:      position,
		Mass:          mass,
		SpinParameter: 0.0, // Non-rotating Schwarzschild black hole
	}

	// Calculate Schwarzschild radius
	bh.Radius = bh.SchwarzschildRadius()

	return bh
}

// SchwarzschildRadius calculates the Schwarzschild radius (event horizon)
// rs = 2GM/c²
func (bh *BlackHole) SchwarzschildRadius() float32 {
	// rs = 2GM/c²
	rs := 2.0 * G * bh.Mass / (C * C)

	// Convert to simulation units (scaled for visibility)
	// 1 unit = 10 km for visualization purposes
	rsSimulation := float32(rs / 10000.0)

	return rsSimulation
}

// PhotonSphereRadius returns the radius of the photon sphere
// For Schwarzschild: r_photon = 1.5 * r_s
func (bh *BlackHole) PhotonSphereRadius() float32 {
	return bh.Radius * 1.5
}

// InnerStableCircularOrbit returns the ISCO radius
// For Schwarzschild: r_ISCO = 3 * r_s
func (bh *BlackHole) InnerStableCircularOrbit() float32 {
	return bh.Radius * 3.0
}

// GravitationalAcceleration calculates the Newtonian gravitational acceleration at a point
func (bh *BlackHole) GravitationalAcceleration(position mgl32.Vec3) mgl32.Vec3 {
	toBH := bh.Position.Sub(position)
	r := toBH.Len()

	if r < 0.001 {
		return mgl32.Vec3{0, 0, 0}
	}

	// a = GM/r²
	magnitude := float32(G * bh.Mass / (float64(r) * float64(r)))

	return toBH.Normalize().Mul(magnitude)
}

// SchwarzschildMetric calculates the time-time component of the Schwarzschild metric
// g_tt = -(1 - rs/r)
// Returns -1 if inside event horizon
func (bh *BlackHole) SchwarzschildMetric(position mgl32.Vec3) float32 {
	r := position.Sub(bh.Position).Len()

	if r <= bh.Radius {
		return -1.0 // Inside event horizon
	}

	// g_tt = -(1 - rs/r)
	return -(1.0 - bh.Radius/r)
}

// TimeDilation calculates gravitational time dilation factor
// t' = t * sqrt(1 - rs/r)
func (bh *BlackHole) TimeDilation(position mgl32.Vec3) float32 {
	r := position.Sub(bh.Position).Len()

	if r <= bh.Radius {
		return 0.0 // Time stops at event horizon
	}

	// Proper time factor
	factor := 1.0 - bh.Radius/r

	if factor <= 0 {
		return 0.0
	}

	return float32(math.Sqrt(float64(factor)))
}

// EscapeVelocity calculates the escape velocity at a given position
// v_escape = sqrt(2GM/r) = c * sqrt(rs/r)
func (bh *BlackHole) EscapeVelocity(position mgl32.Vec3) float32 {
	r := position.Sub(bh.Position).Len()

	if r <= bh.Radius {
		return float32(C) // Escape velocity = c at event horizon
	}

	// v = sqrt(2GM/r)
	vSquared := 2.0 * G * bh.Mass / float64(r)
	return float32(math.Sqrt(vSquared))
}

// OrbitalVelocity calculates the circular orbital velocity at a given radius
// v_orbit = sqrt(GM/r)
func (bh *BlackHole) OrbitalVelocity(radius float32) float32 {
	if radius <= bh.Radius {
		return 0.0
	}

	// v = sqrt(GM/r)
	vSquared := G * bh.Mass / float64(radius)
	return float32(math.Sqrt(vSquared))
}

// OrbitalPeriod calculates the orbital period at a given radius
// T = 2π * sqrt(r³/GM)
func (bh *BlackHole) OrbitalPeriod(radius float32) float32 {
	if radius <= bh.Radius {
		return 0.0
	}

	// T = 2π * sqrt(r³/GM)
	r3 := float64(radius * radius * radius)
	periodSquared := (4.0 * math.Pi * math.Pi * r3) / (G * bh.Mass)

	return float32(math.Sqrt(periodSquared))
}

// IsInsideEventHorizon checks if a position is inside the event horizon
func (bh *BlackHole) IsInsideEventHorizon(position mgl32.Vec3) bool {
	return position.Sub(bh.Position).Len() < bh.Radius
}

// IsInsidePhotonSphere checks if a position is inside the photon sphere
func (bh *BlackHole) IsInsidePhotonSphere(position mgl32.Vec3) bool {
	return position.Sub(bh.Position).Len() < bh.PhotonSphereRadius()
}

// GetInfo returns formatted information about the black hole
func (bh *BlackHole) GetInfo() map[string]interface{} {
	return map[string]interface{}{
		"mass_solar_masses":         bh.Mass / SolarMass,
		"mass_kg":                   bh.Mass,
		"schwarzschild_radius_m":    bh.Radius * 10000.0,
		"schwarzschild_radius_sim":  bh.Radius,
		"photon_sphere_radius":      bh.PhotonSphereRadius(),
		"isco_radius":               bh.InnerStableCircularOrbit(),
		"spin_parameter":            bh.SpinParameter,
	}
}

// LightDeflection calculates approximate light deflection angle
// This is a simplified calculation using the weak field approximation
func (bh *BlackHole) LightDeflection(impactParameter float32) float32 {
	// Deflection angle (weak field): θ ≈ 4GM / (c² * b)
	// where b is the impact parameter

	if impactParameter < bh.Radius {
		return float32(math.Pi) // Large deflection near event horizon
	}

	deflection := 4.0 * G * bh.Mass / (C * C * float64(impactParameter))

	return float32(deflection)
}
