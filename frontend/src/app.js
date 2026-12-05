import { buildHexGrid, axialToPixel, hexPolygonPoints } from "./hex.js";

const state = {
  campaignName: "Frontier Sandbox",
  cartridgeName: "starter-frontier",
  day: 1,
  watch: 1,
  party: { q: 0, r: 0 },
  selectedKey: "0,0",
  spoilerMask: true,
  hexes: buildHexGrid(3, { q: 0, r: 0 }),
  clocks: [
    { id: "torches", name: "Torches / Rations", current: 1, max: 6 },
    { id: "wardens", name: "Warden Patrols", current: 2, max: 6 },
  ],
  rumours: [
    "03.01: Smoke rising past Timberland ridge",
    "05.03: Missing courier near old ferry",
  ],
  logs: [],
};

function keyOf(q, r) {
  return `${q},${r}`;
}

function getSelectedHex() {
  return state.hexes.find((h) => keyOf(h.q, h.r) === state.selectedKey) || state.hexes[0];
}

function appendLog(tag, message) {
  const ts = new Date().toISOString().slice(11, 19);
  state.logs.unshift(`[${ts}] [${tag}] ${message}`);
  renderLog();
}

function backend() {
  return window?.go?.app?.Service || null;
}

function fallbackRoll(expr) {
  const match = expr.trim().match(/^(\d+)d(\d+)([+-]\d+)?$/i);
  if (!match) return { expr, total: 0, rolls: [], error: "Invalid expression" };
  const count = Math.min(Number(match[1]), 100);
  const sides = Math.min(Number(match[2]), 1000);
  const mod = match[3] ? Number(match[3]) : 0;
  const rolls = [];
  let sum = 0;
  for (let i = 0; i < count; i++) {
    const v = Math.floor(Math.random() * sides) + 1;
    rolls.push(v);
    sum += v;
  }
  return { expr, rolls, modifier: mod, total: sum + mod };
}

async function handleRollDice() {
  const expr = document.getElementById("dice-expr").value;
  const svc = backend();
  const res = svc?.RollDice ? await svc.RollDice(expr) : fallbackRoll(expr);
  if (res.error) {
    appendLog("ERR", res.error);
    return;
  }
  appendLog("ROLL", `${res.expr} -> ${res.total} [${res.rolls.join(",")}]`);
}

async function handleAskOracle() {
  const raw = document.getElementById("oracle-odds").value;
  const [likelihood, targetStr] = raw.split(":");
  const target = Number(targetStr);
  const svc = backend();
  if (svc?.AskOracle) {
    const res = await svc.AskOracle(likelihood, target);
    const twistPart = res.twist ? ` (${res.twist})` : "";
    appendLog("ORACLE", `${likelihood} [${target}] vs ${res.total}: ${res.answer}${twistPart}`);
    return;
  }
  const r = fallbackRoll("3d6");
  const ans = r.total <= target ? "YES" : "NO";
  appendLog("ORACLE", `${likelihood} [${target}] vs ${r.total}: ${ans}`);
}

async function handleGenerateHex() {
  const hex = getSelectedHex();
  if (!hex) return;
  const svc = backend();
  let encounter = "Patrol of Border Wardens (2 active)";
  if (svc?.RollTable) {
    encounter = await svc.RollTable("encounter");
  }
  hex.terrain = hex.terrain || "Timberland";
  hex.landmark = hex.landmark || "Weathered Waystone";
  hex.encounter = encounter;
  appendLog("HEX", `Stocked ${hex.label} (${hex.terrain})`);
  renderInspector();
}

function handleRevealHex() {
  const hex = getSelectedHex();
  if (!hex) return;
  hex.state = "revealed";
  if (!hex.terrain) hex.terrain = "Open Plains";
  appendLog("MAP", `Revealed hex ${hex.label}`);
  renderHexGrid();
  renderInspector();
}

function renderTopbar() {
  document.getElementById("campaign-name").textContent = state.campaignName;
  document.getElementById("cartridge-name").textContent = state.cartridgeName;
  document.getElementById("world-clock").textContent =
    `DAY ${String(state.day).padStart(2, "0")} · WATCH ${String(state.watch).padStart(2, "0")}`;
  const btn = document.getElementById("btn-spoiler-mask");
  btn.setAttribute("aria-pressed", String(state.spoilerMask));
  btn.textContent = state.spoilerMask ? "SPOILERS: MASKED" : "SPOILERS: OPEN";
}

function renderLists() {
  const rList = document.getElementById("rumour-list");
  rList.innerHTML = state.rumours.map((r) => `<li>${r}</li>`).join("");

  const cList = document.getElementById("clock-list");
  cList.innerHTML = state.clocks
    .map(
      (c) =>
        `<div class="clock-item"><span>${c.name}</span><span>[${c.current}/${c.max}]</span></div>`
    )
    .join("");
}

function renderHexGrid() {
  const wrap = document.getElementById("hex-canvas-wrap");
  const radius = 26;
  const svgNS = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(svgNS, "svg");
  svg.setAttribute("viewBox", "-170 -150 340 300");

  for (const h of state.hexes) {
    const { x, y } = axialToPixel(h.q, h.r, radius);
    const poly = document.createElementNS(svgNS, "polygon");
    const isSelected = keyOf(h.q, h.r) === state.selectedKey;
    poly.setAttribute("points", hexPolygonPoints(x, y, radius - 1.5));
    poly.setAttribute(
      "class",
      `hex-poly ${h.state === "revealed" ? "revealed" : ""} ${isSelected ? "selected" : ""}`
    );
    poly.addEventListener("click", () => {
      state.selectedKey = keyOf(h.q, h.r);
      renderHexGrid();
      renderInspector();
    });

    const lbl = document.createElementNS(svgNS, "text");
    lbl.setAttribute("x", String(x));
    lbl.setAttribute("y", String(y + 3));
    lbl.setAttribute("class", "hex-label");
    lbl.textContent = h.label;

    svg.appendChild(poly);
    svg.appendChild(lbl);

    if (h.q === state.party.q && h.r === state.party.r) {
      const p = document.createElementNS(svgNS, "text");
      p.setAttribute("x", String(x));
      p.setAttribute("y", String(y - 9));
      p.setAttribute("class", "hex-party");
      p.textContent = "PARTY";
      svg.appendChild(p);
    }
  }

  wrap.innerHTML = "";
  wrap.appendChild(svg);
}

function renderInspector() {
  const hex = getSelectedHex();
  const readout = document.getElementById("selected-hex-readout");
  const box = document.getElementById("hex-inspector");
  if (!hex) return;

  readout.textContent = `SEL: ${hex.label} (${hex.state})`;
  const encText = !hex.encounter
    ? "none rolled"
    : state.spoilerMask && hex.state !== "revealed"
      ? "[MASKED - reveal hex to inspect]"
      : hex.encounter;

  box.textContent = [
    `HEX: ${hex.label} [${hex.state}]`,
    `TERRAIN: ${hex.terrain || "unknown"}`,
    `LANDMARK: ${hex.landmark || "none"}`,
    `ENCOUNTER: ${encText}`,
  ].join("\n");
}

function renderLog() {
  const el = document.getElementById("session-log");
  el.innerHTML = state.logs.map((line) => `<div class="log-line">${line}</div>`).join("");
}

function bindEvents() {
  document.getElementById("btn-roll-dice").addEventListener("click", handleRollDice);
  document.getElementById("btn-ask-oracle").addEventListener("click", handleAskOracle);
  document.getElementById("btn-gen-hex").addEventListener("click", handleGenerateHex);
  document.getElementById("btn-reveal-hex").addEventListener("click", handleRevealHex);

  document.getElementById("btn-spoiler-mask").addEventListener("click", () => {
    state.spoilerMask = !state.spoilerMask;
    renderTopbar();
    renderInspector();
  });

  document.getElementById("btn-clear-log").addEventListener("click", () => {
    state.logs = [];
    renderLog();
  });

  document.querySelectorAll("[data-mobile-tab]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const tab = btn.getAttribute("data-mobile-tab");
      document.querySelectorAll("[data-mobile-tab]").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");

      const left = document.querySelector(".col-left");
      const center = document.querySelector(".col-center");
      const right = document.querySelector(".col-right");
      [left, center, right].forEach((c) => {
        c.classList.remove("mobile-active", "log-only");
      });

      if (tab === "leads") left.classList.add("mobile-active");
      else if (tab === "oracle") right.classList.add("mobile-active");
      else if (tab === "log") {
        center.classList.add("mobile-active", "log-only");
      } else {
        center.classList.add("mobile-active");
      }
    });
  });
}

function init() {
  bindEvents();
  renderTopbar();
  renderLists();
  renderHexGrid();
  renderInspector();
  appendLog("INIT", "rpgdeck frontend proof-of-life ready");
}

init();