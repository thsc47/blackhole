#version 410 core

// Input from vertex shader
in vec2 fragCoord;

// Output color
out vec4 FragColor;

// Uniforms
uniform vec3 cameraPos;
uniform mat4 viewMatrix;
uniform mat4 invViewMatrix;
uniform mat4 projMatrix;
uniform float time;
uniform vec3 blackHolePos;
uniform float blackHoleMass;
uniform float schwarzschildRadius;
uniform float aspectRatio;

// Constants
const float PI = 3.14159265359;
const float c = 299792458.0;
const int MAX_STEPS = 256;
const float MAX_DIST = 100.0;
const float EPSILON = 0.001;

// Schwarzschild metric - calculate spacetime curvature
float schwarzschildMetric(vec3 pos) {
    vec3 toBH = pos - blackHolePos;
    float r = length(toBH);

    if (r <= schwarzschildRadius * 1.01) {
        return -1.0; // Inside or very close to event horizon
    }

    // g_tt component of metric
    return 1.0 - schwarzschildRadius / r;
}

// Calculate gravitational deflection of light
vec3 gravitationalDeflection(vec3 pos, vec3 dir) {
    vec3 toBH = blackHolePos - pos;
    float r = length(toBH);

    if (r < schwarzschildRadius * 1.05) {
        return dir; // Too close, light will be captured
    }

    // Simplified gravitational force
    // For full accuracy, would need to integrate geodesic equations
    float strength = (schwarzschildRadius * schwarzschildRadius) / (r * r * r);
    vec3 deflection = normalize(toBH) * strength;

    return normalize(dir + deflection * 0.15);
}

// Generate procedural stars
vec3 generateStars(vec3 dir) {
    // Use hash function to generate stars
    float hash = fract(sin(dot(dir.xy, vec2(12.9898, 78.233))) * 43758.5453);

    // Bright stars
    if (hash > 0.9985) {
        float brightness = (hash - 0.9985) / 0.0015;
        return vec3(brightness * 2.0);
    }

    // Dimmer stars
    if (hash > 0.995) {
        float brightness = (hash - 0.995) / 0.005;
        return vec3(brightness * 0.5);
    }

    // Background stars using noise
    float noise = fract(sin(dot(dir.xz, vec2(45.123, 67.456))) * 23456.789);
    if (noise > 0.998) {
        return vec3(0.3);
    }

    // Dark space with slight blue tint
    return vec3(0.01, 0.015, 0.03);
}

// Sample environment (background stars)
vec3 sampleEnvironment(vec3 dir) {
    return generateStars(dir);
}

// Convert temperature to RGB color (blackbody radiation)
vec3 temperatureToColor(float temp) {
    // Simplified blackbody radiation color
    // Based on temperature in Kelvin

    if (temp < 3000.0) {
        // Red/Orange (cooler)
        return vec3(1.0, 0.3 + temp / 10000.0, 0.0);
    } else if (temp < 5000.0) {
        // Orange/Yellow
        float t = (temp - 3000.0) / 2000.0;
        return vec3(1.0, 0.5 + t * 0.3, t * 0.4);
    } else if (temp < 8000.0) {
        // Yellow/White
        float t = (temp - 5000.0) / 3000.0;
        return vec3(1.0, 0.8 + t * 0.2, 0.4 + t * 0.4);
    } else if (temp < 15000.0) {
        // White/Blue-White
        float t = (temp - 8000.0) / 7000.0;
        return vec3(0.9 - t * 0.2, 0.9 - t * 0.1, 0.8 + t * 0.2);
    } else {
        // Blue (hotter)
        float t = min((temp - 15000.0) / 10000.0, 1.0);
        return vec3(0.6 - t * 0.2, 0.7 - t * 0.1, 1.0);
    }
}

// Apply Doppler shift to color based on velocity
vec3 applyDopplerShift(vec3 color, float beta) {
    // beta = v/c (positive = receding, negative = approaching)
    // Doppler shift: λ' = λ * sqrt((1 + β)/(1 - β))

    float shift = 1.0 + beta * 0.8; // Scale factor for visible effect

    // Shift wavelengths
    // Red channel shifts less, blue channel shifts more
    vec3 shifted = vec3(
        color.r * (1.0 + beta * 0.3),  // Red
        color.g * shift,                 // Green
        color.b * (1.0 + beta * 1.5)   // Blue (most affected)
    );

    return clamp(shifted, 0.0, 2.0);
}

// Calculate temperature at radius in accretion disk
float getTemperatureAtRadius(float r) {
    float innerRadius = schwarzschildRadius * 3.0;

    // T(r) ∝ r^(-3/4)
    float temp = 15000.0 * pow(innerRadius / r, 0.75);

    return clamp(temp, 1000.0, 50000.0);
}

// Check if ray intersects accretion disk
vec3 checkAccretionDisk(vec3 pos, vec3 dir, float distToBH) {
    vec3 toBH = pos - blackHolePos;

    // Accretion disk is in equatorial plane (y ≈ 0 in black hole frame)
    float diskThickness = 0.15;
    float innerRadius = schwarzschildRadius * 3.0;
    float outerRadius = schwarzschildRadius * 12.0;

    // Check if in disk plane
    if (abs(toBH.y) < diskThickness) {
        float r = length(vec2(toBH.x, toBH.z));

        if (r > innerRadius && r < outerRadius) {
            // Calculate temperatura based on radius
            float temp = getTemperatureAtRadius(r);

            // Convert temperature to color
            vec3 color = temperatureToColor(temp);

            // Calculate orbital velocity for Doppler shift
            // Keplerian orbit: v = sqrt(GM/r)
            float angle = atan(toBH.z, toBH.x);
            vec3 velocity = vec3(-sin(angle), 0.0, cos(angle));

            // Velocity magnitude (as fraction of c)
            float velocityMag = 0.3 * sqrt(innerRadius / r); // ~30% c at inner edge

            // Calculate beta (v/c) relative to observer
            vec3 velocityDir = normalize(velocity);
            float beta = dot(velocityDir, -normalize(dir)) * velocityMag;

            // Apply Doppler shift
            color = applyDopplerShift(color, beta);

            // Apply brightness falloff
            float brightness = 1.0 - smoothstep(innerRadius, outerRadius, r);
            brightness = brightness * brightness;

            // Add radial brightness variation (turbulence)
            float turbulence = sin(r * 10.0 + time * 2.0) * 0.1 + 0.9;
            brightness *= turbulence;

            // Add angular variation (spiral structure)
            float spiral = sin(angle * 3.0 - time * 0.5) * 0.15 + 0.85;
            brightness *= spiral;

            color *= brightness * 2.5;

            // Add glow based on temperature
            if (temp > 10000.0) {
                color *= 1.0 + (temp - 10000.0) / 20000.0;
            }

            return color;
        }
    }

    return vec3(0.0);
}

// Ray march with gravitational lensing
vec3 rayMarch(vec3 origin, vec3 direction) {
    vec3 pos = origin;
    vec3 dir = normalize(direction);
    float totalDist = 0.0;

    vec3 accumulatedColor = vec3(0.0);
    float accumulatedAlpha = 0.0;

    for (int i = 0; i < MAX_STEPS; i++) {
        float distToBH = length(pos - blackHolePos);

        // Check if hit event horizon
        if (distToBH < schwarzschildRadius * 1.15) {
            // Light is captured - return black
            return accumulatedColor + vec3(0.0) * (1.0 - accumulatedAlpha);
        }

        // Update direction due to gravitational lensing
        dir = gravitationalDeflection(pos, dir);

        // Adaptive step size based on distance to black hole
        float stepSize = 0.05 + distToBH * 0.02;
        stepSize = min(stepSize, 0.5);

        // Check accretion disk
        vec3 diskColor = checkAccretionDisk(pos, dir, distToBH);
        if (length(diskColor) > 0.01) {
            // Accumulate disk color
            float alpha = min(length(diskColor), 0.95);
            accumulatedColor += diskColor * (1.0 - accumulatedAlpha);
            accumulatedAlpha += alpha * (1.0 - accumulatedAlpha);

            // If mostly opaque, can stop early
            if (accumulatedAlpha > 0.98) {
                return accumulatedColor;
            }
        }

        // Step along ray
        pos += dir * stepSize;
        totalDist += stepSize;

        // Check if exited field of influence
        if (totalDist > MAX_DIST) {
            // Sample background stars
            vec3 bgColor = sampleEnvironment(dir);
            return accumulatedColor + bgColor * (1.0 - accumulatedAlpha);
        }
    }

    // Fallback - sample background
    vec3 bgColor = sampleEnvironment(dir);
    return accumulatedColor + bgColor * (1.0 - accumulatedAlpha);
}

void main() {
    // Generate ray from camera
    vec2 uv = fragCoord;
    uv.x *= aspectRatio;

    // Create ray direction in view space
    vec3 rayDir = normalize(vec3(uv, -1.5));

    // Transform ray to world space
    rayDir = (invViewMatrix * vec4(rayDir, 0.0)).xyz;
    rayDir = normalize(rayDir);

    // Ray march with gravitational lensing
    vec3 color = rayMarch(cameraPos, rayDir);

    // Add photon sphere glow (slightly outside event horizon)
    vec3 toBH = blackHolePos - cameraPos;
    float distToBH = length(toBH);
    vec3 toBHDir = normalize(toBH);
    float alignment = dot(rayDir, toBHDir);

    if (alignment > 0.0) {
        float photonSphereRadius = schwarzschildRadius * 1.5;
        float closestApproach = distToBH * sqrt(1.0 - alignment * alignment);

        // Glow around photon sphere
        if (closestApproach < photonSphereRadius * 1.2) {
            float glowIntensity = smoothstep(photonSphereRadius * 1.2, photonSphereRadius * 0.95, closestApproach);
            glowIntensity *= glowIntensity * 0.3;

            vec3 glowColor = vec3(0.8, 0.6, 1.0); // Slightly purple glow
            color += glowColor * glowIntensity;
        }
    }

    // Tone mapping (simple Reinhard)
    color = color / (color + vec3(1.0));

    // Gamma correction
    color = pow(color, vec3(1.0 / 2.2));

    FragColor = vec4(color, 1.0);
}
