import { buildHexGrid, axialToPixel, hexPolygonPoints } from "./hex.js";

const state = {
  campaignName: "Frontier Sandbox",
  cartridgeName: "loading",
  appVersion: "dev",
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
  const svc = window?.go?.app?.Service;
  if (!svc) {
    throw new Error("rpgdeck backend is unavailable");
  }
  return svc;
}

function errorMessage(err) {
  return err instanceof Error ? err.message : String(err);
}

async function handleRollDice() {
  const expr = document.getElementById("dice-expr").value;
  try {
    const res = await backend().RollDice(expr);
    appendLog("ROLL", `${res.expr} -> ${res.total} [${res.rolls.join(",")}]`);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleAskOracle() {
  const raw = document.getElementById("oracle-odds").value;
  const [likelihood, targetStr] = raw.split(":");
  const target = Number(targetStr);
  try {
    const res = await backend().AskOracle(likelihood, target);
    const twistPart = res.twist ? ` (${res.twist})` : "";
    appendLog("ORACLE", `${likelihood} [${target}] vs ${res.total}: ${res.answer}${twistPart}`);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleGenerateHex() {
  const hex = getSelectedHex();
  if (!hex) return;

  try {
    const svc = backend();
    const [terrain, landmark, encounter] = await Promise.all([
      hex.terrain ? Promise.resolve(hex.terrain) : svc.RollTable("terrain"),
      hex.landmark ? Promise.resolve(hex.landmark) : svc.RollTable("landmark"),
      svc.RollTable("encounter"),
    ]);

    hex.terrain = terrain;
    hex.landmark = landmark;
    hex.encounter = encounter;
    appendLog("HEX", `Stocked ${hex.label} (${hex.terrain})`);
    renderInspector();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleRevealHex() {
  const hex = getSelectedHex();
  if (!hex) return;

  try {
    const svc = backend();
    if (!hex.terrain) hex.terrain = await svc.RollTable("terrain");
    if (!hex.landmark) hex.landmark = await svc.RollTable("landmark");
    hex.state = "revealed";
    appendLog("MAP", `Revealed hex ${hex.label}`);
    renderHexGrid();
    renderInspector();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

function renderTopbar() {
  document.getElementById("campaign-name").textContent = state.campaignName;
  document.getElementById("cartridge-name").textContent = state.cartridgeName;
  document.getElementById("app-version").textContent = `BUILD ${state.appVersion}`;
  document.getElementById("world-clock").textContent =
    `DAY ${String(state.day).padStart(2, "0")} · WATCH ${String(state.watch).padStart(2, "0")}`;
  const btn = document.getElementById("btn-spoiler-mask");
  btn.setAttribute("aria-pressed", String(state.spoilerMask));
  btn.textContent = state.spoilerMask ? "SPOILERS: MASKED" : "SPOILERS: OPEN";
}

function renderLists() {
  const rList = document.getElementById("rumour-list");
  rList.replaceChildren(
    ...state.rumours.map((text) => {
      const li = document.createElement("li");
      li.textContent = text;
      return li;
    })
  );

  const cList = document.getElementById("clock-list");
  cList.replaceChildren(
    ...state.clocks.map((c) => {
      const item = document.createElement("div");
      item.className = "clock-item";

      const name = document.createElement("span");
      name.textContent = c.name;

      const value = document.createElement("span");
      value.textContent = `[${c.current}/${c.max}]`;

      item.append(name, value);
      return item;
    })
  );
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

  wrap.replaceChildren(svg);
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
  el.replaceChildren(
    ...state.logs.map((line) => {
      const entry = document.createElement("div");
      entry.className = "log-line";
      entry.textContent = line;
      return entry;
    })
  );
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

async function loadStartupInfo() {
  const svc = backend();
  const [cart, build] = await Promise.all([svc.Info(), svc.BuildInfo()]);
  state.cartridgeName = `${cart.name} (${cart.id})`;
  state.appVersion = build.version;
  renderTopbar();
  document.getElementById("app-version").title =
    `commit ${build.commit} · built ${build.buildDate}`;
  appendLog("INIT", `rpgdeck ready - ${cart.name} (${cart.id}) - ${build.version}`);
}

function init() {
  bindEvents();
  renderTopbar();
  renderLists();
  renderHexGrid();
  renderInspector();
  loadStartupInfo().catch((err) => appendLog("ERR", errorMessage(err)));
}

init();