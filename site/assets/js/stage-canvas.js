import {
  AdditiveBlending,
  BufferGeometry,
  Color,
  Float32BufferAttribute,
  Mesh,
  PerspectiveCamera,
  PlaneGeometry,
  Points,
  PointsMaterial,
  Scene,
  ShaderMaterial,
  WebGLRenderer,
} from "three";

/**
 * Renders an atmospheric dark-stage WebGL backdrop with subtle golden spotlight beams
 * and drifting dust motes. Skips automatically when reduced motion is preferred.
 */
export function initStageCanvas(container) {
  if (!container) return;

  const prefersReducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (prefersReducedMotion) return;

  let renderer;
  try {
    renderer = new WebGLRenderer({
      alpha: true,
      antialias: false,
      powerPreference: "low-power",
    });
  } catch {
    return;
  }

  const width = container.clientWidth || window.innerWidth;
  const height = container.clientHeight || 680;
  const dpr = Math.min(window.devicePixelRatio || 1, 1.75);

  renderer.setPixelRatio(dpr);
  renderer.setSize(width, height);
  renderer.domElement.className = "pointer-events-none h-full w-full block";
  renderer.domElement.setAttribute("aria-hidden", "true");
  container.appendChild(renderer.domElement);

  const scene = new Scene();
  const camera = new PerspectiveCamera(45, width / height, 0.1, 100);
  camera.position.z = 12;

  // Atmospheric volumetric spotlight beams
  const beamGeometry = new PlaneGeometry(22, 15, 1, 1);
  const beamMaterial = new ShaderMaterial({
    transparent: true,
    depthWrite: false,
    blending: AdditiveBlending,
    uniforms: {
      uTime: { value: 0 },
      uPointer: { value: [0, 0] },
      uColor: { value: new Color(0xe8a838) },
    },
    vertexShader: `
      varying vec2 vUv;
      void main() {
        vUv = uv;
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      uniform float uTime;
      uniform vec2 uPointer;
      uniform vec3 uColor;
      varying vec2 vUv;

      void main() {
        vec2 p = vUv;
        float sway = sin(uTime * 0.25) * 0.04 + uPointer.x * 0.05;
        float beam1 = smoothstep(0.36, 0.0, abs((p.x - 0.32 - sway) - (1.0 - p.y) * 0.26));
        float beam2 = smoothstep(0.42, 0.0, abs((p.x - 0.72 + sway * 0.7) + (1.0 - p.y) * 0.22));
        float verticalFade = smoothstep(0.0, 0.85, p.y) * smoothstep(1.0, 0.25, p.y);
        float intensity = (beam1 * 0.12 + beam2 * 0.09) * verticalFade;
        gl_FragColor = vec4(uColor, intensity);
      }
    `,
  });
  const beamMesh = new Mesh(beamGeometry, beamMaterial);
  beamMesh.position.z = -2;
  scene.add(beamMesh);

  // Subtle floating stage dust motes
  const particleCount = 110;
  const positions = new Float32Array(particleCount * 3);
  const speeds = new Float32Array(particleCount);
  for (let i = 0; i < particleCount; i++) {
    positions[i * 3] = (Math.random() - 0.5) * 20;
    positions[i * 3 + 1] = (Math.random() - 0.5) * 11;
    positions[i * 3 + 2] = (Math.random() - 0.5) * 6;
    speeds[i] = 0.08 + Math.random() * 0.18;
  }

  const particleGeo = new BufferGeometry();
  particleGeo.setAttribute("position", new Float32BufferAttribute(positions, 3));
  const particleMat = new PointsMaterial({
    color: 0xf5b94e,
    size: 0.075,
    transparent: true,
    opacity: 0.45,
    blending: AdditiveBlending,
    depthWrite: false,
  });
  const particles = new Points(particleGeo, particleMat);
  scene.add(particles);

  let targetX = 0;
  let targetY = 0;
  const onPointerMove = (ev) => {
    targetX = (ev.clientX / window.innerWidth - 0.5) * 2;
    targetY = (ev.clientY / window.innerHeight - 0.5) * 2;
  };
  window.addEventListener("pointermove", onPointerMove, { passive: true });

  const onResize = () => {
    if (!container) return;
    const w = container.clientWidth || window.innerWidth;
    const h = container.clientHeight || 680;
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    renderer.setSize(w, h);
  };
  window.addEventListener("resize", onResize, { passive: true });

  let isVisible = true;
  let rafId = 0;
  let last = performance.now();

  const observer = new IntersectionObserver(
    (entries) => {
      isVisible = entries[0]?.isIntersecting ?? true;
    },
    { threshold: 0.01 }
  );
  observer.observe(container);

  const tick = (now) => {
    rafId = requestAnimationFrame(tick);
    if (!isVisible) {
      last = now;
      return;
    }

    const dt = Math.min((now - last) / 1000, 0.05);
    last = now;
    const elapsed = now * 0.001;

    beamMaterial.uniforms.uTime.value = elapsed;
    beamMaterial.uniforms.uPointer.value[0] +=
      (targetX - beamMaterial.uniforms.uPointer.value[0]) * 0.04;
    beamMaterial.uniforms.uPointer.value[1] +=
      (targetY - beamMaterial.uniforms.uPointer.value[1]) * 0.04;

    const posAttr = particleGeo.getAttribute("position");
    for (let i = 0; i < particleCount; i++) {
      let y = posAttr.getY(i) + speeds[i] * dt;
      if (y > 5.8) y = -5.8;
      posAttr.setY(i, y);
    }
    posAttr.needsUpdate = true;

    camera.position.x += (targetX * 0.35 - camera.position.x) * 0.03;
    camera.position.y += (-targetY * 0.2 - camera.position.y) * 0.03;

    renderer.render(scene, camera);
  };

  rafId = requestAnimationFrame(tick);

  return () => {
    cancelAnimationFrame(rafId);
    observer.disconnect();
    window.removeEventListener("pointermove", onPointerMove);
    window.removeEventListener("resize", onResize);
    beamGeometry.dispose();
    beamMaterial.dispose();
    particleGeo.dispose();
    particleMat.dispose();
    renderer.dispose();
  };
}
