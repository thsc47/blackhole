#version 410 core

// Input vertex attributes
layout(location = 0) in vec3 aPosition;

// Output to fragment shader
out vec2 fragCoord;

void main() {
    // Pass normalized device coordinates to fragment shader
    fragCoord = aPosition.xy;

    // Output position (fullscreen quad)
    gl_Position = vec4(aPosition, 1.0);
}
