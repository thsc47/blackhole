# Black Hole Simulation

Uma simulação realística de buraco negro implementada em Go com OpenGL, incluindo gravitational lensing, disco de acreção e efeitos relativísticos Doppler.

![Black Hole Simulation](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![OpenGL](https://img.shields.io/badge/OpenGL-5586A4?style=for-the-badge&logo=opengl&logoColor=white)

## Características

### Física
- **Métrica de Schwarzschild**: Simulação precisa do campo gravitacional ao redor de um buraco negro
- **Gravitational Lensing**: Curvatura da luz pela gravidade, criando efeitos visuais espetaculares
- **Photon Sphere**: Órbitas instáveis de fótons ao redor do buraco negro
- **Event Horizon**: Superfície do buraco negro onde a luz não pode escapar
- **ISCO (Innermost Stable Circular Orbit)**: Órbita circular estável mais interna

### Disco de Acreção
- **Modelo de Temperatura**: Distribuição de temperatura baseada em física real (T(r) ∝ r⁻³/⁴)
- **Blackbody Radiation**: Cores realistas baseadas na temperatura do plasma
- **Doppler Shift Relativístico**: Mudança de cor devido ao movimento orbital em alta velocidade
- **Estrutura Espiral**: Padrões turbulentos e espirais no disco
- **Brilho Variável**: Variações de luminosidade baseadas em raio e estrutura

### Renderização
- **Ray Marching**: Técnica de renderização volumétrica para simular curvatura da luz
- **HDR Rendering**: High Dynamic Range para capturar o brilho intenso do disco
- **Tone Mapping**: Reinhard tone mapping para visualização adequada
- **Gamma Correction**: Correção de gamma para cores precisas
- **Estrelas Procedurais**: Background de estrelas geradas proceduralmente

### Animação e Controles
- **Auto-rotação**: Câmera orbital automática ao redor do buraco negro
- **Controles de Câmera**: Órbita, pan e zoom interativos
- **Controle de Tempo**: Acelerar/desacelerar a simulação
- **Pause/Resume**: Congelar e continuar a simulação

## Tecnologias

- **Go 1.25+**: Linguagem de programação
- **OpenGL 4.1**: API gráfica (compatível com macOS)
- **GLFW 3.3**: Gerenciamento de janelas e entrada
- **go-gl/mathgl**: Biblioteca matemática para gráficos 3D

## Instalação

### Pré-requisitos

#### macOS
```bash
brew install glfw
```

#### Linux (Ubuntu/Debian)
```bash
sudo apt-get install libgl1-mesa-dev libglfw3-dev
```

#### Windows
Baixe e instale GLFW de [glfw.org](https://www.glfw.org/)

### Build

1. Clone o repositório:
```bash
git clone https://github.com/thsc47/black-hole-simulation.git
cd black-hole-simulation
```

2. Instale as dependências:
```bash
go mod download
```

3. Compile:
```bash
go build -o blackhole ./cmd/blackhole
```

4. Execute:
```bash
./blackhole
```

## Controles

### Mouse
- **Botão Esquerdo + Arrastar**: Orbitar câmera ao redor do buraco negro
- **Botão Direito + Arrastar**: Pan (mover câmera lateralmente)
- **Scroll Wheel**: Zoom in/out

### Teclado
- **Setas / WASD**: Orbitar câmera
- **Q / E**: Zoom in/out
- **Espaço**: Pausar/Continuar animação
- **R**: Toggle auto-rotação da câmera
- **+ / -**: Aumentar/Diminuir velocidade da simulação
- **Home**: Resetar posição da câmera
- **ESC**: Sair

## Estrutura do Projeto

```
black-hole-simulation/
├── cmd/
│   └── blackhole/
│       └── main.go              # Ponto de entrada da aplicação
├── internal/
│   ├── engine/
│   │   ├── window.go            # Gerenciamento de janela GLFW
│   │   ├── renderer.go          # Engine de renderização
│   │   └── input.go             # Gerenciamento de input
│   ├── graphics/
│   │   ├── shader.go            # Compilação e gerenciamento de shaders
│   │   └── camera.go            # Sistema de câmera orbital
│   ├── physics/
│   │   ├── blackhole.go         # Física do buraco negro
│   │   └── accretion.go         # Física do disco de acreção
│   └── scene/
│       └── scene.go             # Gerenciamento de cena
├── assets/
│   └── shaders/
│       ├── blackhole.vert       # Vertex shader
│       └── blackhole.frag       # Fragment shader (ray marching)
├── go.mod
├── go.sum
└── README.md
```

## Como Funciona

### Ray Marching

A simulação usa **ray marching** no fragment shader para traçar o caminho da luz ao redor do buraco negro. Para cada pixel na tela:

1. Um raio é gerado da câmera através do pixel
2. O raio é marchado em pequenos passos através do espaço
3. A cada passo, a direção do raio é atualizada baseado no campo gravitacional
4. Quando o raio atinge o disco de acreção, a cor é calculada baseada em temperatura e velocidade
5. Se o raio cai no event horizon, é renderizado como preto
6. Se o raio escapa, amostra o background de estrelas

### Gravitational Lensing

A curvatura da luz é calculada usando uma aproximação da métrica de Schwarzschild:

```
ds² = -(1 - rs/r)dt² + (1 - rs/r)⁻¹dr² + r²dΩ²
```

Onde:
- `rs` = raio de Schwarzschild = 2GM/c²
- `r` = distância do centro do buraco negro
- `G` = constante gravitacional
- `M` = massa do buraco negro
- `c` = velocidade da luz

### Efeito Doppler

O disco de acreção orbita o buraco negro em velocidades relativísticas. O efeito Doppler causa:

- **Blue shift** no lado que se aproxima do observador (disco aparece mais azul)
- **Red shift** no lado que se afasta do observador (disco aparece mais vermelho)

A mudança de frequência é calculada por:

```
λ' = λ × sqrt((1 + β)/(1 - β))
```

Onde β = v/c (velocidade como fração da velocidade da luz)

## Parâmetros de Configuração

### Buraco Negro
- **Massa**: 10 massas solares (configurável em `scene.go:48`)
- **Raio de Schwarzschild**: Calculado automaticamente (~29.5 km para 10 massas solares)

### Disco de Acreção
- **Raio Interno**: 3 × raio de Schwarzschild (ISCO)
- **Raio Externo**: 12 × raio de Schwarzschild
- **Espessura**: 0.15 unidades de simulação
- **Temperatura Base**: 10,000 K
- **Temperatura Máxima**: 50,000 K

### Câmera
- **FOV**: 45°
- **Posição Inicial**: (0, 5, 15)
- **Target**: (0, 0, 0)
- **Auto-rotação**: 5°/segundo

## Física Implementada

### Constantes Físicas
- `G = 6.674 × 10⁻¹¹ m³ kg⁻¹ s⁻²` (Constante gravitacional)
- `c = 2.998 × 10⁸ m/s` (Velocidade da luz)
- `M☉ = 1.989 × 10³⁰ kg` (Massa solar)

### Cálculos
- Raio de Schwarzschild: `rs = 2GM/c²`
- Photon Sphere: `r_photon = 1.5 × rs`
- ISCO (Schwarzschild): `r_ISCO = 3 × rs`
- Velocidade Orbital: `v = sqrt(GM/r)`
- Time Dilation: `t' = t × sqrt(1 - rs/r)`
- Escape Velocity: `v_escape = sqrt(2GM/r)`

## Performance

- **Ray Marching Steps**: Até 256 passos por pixel (adaptativo)
- **Resolução**: 1920x1080
- **FPS Alvo**: 60+ FPS (dependendo do hardware)
- **Otimizações**:
  - Step size adaptativo baseado em distância
  - Early termination quando alpha > 98%
  - Uniforms cacheados

## Possíveis Expansões Futuras

1. **Kerr Black Holes**: Adicionar rotação (spin parameter)
2. **Jatos Relativísticos**: Jatos de partículas dos polos
3. **Ondas Gravitacionais**: Visualização de ondas gravitacionais
4. **Sistema Binário**: Dois buracos negros orbitando
5. **VR Support**: Renderização estereoscópica
6. **Compute Shaders**: Física mais complexa em GPU
7. **Particle Systems**: Plasma e matéria ejetada
8. **Melhor Integração Geodésica**: RK4 ou método de ordem superior

## Referências

### Física
- Schwarzschild, K. (1916) - "Über das Gravitationsfeld eines Massenpunktes"
- Kerr, R. P. (1963) - "Gravitational Field of a Spinning Mass"
- Shakura & Sunyaev (1973) - "Black Holes in Binary Systems"

### Rendering
- Filme Interstellar (2014) - DNEG's Gravitational Lensing Renderer
- Event Horizon Telescope Collaboration (2019)
- Riccardo Antonelli - "Raymarching Distance Fields"

### Implementação
- go-gl Documentation - [https://github.com/go-gl](https://github.com/go-gl)
- Learn OpenGL - [https://learnopengl.com](https://learnopengl.com)
- Shadertoy Examples - [https://www.shadertoy.com](https://www.shadertoy.com)

## Licença

MIT License - veja LICENSE para detalhes

## Autor

**thsc47**

## Agradecimentos

- Comunidade Go-GL
- Comunidade OpenGL
- Físicos e astrofísicos que tornam possível entender buracos negros
- DNEG por inspiração do filme Interstellar
