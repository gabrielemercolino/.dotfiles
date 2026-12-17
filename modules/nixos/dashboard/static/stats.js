const LOGIN = '/admin/login?next=/stats';
let redirecting = false;

async function adminJson(path) {
  const response = await fetch(path, {
    signal: AbortSignal.timeout(8000),
    redirect: 'manual'
  });
  if (response.status === 401 || response.type === 'opaqueredirect') {
    if (!redirecting) {
      redirecting = true;
      window.location.assign(LOGIN);
    }
    return null;
  }
  if (!response.ok) throw new Error(String(response.status));
  return response.json();
}

// Schedule the next poll after completion so a slow request cannot overwrite a newer one.
async function poll(update, delay) {
  try {
    await update();
  } finally {
    setTimeout(() => poll(update, delay), delay);
  }
}

const number = new Intl.NumberFormat('it-IT', {maximumFractionDigits: 1});
const bytes = new Intl.NumberFormat('it-IT', {maximumFractionDigits: 1});
function formatBytes(value) {
  if (value == null) return '—';
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
  let size = value;
  let unit = 0;
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024;
    unit++;
  }
  return bytes.format(size) + ' ' + units[unit];
}

const updated = document.querySelector('#updated');
function markUpdated() {
  updated.textContent = new Date().toLocaleTimeString('it-IT');
}

function stateClass(state) {
  if (state === 'ONLINE') return 'ok';
  if (state === 'OFFLINE' || state === 'DEGRADED') return 'warn';
  return 'bad';
}

const poolState = document.querySelector('#pool-state');
const poolCap = document.querySelector('#pool-cap');
const poolProgress = document.querySelector('#pool-progress');
const poolScan = document.querySelector('#pool-scan');
const poolErrors = document.querySelector('#pool-errors');
const vdevRows = document.querySelector('#vdev-rows');
let poolSize = null;

function cell(text, className) {
  const td = document.createElement('td');
  td.textContent = text;
  if (className) td.className = className;
  return td;
}

async function refreshPool() {
  let data;
  try {
    data = await adminJson('/admin/api/zfs/pool');
  } catch {
    poolErrors.textContent = 'Stato ZFS non disponibile';
    poolErrors.classList.add('bad');
    return;
  }
  if (!data) return;
  poolSize = data.size;
  poolState.textContent = data.state;
  poolState.className = 'state ' + stateClass(data.state);
  poolCap.textContent = data.cap + '%';
  poolProgress.value = data.cap;
  document.querySelector('#pool-alloc').textContent = formatBytes(data.alloc);
  document.querySelector('#pool-free').textContent = formatBytes(data.free);
  document.querySelector('#pool-frag').textContent = data.frag + '%';
  document.querySelector('#pool-dedup').textContent = data.dedup + 'x';
  if (data.scan) {
    poolScan.textContent = data.scan;
    poolScan.hidden = false;
  } else {
    poolScan.hidden = true;
  }
  poolErrors.textContent = data.errors || '—';
  poolErrors.classList.toggle('bad', Boolean(data.errors) && !/no known data errors/i.test(data.errors));
  vdevRows.replaceChildren();
  for (const vdev of data.vdevs) {
    const row = document.createElement('tr');
    const name = cell(vdev.name, 'depth-' + Math.min(vdev.depth, 3));
    const state = document.createElement('td');
    const badge = document.createElement('span');
    badge.textContent = vdev.state;
    badge.className = 'badge ' + stateClass(vdev.state);
    state.append(badge);
    row.append(
      name,
      state,
      cell(vdev.read, 'num'),
      cell(vdev.write, 'num'),
      cell(vdev.cksum, 'num')
    );
    vdevRows.append(row);
  }
  await refreshDatasets();
  markUpdated();
}

const datasetBar = document.querySelector('#dataset-bar');
const datasetLegend = document.querySelector('#dataset-legend');
const datasetTip = document.querySelector('#dataset-tip');
const datasetSummary = document.querySelector('#dataset-summary');
const datasetPanel = datasetBar.closest('fieldset');

function showTip(target, name, detail) {
  const strong = document.createElement('strong');
  strong.textContent = name;
  const span = document.createElement('span');
  span.textContent = detail;
  datasetTip.replaceChildren(strong, span);
  datasetTip.hidden = false;
  const panel = datasetPanel.getBoundingClientRect();
  const rect = target.getBoundingClientRect();
  const half = datasetTip.offsetWidth / 2;
  const min = half + 4;
  const max = Math.max(min, panel.width - half - 4);
  datasetTip.style.left = Math.min(Math.max(rect.left + rect.width / 2 - panel.left, min), max) + 'px';
  datasetTip.style.top = rect.top - panel.top - 6 + 'px';
}

function hideTip() {
  datasetTip.hidden = true;
}

async function refreshDatasets() {
  let data;
  try {
    data = await adminJson('/admin/api/zfs/datasets');
  } catch {
    return;
  }
  if (!data) return;
  const totalOwned = data.reduce((sum, dataset) => sum + dataset.owned, 0);
  const base = poolSize || totalOwned || 1;
  datasetSummary.textContent =
    'Usato dai dataset: ' + formatBytes(totalOwned) +
    ' (' + number.format(totalOwned / base * 100) + '% del pool)';
  datasetBar.replaceChildren();
  datasetLegend.replaceChildren();
  hideTip();
  data.forEach((dataset, index) => {
    const color = 'seg-' + (index % 8);
    const percent = dataset.owned / base * 100;
    const detail = formatBytes(dataset.owned) + ' · ' + number.format(percent) + '% del pool';
    const segment = document.createElement('span');
    segment.className = 'segment ' + color;
    segment.tabIndex = 0;
    segment.style.flexGrow = String(dataset.owned);
    segment.setAttribute('aria-label', dataset.name + ': ' + detail);
    segment.addEventListener('pointerenter', () => showTip(segment, dataset.name, detail));
    segment.addEventListener('pointerleave', hideTip);
    segment.addEventListener('focus', () => showTip(segment, dataset.name, detail));
    segment.addEventListener('blur', hideTip);
    datasetBar.append(segment);
    const item = document.createElement('li');
    const chip = document.createElement('span');
    chip.className = 'chip ' + color;
    const name = document.createElement('span');
    name.className = 'name';
    name.textContent = dataset.name;
    const used = document.createElement('span');
    used.className = 'num';
    used.textContent = formatBytes(dataset.owned);
    const pct = document.createElement('span');
    pct.className = 'num';
    pct.textContent = number.format(percent) + '%';
    item.append(chip, name, used, pct);
    item.addEventListener('pointerenter', () => segment.classList.add('active'));
    item.addEventListener('pointerleave', () => segment.classList.remove('active'));
    datasetLegend.append(item);
  });
  markUpdated();
}

async function refreshArc() {
  let data;
  try {
    data = await adminJson('/admin/api/zfs/arc');
  } catch {
    return;
  }
  if (!data) return;
  document.querySelector('#arc-ratio').textContent =
    data.hit_ratio == null ? '—' : number.format(data.hit_ratio) + '%';
  document.querySelector('#arc-size').textContent = formatBytes(data.size);
  document.querySelector('#arc-max').textContent = formatBytes(data.max);
  document.querySelector('#arc-hits').textContent = number.format(data.hits);
  document.querySelector('#arc-misses').textContent = number.format(data.misses);
  const bar = document.querySelector('#arc-progress');
  bar.max = data.max || 1;
  bar.value = data.size || 0;
  markUpdated();
}

poll(refreshPool, 30000);
poll(refreshArc, 10000);
