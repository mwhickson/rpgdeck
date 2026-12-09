import { buildHexGrid, axialToPixel, hexPolygonPoints, hexLabel } from "./hex.js";

const state = {
  campaignName: "",
  cartridgeName: "loading",
  appVersion: "dev",
  build: { commit: "", buildDate: "" },
  day: 1,
  watch: 1,
  watchesPerDay: 3,
  party: { q: 0, r: 0 },
  selectedKey: "0,0",
  spoilerMask: true,
  hexes: [],
  clocks: [],
  rumours: [],
  logs: [],
  oracleTiers: [],
  noteDraftKey: "",
  noteDraft: "",
  resetArmed: false,
};

function keyOf(q, r) {
  return `${q},${r}`;
}

function getSelectedHex() {
  return state.hexes.find((h) => keyOf(h.q, h.r) === state.selectedKey) || state.hexes[0];
}

function appendLog(tag, message) {
  const ts = new Date().toISOString().slice(11, 19);
  state.logs.unshift({ ts, tag: String(tag).toUpperCase(), message });
  renderLog();
}

function formatLogEntry(entry) {
  return {
    ts: (entry.timestamp || "").slice(11, 19) || "--:--:--",
    tag: (entry.entryType || "note").toUpperCase(),
    message: entry.summary,
  };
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

function hydrateHexes(saved, party) {
  const byKey = new Map((saved || []).map((h) => [keyOf(h.q, h.r), h]));
  return buildHexGrid(3, party).map((base) => {
    const stored = byKey.get(keyOf(base.q, base.r));
    if (!stored) return base;
    return {
      q: base.q,
      r: base.r,
      label: base.label,
      state: stored.state,
      terrain: stored.terrain,
      color: stored.color || "",
      landmark: stored.landmark,
      encounter: stored.encounterGm || "",
      encounterRevealed: Boolean(stored.encounterRevealed),
      notes: stored.notes || "",
    };
  });
}

function applySnapshot(snapshot) {
  const campaign = snapshot.campaign;
  const previousKey = state.selectedKey;

  state.campaignName = campaign.name;
  state.day = campaign.worldDay;
  state.watch = campaign.worldWatch;
  state.watchesPerDay = snapshot.watchesPerDay || 3;
  state.party = { q: campaign.partyQ, r: campaign.partyR };
  state.hexes = hydrateHexes(snapshot.hexes, state.party);

  const available = new Set(state.hexes.map((h) => keyOf(h.q, h.r)));
  state.selectedKey = available.has(previousKey)
    ? previousKey
    : keyOf(state.party.q, state.party.r);

  state.spoilerMask = snapshot.spoilerMask !== false;
  state.clocks = (snapshot.clocks || []).map((c) => ({
    id: c.id,
    name: c.name,
    current: c.current,
    max: c.max,
  }));
  state.rumours = (snapshot.rumours || [])
    .filter((r) => !r.status || r.status === "active")
    .map((r) => ({
      id: r.id,
      title: r.title,
      targetQ: r.targetQ,
      targetR: r.targetR,
    }));
  state.logs = (snapshot.log || []).map(formatLogEntry).reverse();
  state.oracleTiers = snapshot.oracleTiers || [];
  state.cartridgeName = `${snapshot.cartridge.name} (${snapshot.cartridge.id})`;
  state.appVersion = snapshot.build.version;
  state.build = snapshot.build;

  renderAll();
  renderCartridgeWarning(snapshot.cartridgeStatus);
}

function renderCartridgeWarning(status) {
  const banner = document.getElementById("cartridge-warning");
  const warningText = document.getElementById("cartridge-warning-text");
  if (status && status.matches === false) {
    const changed = (status.changed || []).join(", ");
    warningText.textContent =
      `CARTRIDGE CHANGED (${changed}). Saved hexes were created with the previous content. ` +
      "Choose how to continue.";
    banner.hidden = false;
  } else {
    warningText.textContent = "";
    banner.hidden = true;
  }
}

async function handleRollDice() {
  const expr = document.getElementById("dice-expr").value;
  try {
    const res = await backend().RollDice(expr);
    const message = `${res.expr} -> ${res.total} [${res.rolls.join(",")}]`;
    const entry = await backend().LogEvent("roll", message);
    state.logs.unshift(formatLogEntry(entry));
    renderLog();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleAskOracle() {
  const likelihood = document.getElementById("oracle-odds").value;
  try {
    const res = await backend().AskOracle(likelihood);
    const twistPart = res.twist ? ` (${res.twist})` : "";
    const message = `${res.likelihood} [${res.target}] vs ${res.total}: ${res.answer}${twistPart}`;
    const entry = await backend().LogEvent("oracle", message);
    state.logs.unshift(formatLogEntry(entry));
    renderLog();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleWatchCheck() {
  try {
    const snapshot = await backend().WatchCheck();
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleGenerateHex() {
  const hex = getSelectedHex();
  if (!hex) return;

  try {
    const snapshot = await backend().StockHex(hex.q, hex.r);
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleRevealHex() {
  const hex = getSelectedHex();
  if (!hex) return;

  try {
    const snapshot = await backend().RevealHex(hex.q, hex.r);
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleMoveParty() {
  const hex = getSelectedHex();
  if (!hex) return;

  try {
    const snapshot = await backend().MoveParty(hex.q, hex.r);
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleToggleSpoiler() {
  try {
    const snapshot = await backend().ToggleSpoilerMask();
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleAdoptCartridge() {
  try {
    await backend().AdoptActiveCartridge();
    await loadStartupInfo();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleNewCampaign() {
  try {
    await backend().StartNewCampaign();
    await loadStartupInfo();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleClearLog() {
  try {
    await backend().ClearLog();
    state.logs = [];
    renderLog();
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleSaveNote(q, r, notes) {
  try {
    const snapshot = await backend().SaveHexNote(q, r, notes);
    state.noteDraftKey = "";
    state.noteDraft = "";
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleAdjustClock(id, delta) {
  try {
    const snapshot = await backend().AdjustClock(id, delta);
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleResolveRumour(id) {
  try {
    const snapshot = await backend().ResolveRumour(id);
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleResetBoard() {
  const btn = document.getElementById("btn-reset-board");
  if (!state.resetArmed) {
    state.resetArmed = true;
    btn.textContent = "CONFIRM RESET";
    btn.setAttribute("aria-pressed", "true");
    return;
  }
  state.resetArmed = false;
  btn.textContent = "RESET BOARD";
  btn.setAttribute("aria-pressed", "false");
  try {
    const snapshot = await backend().ResetBoard();
    state.noteDraftKey = "";
    state.noteDraft = "";
    applySnapshot(snapshot);
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

async function handleExportLog() {
  const output = document.getElementById("export-output");
  const logStream = document.getElementById("session-log");
  if (!output.hidden) {
    output.textContent = "";
    output.hidden = true;
    logStream.hidden = false;
    return;
  }
  try {
    const result = await backend().SaveMarkdownExport();
    appendLog("FILE", `Saved ${result.path}`);
    output.textContent = `Saved to ${result.path}\n\n${result.markdown}`;
    output.hidden = false;
    logStream.hidden = true;
  } catch (err) {
    appendLog("ERR", errorMessage(err));
  }
}

function renderTopbar() {
  document.getElementById("campaign-name").textContent = state.campaignName;
  document.getElementById("cartridge-name").textContent = state.cartridgeName;
  document.getElementById("app-version").textContent = `BUILD ${state.appVersion}`;
  document.getElementById("app-version").title =
    `commit ${state.build.commit} · built ${state.build.buildDate}`;
  document.getElementById("world-clock").textContent =
    `DAY ${String(state.day).padStart(2, "0")} · ` +
    `WATCH ${String(state.watch).padStart(2, "0")}/${String(state.watchesPerDay).padStart(2, "0")}`;
  const btn = document.getElementById("btn-spoiler-mask");
  btn.setAttribute("aria-pressed", String(state.spoilerMask));
  btn.textContent = state.spoilerMask ? "SPOILERS: MASKED" : "SPOILERS: OPEN";
}

function renderLists() {
  const rList = document.getElementById("rumour-list");
  rList.replaceChildren(
    ...state.rumours.map((rumour) => {
      const li = document.createElement("li");
      li.className = "rumour-item";

      const text = document.createElement("span");
      text.className = "rumour-text";
      text.textContent = `${hexLabel(rumour.targetQ, rumour.targetR)}: ${rumour.title}`;

      const resolve = document.createElement("button");
      resolve.type = "button";
      resolve.className = "inline-btn";
      resolve.textContent = "RESOLVE";
      resolve.setAttribute("aria-label", `Resolve rumour ${rumour.title}`);
      resolve.addEventListener("click", () => handleResolveRumour(rumour.id));

      li.append(text, resolve);
      return li;
    })
  );

  const cList = document.getElementById("clock-list");
  cList.replaceChildren(
    ...state.clocks.map((clock) => {
      const item = document.createElement("div");
      item.className = "clock-item";

      const name = document.createElement("span");
      name.className = "clock-name";
      name.textContent = clock.name;

      const controls = document.createElement("span");
      controls.className = "clock-controls";

      const dec = document.createElement("button");
      dec.type = "button";
      dec.className = "clock-btn";
      dec.textContent = "-";
      dec.setAttribute("aria-label", `Decrease ${clock.name}`);
      dec.addEventListener("click", () => handleAdjustClock(clock.id, -1));

      const value = document.createElement("span");
      value.className = "clock-value";
      value.textContent = `[${clock.current}/${clock.max}]`;

      const inc = document.createElement("button");
      inc.type = "button";
      inc.className = "clock-btn";
      inc.textContent = "+";
      inc.setAttribute("aria-label", `Increase ${clock.name}`);
      inc.addEventListener("click", () => handleAdjustClock(clock.id, 1));

      controls.append(dec, value, inc);
      item.append(name, controls);
      return item;
    })
  );
}

function renderOracleOptions() {
  const select = document.getElementById("oracle-odds");
  const current = select.value;
  const options = state.oracleTiers.map((tier) => {
    const option = document.createElement("option");
    option.value = tier.name;
    option.textContent = `${tier.label} (${tier.target})`;
    return option;
  });
  select.replaceChildren(...options);
  if (state.oracleTiers.some((tier) => tier.name === current)) {
    select.value = current;
    return;
  }
  const even = state.oracleTiers.find((tier) => tier.name === "even");
  if (even) select.value = even.name;
}

function selectHex(key) {
  state.selectedKey = key;
  if (state.noteDraftKey !== key) {
    state.noteDraftKey = "";
    state.noteDraft = "";
  }
  renderHexGrid();
  renderInspector();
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
    if (h.state === "revealed" && /^#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?$/.test(h.color || "")) {
      poly.style.fill = h.color;
    }
    poly.addEventListener("click", () => selectHex(keyOf(h.q, h.r)));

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

  const key = keyOf(hex.q, hex.r);
  readout.textContent = `SEL: ${hex.label} (${hex.state})`;

  const hidden = state.spoilerMask && hex.state !== "revealed";
  const maskedText = "[MASKED - reveal hex to inspect]";
  const terrain = hidden ? maskedText : hex.terrain || "unknown";
  const landmark = hidden ? maskedText : hex.landmark || "none";
  const encText = !hex.encounter
    ? "none rolled"
    : hidden || (state.spoilerMask && !hex.encounterRevealed)
      ? maskedText
      : hex.encounter;

  const grid = document.createElement("div");
  grid.className = "inspector-grid";
  const rows = [
    ["HEX", hex.label],
    ["STATE", hex.state],
    ["TERRAIN", terrain],
    ["LANDMARK", landmark],
    ["ENCOUNTER", encText],
  ];
  for (const [label, value] of rows) {
    const row = document.createElement("div");
    row.className = "inspector-row";
    const keyEl = document.createElement("span");
    keyEl.className = "inspector-key";
    keyEl.textContent = label;
    const valEl = document.createElement("span");
    valEl.className = "inspector-value";
    valEl.textContent = value;
    row.append(keyEl, valEl);
    grid.append(row);
  }

  const notes = document.createElement("div");
  notes.className = "notes-block";
  const notesLabel = document.createElement("div");
  notesLabel.className = "notes-label";
  notesLabel.textContent = "NOTES (MARKDOWN)";
  const input = document.createElement("textarea");
  input.className = "notes-input";
  input.rows = 4;
  input.spellcheck = false;
  input.placeholder = "Freeform notes for this hex...";
  input.value = state.noteDraftKey === key ? state.noteDraft : hex.notes || "";
  input.addEventListener("input", () => {
    state.noteDraftKey = key;
    state.noteDraft = input.value;
  });
  const actions = document.createElement("div");
  actions.className = "notes-actions";
  const save = document.createElement("button");
  save.type = "button";
  save.textContent = "SAVE NOTE";
  save.addEventListener("click", () => handleSaveNote(hex.q, hex.r, input.value));
  actions.append(save);
  notes.append(notesLabel, input, actions);

  box.replaceChildren(grid, notes);
}

function renderLog() {
  const el = document.getElementById("session-log");
  el.replaceChildren(
    ...state.logs.map((line) => {
      const entry = document.createElement("div");
      entry.className = "log-line";

      const time = document.createElement("span");
      time.className = "log-time";
      time.textContent = `[${line.ts}] `;

      const tag = document.createElement("span");
      tag.className = `log-tag log-tag-${String(line.tag).toLowerCase()}`;
      tag.textContent = `[${line.tag}] `;

      const message = document.createElement("span");
      message.className = "log-message";
      message.textContent = line.message;

      entry.append(time, tag, message);
      return entry;
    })
  );
}

function renderAll() {
  renderTopbar();
  renderLists();
  renderOracleOptions();
  renderHexGrid();
  renderInspector();
  renderLog();
}

function bindEvents() {
  document.getElementById("btn-roll-dice").addEventListener("click", handleRollDice);
  document.getElementById("btn-ask-oracle").addEventListener("click", handleAskOracle);
  document.getElementById("btn-gen-hex").addEventListener("click", handleGenerateHex);
  document.getElementById("btn-watch-check").addEventListener("click", handleWatchCheck);
  document.getElementById("btn-reveal-hex").addEventListener("click", handleRevealHex);
  document.getElementById("btn-move-party").addEventListener("click", handleMoveParty);
  document.getElementById("btn-reset-board").addEventListener("click", handleResetBoard);
  document.getElementById("btn-spoiler-mask").addEventListener("click", handleToggleSpoiler);
  document.getElementById("btn-adopt-cartridge").addEventListener("click", handleAdoptCartridge);
  document.getElementById("btn-new-campaign").addEventListener("click", handleNewCampaign);
  document.getElementById("btn-clear-log").addEventListener("click", handleClearLog);
  document.getElementById("btn-export-log").addEventListener("click", handleExportLog);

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
  const snapshot = await backend().LoadState();
  applySnapshot(snapshot);
}

function init() {
  bindEvents();
  loadStartupInfo().catch((err) => appendLog("ERR", errorMessage(err)));
}

init();
