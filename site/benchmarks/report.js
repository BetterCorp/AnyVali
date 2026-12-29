// Keep the full table readable without JavaScript. Scale bars within each SDK.
const links = [...document.querySelectorAll(".contents a")];
function markSection() {
  const active = links.filter((link) =>
    document.getElementById(link.hash.slice(1)).getBoundingClientRect().top <= 130
  ).pop();
  for (const link of links) {
    if (link === active) link.setAttribute("aria-current", "location");
    else link.removeAttribute("aria-current");
  }
}
window.addEventListener("scroll", markSection, { passive: true });
markSection();

const comparisons = new Map();
for (const table of document.querySelectorAll(".report table")) {
  const region = document.createElement("div");
  region.className = "range";
  region.tabIndex = 0;
  region.setAttribute("role", "region");
  const heading = [...document.querySelectorAll("article h2, article h3")]
    .filter((h) => h.compareDocumentPosition(table) & Node.DOCUMENT_POSITION_FOLLOWING).pop();
  region.setAttribute("aria-label", heading.textContent + " results");
  table.before(region);
  region.append(table);

  const headers = [...table.tHead.rows[0].cells];
  if (headers[0].textContent !== "Validator") continue;
  const rows = [...table.tBodies[0].rows];
  comparisons.set(heading.id, { heading, rows });
  const buttons = [];
  function select(index) {
    const values = rows.map((row) => Number(row.cells[index].textContent));
    const max = Math.max(...values);
    for (const button of buttons)
      button.setAttribute("aria-pressed", String(button.parentElement.cellIndex === index));
    rows.forEach((row, i) => {
      for (const cell of row.cells) cell.classList.toggle("measure", cell.cellIndex === index);
      row.cells[index].style.setProperty("--share", (100 * values[i] / max) + "%");
    });
  }
  for (const cell of headers.slice(2)) {
    const button = document.createElement("button");
    button.textContent = cell.textContent;
    button.addEventListener("click", () => select(cell.cellIndex));
    cell.replaceChildren(button);
    buttons.push(button);
  }
  select(headers.findIndex((column) => column.textContent === "Mixed A"));
}

// The explorer reads the published cells, keeping the accessible tables as
// the source for every number. Each chart has its own zero-based time scale.
const panel = document.querySelector("#explorer").content.firstElementChild.cloneNode(true);
const language = panel.querySelector("#language");
const traffic = panel.querySelector("#traffic");
const run = panel.querySelector("#run");
for (const [id, { heading }] of comparisons) {
  language.add(new Option(heading.textContent, id));
}
language.value = "rust";

function showComparison() {
  const { rows, heading } = comparisons.get(language.value);
  const metric = traffic.value + " " + run.value;
  const index = [...rows[0].closest("table").tHead.rows[0].cells]
    .findIndex((cell) => cell.textContent === metric);
  const times = rows.map((row) => Number(row.cells[index].textContent));
  const maximum = Math.max(...times);
  panel.querySelector(".bars").replaceChildren(...rows.map((row, i) => {
    const line = document.createElement("div");
    const label = document.createElement("span");
    label.textContent = row.cells[0].textContent;
    const method = document.createElement("small");
    method.textContent = row.cells[1].textContent;
    label.append(method);
    const bar = document.createElement("span");
    bar.className = "bar";
    bar.style.width = (100 * times[i] / maximum) + "%";
    const value = document.createElement("strong");
    value.textContent = times[i].toFixed(1);
    line.append(label, bar, value);
    return line;
  }));
  panel.querySelector(".detail").href = "#" + heading.id;
}
panel.addEventListener("change", showComparison);
showComparison();
document.querySelector("article h1 + p").after(panel);
