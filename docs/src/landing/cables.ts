type Point = { x: number; y: number };
type Particle = Point & { px: number; py: number };

const stage = document.getElementById("stage")!;
const scene = document.getElementById("scene") as unknown as SVGSVGElement;
const toggle = document.getElementById("toggle") as HTMLButtonElement;
const status = document.getElementById("status")!;
const footer = stage.querySelector("footer")!;
const still = matchMedia("(prefers-reduced-motion: reduce)");

// The logo's own geometry: a disk of radius 200 around (256, 256), with the
// wire entering at y = 196.
const channel =
  "M56 196H97.5A36 36 0 0 1 132.7 224.4L152.6 315.9A28 28 0 0 0 207.4 315.9L228.6 218.1A28 28 0 0 1 283.4 218.1L304.6 315.9A28 28 0 0 0 359.4 315.9L379.3 224.4A36 36 0 0 1 414.5 196H456";

const damping = 0.982;
const plugLength = 48; // from the end of the cable to the collar that stops at the socket

class Rope {
  points: Particle[];
  private rest: number;

  constructor(
    public from: Point,
    public to: Point,
    slack: number,
    public pinned: boolean,
    private weight: number,
    count = 26,
    reach = Math.hypot(to.x - from.x, to.y - from.y),
  ) {
    this.rest = (reach * slack) / (count - 1);
    this.points = Array.from({ length: count }, (_, i) => {
      const t = i / (count - 1);
      const x = from.x + (to.x - from.x) * t;
      const y = from.y + (to.y - from.y) * t + Math.sin(t * Math.PI) * 20;
      return { x, y, px: x, py: y };
    });
  }

  step(floor: number) {
    const { points, rest } = this;
    const last = points.length - 1;
    let moved = 0;
    for (const p of points) {
      const vx = (p.x - p.px) * damping;
      const vy = (p.y - p.py) * damping;
      p.px = p.x;
      p.py = p.y;
      p.x += vx;
      p.y += vy + this.weight;
    }
    for (let round = 0; round < 30; round++) {
      for (let i = 0; i < last; i++) {
        const a = points[i];
        const b = points[i + 1];
        const dx = b.x - a.x;
        const dy = b.y - a.y;
        const length = Math.hypot(dx, dy) || 0.001;
        const shift = (length - rest) / length / 2;
        a.x += dx * shift;
        a.y += dy * shift;
        b.x -= dx * shift;
        b.y -= dy * shift;
      }
      Object.assign(points[0], this.from);
      if (this.pinned) Object.assign(points[last], this.to);
    }
    for (const p of points) {
      if (p.y > floor) {
        p.y = floor;
        p.px = p.x - (p.x - p.px) * 0.6;
      }
      moved = Math.max(moved, Math.abs(p.x - p.px) + Math.abs(p.y - p.py));
    }
    return moved;
  }

  path() {
    const p = this.points;
    let d = `M${p[0].x.toFixed(1)} ${p[0].y.toFixed(1)}`;
    for (let i = 1; i < p.length - 1; i++) {
      const x = (p[i].x + p[i + 1].x) / 2;
      const y = (p[i].y + p[i + 1].y) / 2;
      d += `Q${p[i].x.toFixed(1)} ${p[i].y.toFixed(1)} ${x.toFixed(1)} ${y.toFixed(1)}`;
    }
    const end = p[p.length - 1];
    return `${d}L${end.x.toFixed(1)} ${end.y.toFixed(1)}`;
  }

  at(share: number) {
    const i = Math.min(Math.floor(share * (this.points.length - 1)), this.points.length - 2);
    const a = this.points[i];
    const b = this.points[i + 1];
    // Labels stay readable even when the cable folds back.
    const angle = Math.atan((b.y - a.y) / (b.x - a.x || 0.001));
    return { x: a.x, y: a.y, angle };
  }

  // hang moves a settled cable so that its lowest point is at y.
  hang(y: number) {
    const shift = y - Math.max(...this.points.map((p) => p.y));
    for (const p of this.points) {
      p.y += shift;
      p.py = p.y;
      p.px = p.x;
    }
    this.from.y += shift;
    this.to.y += shift;
  }
}

function draw<K extends keyof SVGElementTagNameMap>(
  name: K,
  attributes: Record<string, string | number>,
  parent: Element = scene,
) {
  const element = document.createElementNS("http://www.w3.org/2000/svg", name);
  for (const [key, value] of Object.entries(attributes)) element.setAttribute(key, String(value));
  parent.append(element);
  return element;
}

function sleeve(label: string) {
  const group = draw("g", { class: "sleeve" });
  const width = label.length * 8 + 26;
  draw("rect", { x: -width / 2, y: -14, width, height: 28, rx: 7 }, group);
  draw("text", { y: 5 }, group).textContent = label;
  return group;
}

const place = (element: Element, x: number, y: number, angle: number) =>
  element.setAttribute("transform", `translate(${x.toFixed(1)} ${y.toFixed(1)}) rotate(${((angle * 180) / Math.PI).toFixed(1)})`);

const flood = draw("circle", { class: "flood" });
const others = (JSON.parse(stage.dataset.cables!) as string[]).map((label, i) => ({
  line: draw("path", { class: "cable" }),
  tag: sleeve(label),
  share: [0.2, 0.55, 0.8][i],
}));
const exitLine = draw("path", { class: "cable exit" });
const exitPackets = draw("path", { class: "packets" });
const disk = draw("g", {});
// The rings show where the plug goes.
for (let i = 0; i < 3; i++) draw("circle", { class: "ring-pulse", cx: 29, cy: 196, r: 23 }, disk);
draw("path", { class: "stub", d: "M29 196H100" }, disk);
draw("path", { class: "stub exit", d: "M412 196H483" }, disk);
const clip = draw("clipPath", { id: "disk" }, disk);
draw("circle", { cx: 256, cy: 256, r: 200.5 }, clip);
// The signal also covers the edge on the right, where it leaves the disk.
const signalClip = draw("clipPath", { id: "signal" }, disk);
draw("circle", { cx: 256, cy: 256, r: 200.5 }, signalClip);
draw("rect", { x: 420, y: 170, width: 40, height: 52 }, signalClip);
draw("circle", { class: "disk", cx: 256, cy: 256, r: 200 }, disk);
draw("path", { class: "channel", d: channel }, draw("g", { "clip-path": "url(#disk)" }, disk));
draw("path", { class: "signal", d: channel, pathLength: 1 }, draw("g", { "clip-path": "url(#signal)" }, disk));
draw("circle", { class: "port", cx: 29, cy: 196, r: 9 }, disk);
const discordEdge = draw("path", { class: "edge" });
const discordLine = draw("path", { class: "cable discord" });
const discordPackets = draw("path", { class: "packets" });
const discordTag = sleeve("Discord");
const plug = draw("g", { class: "plug" });
draw("rect", { class: "grip", x: -34, y: -44, width: 128, height: 88 }, plug);
draw("rect", { class: "tip", x: 46, y: -7, width: 28, height: 14, rx: 5 }, plug);
draw("rect", { class: "body", x: -6, y: -17, width: 48, height: 34, rx: 9 }, plug);
draw("rect", { class: "ring", x: 38, y: -12, width: 10, height: 24, rx: 3 }, plug);
const hint = draw("text", { class: "hint" });
hint.textContent = stage.dataset.hint!;

let size = { width: 0, height: 0 };
let floor = 0;
let jack: Point = { x: 0, y: 0 };
let ropes: Rope[] = [];
let exit: Rope;
let discord: Rope;
let discordShare = 0;
let on = false;
let held = false;
let flying = false;
let angle = 0;
let quiet = 0;
let running = false;

// The cable ends where the plug's body starts.
const seat = () => ({ x: jack.x - plugLength, y: jack.y });

function layout() {
  size = { width: stage.clientWidth, height: stage.clientHeight };
  const { width, height } = size;
  const narrow = width <= 760;
  const ground = height - footer.offsetHeight;
  const cable = narrow ? 11 : 15;
  const lowest = status.getBoundingClientRect().bottom - stage.getBoundingClientRect().top;
  floor = ground - cable / 2;
  stage.style.setProperty("--cable", `${cable}px`);

  const radius = narrow ? Math.min(width * 0.23, 105) : Math.min(ground * 0.29, width * 0.18);
  const scale = radius / 200;
  const center = narrow
    ? { x: width * 0.63, y: lowest + radius + 24 }
    : { x: width * 0.755, y: ground * 0.42 };
  const origin = { x: center.x - 256 * scale, y: center.y - 256 * scale };
  disk.setAttribute("transform", `translate(${origin.x} ${origin.y}) scale(${scale})`);
  const wire = origin.y + 196 * scale;
  jack = { x: origin.x + 6 * scale, y: wire };
  const out = { x: origin.x + 483 * scale, y: wire };

  // Discord's cable lies on the ground, the others hang above it.
  const top = Math.max(center.y + radius, lowest);
  const room = ground - 52 - top;
  ropes = others.map((_, i) => {
    const rope = new Rope({ x: -30, y: i % 2 ? 8 : 0 }, { x: width + 30, y: i % 2 ? 0 : 8 }, 0.99, true, 0.22);
    for (let round = 0; round < 200; round++) rope.step(Infinity);
    rope.hang(top + room * (0.5 + i * 0.26));
    return rope;
  });
  exit = new Rope(out, { x: width + 30, y: wire + 40 }, 1.12, true, 0.55, 14);

  // The cable must be long enough for the socket and still lie flat on the
  // ground, so its start moves out of view until both fit.
  const end = seat();
  const slack = narrow ? 1.08 : 1.14;
  const rest = { x: end.x + (narrow ? 110 : width * 0.2), y: ground - 60 };
  const start = { x: -30, y: ground - 40 };
  let reach = 0;
  do {
    start.x -= 20;
    reach = Math.hypot(end.x - start.x, end.y - start.y);
  } while (rest.x - start.x < reach * slack * 0.97 && start.x > -2500);
  discord = new Rope(start, on ? end : rest, slack, on, 0.55, Math.min(70, Math.round(reach / 28)), reach);
  discordShare = (width * (narrow ? 0.35 : 0.1) - start.x) / (rest.x - start.x);

  const farthest = Math.hypot(Math.max(jack.x, width - jack.x), Math.max(jack.y, height - jack.y));
  flood.setAttribute("r", String(farthest + 20));
  flood.setAttribute("cx", String(jack.x));
  flood.setAttribute("cy", String(jack.y));
  flood.style.transformOrigin = `${jack.x}px ${jack.y}px`;

  for (let i = 0; i < 240; i++) step();
  render();
  wake();
}

function step() {
  let moved = discord.step(floor - 13);
  for (const rope of [...ropes, exit]) moved = Math.max(moved, rope.step(floor - 13));
  return moved;
}

function render() {
  others.forEach(({ line, tag, share }, i) => {
    line.setAttribute("d", ropes[i].path());
    const spot = ropes[i].at(share);
    place(tag, spot.x, spot.y, spot.angle);
  });
  const out = exit.path();
  exitLine.setAttribute("d", out);
  exitPackets.setAttribute("d", out);

  const d = discord.path();
  discordEdge.setAttribute("d", d);
  discordLine.setAttribute("d", d);
  discordPackets.setAttribute("d", d);
  const spot = discord.at(discordShare);
  place(discordTag, spot.x, spot.y, spot.angle);

  const end = discord.points[discord.points.length - 1];
  const before = discord.points[discord.points.length - 4];
  const near = Math.hypot(end.x - seat().x, end.y - seat().y);
  const free = Math.atan2(end.y - before.y, end.x - before.x);
  // The plug turns towards the socket as it gets close.
  const target = on ? 0 : free * Math.min(1, near / 180);
  const turn = Math.atan2(Math.sin(target - angle), Math.cos(target - angle));
  angle += still.matches ? turn : turn * 0.3;
  place(plug, end.x, end.y, angle);
  hint.setAttribute("x", (end.x + 88).toFixed(1));
  hint.setAttribute("y", (end.y + 7).toFixed(1));
}

function loop() {
  const moved = step();
  render();
  quiet = moved < 0.05 && !held && !flying ? quiet + 1 : 0;
  if (quiet > 40) {
    running = false;
    return;
  }
  requestAnimationFrame(loop);
}

function wake() {
  quiet = 0;
  if (running || still.matches) return;
  running = true;
  requestAnimationFrame(loop);
}

function settle() {
  if (!still.matches) return wake();
  for (let i = 0; i < 240; i++) step();
  render();
}

function connect(value: boolean) {
  on = value;
  stage.classList.toggle("on", on);
  toggle.textContent = on ? toggle.dataset.on! : toggle.dataset.off!;
  status.querySelector("[role=status]")!.textContent = on ? status.dataset.on! : status.dataset.off!;
  document.querySelector("meta[name=theme-color]")!.setAttribute("content", on ? "#ff3b47" : "#f7f7f5");
  discord.pinned = on;
  if (on) {
    discord.to = seat();
    // The socket takes the hit, so the cable behind it jumps.
    for (const p of exit.points) p.py += 5;
  }
  settle();
}

function fly() {
  if (still.matches) return connect(true);
  const end = discord.points[discord.points.length - 1];
  const from = { x: end.x, y: end.y };
  const start = performance.now();
  flying = true;
  discord.pinned = true;
  discord.to = from;
  wake();
  const move = (now: number) => {
    if (held) {
      flying = false;
      return;
    }
    const t = Math.min((now - start) / 720, 1);
    const ease = t < 0.5 ? 4 * t ** 3 : 1 - (-2 * t + 2) ** 3 / 2;
    const to = seat();
    discord.to = {
      x: from.x + (to.x - from.x) * ease - Math.sin(ease * Math.PI) * 50,
      y: from.y + (to.y - from.y) * ease,
    };
    if (t < 1) return requestAnimationFrame(move);
    flying = false;
    connect(true);
  };
  requestAnimationFrame(move);
}

function drop() {
  connect(false);
  const end = discord.points[discord.points.length - 1];
  end.px = end.x + 14;
  settle();
}

toggle.addEventListener("click", () => {
  if (flying) return;
  if (on) drop();
  else fly();
});

const pointer = (event: PointerEvent) => {
  const box = stage.getBoundingClientRect();
  return { x: event.clientX - box.left, y: event.clientY - box.top };
};

plug.addEventListener("pointerdown", (event) => {
  plug.setPointerCapture(event.pointerId);
  held = true;
  stage.classList.add("held");
  const end = discord.points[discord.points.length - 1];
  discord.to = { x: end.x, y: end.y };
  discord.pinned = true;
  wake();
  event.preventDefault();
});

plug.addEventListener("pointermove", (event) => {
  if (!held) return;
  const at = pointer(event);
  const to = { x: at.x - 18, y: Math.min(at.y, floor - 13) };
  const distance = Math.hypot(to.x - seat().x, to.y - seat().y);
  if (on && distance > 70) connect(false);
  if (!on && distance < 46) connect(true);
  if (!on) {
    discord.pinned = true;
    discord.to = to;
    if (still.matches) settle();
  }
});

function release() {
  if (!held) return;
  held = false;
  stage.classList.remove("held");
  if (!on) discord.pinned = false;
  settle();
}

plug.addEventListener("pointerup", release);
plug.addEventListener("pointercancel", release);

// Every cable can be plucked, but only one can be unplugged.
let last: Point | undefined;
stage.addEventListener("pointermove", (event) => {
  const at = pointer(event);
  const speed = last ? { x: at.x - last.x, y: at.y - last.y } : { x: 0, y: 0 };
  last = at;
  if (still.matches || held) return;
  for (const rope of [...ropes, exit]) {
    for (const p of rope.points) {
      const distance = Math.hypot(p.x - at.x, p.y - at.y);
      if (distance > 46) continue;
      const force = (1 - distance / 46) * 0.28;
      p.px -= Math.max(-24, Math.min(24, speed.x)) * force * 0.4;
      p.py -= Math.max(-24, Math.min(24, speed.y)) * force;
      wake();
    }
  }
});

toggle.hidden = false;
status.hidden = false;
layout();
document.fonts.ready.then(layout);

let width = stage.clientWidth;
new ResizeObserver(() => {
  if (stage.clientWidth === width && stage.clientHeight === size.height) return;
  width = stage.clientWidth;
  layout();
}).observe(stage);

// One small hop shows that the loose plug can move.
if (!still.matches) {
  setTimeout(() => {
    if (on || held || flying) return;
    for (const p of discord.points.slice(-9)) p.py += 9;
    wake();
  }, 1200);
}
