package physics

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// Physical constants for accretion disk
const (
	// Stefan-Boltzmann constant (W m⁻² K⁻⁴)
	StefanBoltzmann = 5.670374419e-8

	// Boltzmann constant (J K⁻¹)
	BoltzmannConstant = 1.380649e-23
)

// AccretionDisk represents a thin accretion disk around a black hole
type AccretionDisk struct {
	BlackHole *BlackHole

	InnerRadius  float32 // Inner edge (typically 3*rs = ISCO)
	OuterRadius  float32 // Outer edge
	Thickness    float32 // Disk thickness (scale height)

	// Physical parameters
	AccretionRate    float64 // Mass accretion rate (kg/s)
	BaseTemperature  float32 // Base temperature at inner edge (K)
	MaxTemperature   float32 // Maximum temperature (K)

	// Animation parameters
	RotationSpeed    float32 // Rotation speed multiplier
	Time             float32 // Current time for animation
}

// NewAccretionDisk creates a new accretion disk
func NewAccretionDisk(blackHole *BlackHole) *AccretionDisk {
	innerRadius := blackHole.InnerStableCircularOrbit()
	outerRadius := innerRadius * 4.0

	return &AccretionDisk{
		BlackHole:       blackHole,
		InnerRadius:     innerRadius,
		OuterRadius:     outerRadius,
		Thickness:       0.15,
		AccretionRate:   1e18, // kg/s (example value)
		BaseTemperature: 10000.0,
		MaxTemperature:  50000.0,
		RotationSpeed:   1.0,
		Time:            0.0,
	}
}

// TemperatureAtRadius calculates the temperature at a given radius
// Using the standard disk model: T(r) ∝ r^(-3/4)
func (disk *AccretionDisk) TemperatureAtRadius(radius float32) float32 {
	if radius < disk.InnerRadius || radius > disk.OuterRadius {
		return 0.0
	}

	// T(r) ∝ r^(-3/4)
	// Normalize to inner radius
	temp := disk.BaseTemperature * float32(math.Pow(float64(disk.InnerRadius/radius), 0.75))

	// Clamp temperature
	if temp > disk.MaxTemperature {
		temp = disk.MaxTemperature
	}

	return temp
}

// SurfaceDensity calculates surface density at radius (kg/m²)
// Σ(r) ∝ r^(-3/4) for standard thin disk
func (disk *AccretionDisk) SurfaceDensity(radius float32) float64 {
	if radius < disk.InnerRadius || radius > disk.OuterRadius {
		return 0.0
	}

	// Simplified model
	// Actual calculation would involve accretion rate and viscosity
	sigma0 := disk.AccretionRate / (3.0 * math.Pi)
	sigma := sigma0 * math.Pow(float64(disk.InnerRadius/radius), 0.75)

	return sigma
}

// OrbitalVelocityAtRadius returns the Keplerian orbital velocity
func (disk *AccretionDisk) OrbitalVelocityAtRadius(radius float32) float32 {
	return disk.BlackHole.OrbitalVelocity(radius)
}

// VelocityFractionOfC returns the orbital velocity as a fraction of c
func (disk *AccretionDisk) VelocityFractionOfC(radius float32) float32 {
	v := disk.OrbitalVelocityAtRadius(radius)
	return v / float32(C)
}

// DopplerShiftBeta calculates the Doppler shift parameter beta
// for a point on the disk relative to an observer direction
func (disk *AccretionDisk) DopplerShiftBeta(position mgl32.Vec3, observerDir mgl32.Vec3) float32 {
	// Calculate position relative to black hole
	toBH := position.Sub(disk.BlackHole.Position)
	radius := mgl32.Vec2{toBH.X(), toBH.Z()}.Len()

	// Calculate orbital velocity direction (perpendicular to radius)
	angle := float32(math.Atan2(float64(toBH.Z()), float64(toBH.X())))
	velocityDir := mgl32.Vec3{-float32(math.Sin(float64(angle))), 0.0, float32(math.Cos(float64(angle)))}

	// Get velocity magnitude as fraction of c
	velocityMag := disk.VelocityFractionOfC(radius)

	// Calculate component along observer direction
	beta := velocityDir.Dot(observerDir.Mul(-1)) * velocityMag

	return beta
}

// IsPointInDisk checks if a 3D point is within the accretion disk
func (disk *AccretionDisk) IsPointInDisk(position mgl32.Vec3) bool {
	toBH := position.Sub(disk.BlackHole.Position)

	// Check vertical distance (disk thickness)
	if math.Abs(float64(toBH.Y())) > float64(disk.Thickness) {
		return false
	}

	// Check radial distance
	radius := mgl32.Vec2{toBH.X(), toBH.Z()}.Len()
	return radius >= disk.InnerRadius && radius <= disk.OuterRadius
}

// GetRadiusAtPoint returns the cylindrical radius of a point from the black hole
func (disk *AccretionDisk) GetRadiusAtPoint(position mgl32.Vec3) float32 {
	toBH := position.Sub(disk.BlackHole.Position)
	return mgl32.Vec2{toBH.X(), toBH.Z()}.Len()
}

// Luminosity calculates the total luminosity of the disk
// L = η * Ṁ * c²
// where η is the radiative efficiency (~0.1 for Schwarzschild)
func (disk *AccretionDisk) Luminosity() float64 {
	efficiency := 0.1 // Radiative efficiency for Schwarzschild black hole
	return efficiency * disk.AccretionRate * C * C
}

// Update updates the disk animation
func (disk *AccretionDisk) Update(deltaTime float32) {
	disk.Time += deltaTime * disk.RotationSpeed
}

// BlackbodyColorFromTemperature converts temperature to approximate RGB color
// This is a simplified approximation of blackbody radiation
func BlackbodyColorFromTemperature(temp float32) mgl32.Vec3 {
	if temp < 1000.0 {
		return mgl32.Vec3{0.5, 0.0, 0.0} // Very dim red
	}

	// Simplified blackbody approximation
	// Real implementation would use Planck's law

	if temp < 3000.0 {
		// Red/Orange (cooler)
		t := temp / 3000.0
		return mgl32.Vec3{1.0, 0.3 + t*0.2, 0.0}
	} else if temp < 5000.0 {
		// Orange/Yellow
		t := (temp - 3000.0) / 2000.0
		return mgl32.Vec3{1.0, 0.5 + t*0.3, t * 0.4}
	} else if temp < 8000.0 {
		// Yellow/White
		t := (temp - 5000.0) / 3000.0
		return mgl32.Vec3{1.0, 0.8 + t*0.2, 0.4 + t*0.4}
	} else if temp < 15000.0 {
		// White/Blue-White
		t := (temp - 8000.0) / 7000.0
		return mgl32.Vec3{0.9 - t*0.2, 0.9 - t*0.1, 0.8 + t*0.2}
	} else {
		// Blue (hotter)
		t := float32(math.Min(float64((temp-15000.0)/10000.0), 1.0))
		return mgl32.Vec3{0.6 - t*0.2, 0.7 - t*0.1, 1.0}
	}
}

// ApplyDopplerShift applies relativistic Doppler shift to color
func ApplyDopplerShift(color mgl32.Vec3, beta float32) mgl32.Vec3 {
	// beta = v/c (positive = receding, negative = approaching)

	// Relativistic Doppler factor
	// For longitudinal motion: λ'/λ = sqrt((1+β)/(1-β))

	shift := 1.0 + beta*0.8 // Scaled for visible effect

	// Shift wavelengths (blue shifts more than red)
	shifted := mgl32.Vec3{
		color.X() * (1.0 + beta*0.3),  // Red channel
		color.Y() * shift,              // Green channel
		color.Z() * (1.0 + beta*1.5),  // Blue channel (most affected)
	}

	// Clamp to valid range
	return mgl32.Vec3{
		float32(math.Max(0.0, math.Min(2.0, float64(shifted.X())))),
		float32(math.Max(0.0, math.Min(2.0, float64(shifted.Y())))),
		float32(math.Max(0.0, math.Min(2.0, float64(shifted.Z())))),
	}
}
