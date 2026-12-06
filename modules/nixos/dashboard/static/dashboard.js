const notice = document.querySelector('#notice');
let clearNotice;
function announce(message) {
  notice.textContent = message;
  clearTimeout(clearNotice);
  clearNotice = setTimeout(() => { notice.textContent = ''; }, 4500);
}

async function json(path) {
  const response = await fetch(path, {signal: AbortSignal.timeout(6000)});
  if (!response.ok) throw new Error(String(response.status));
  return response.json();
}

async function adminCommand(path) {
  const result = await fetch(path, {
    method: 'POST',
    headers: {'X-Requested-With': 'XMLHttpRequest'},
    redirect: 'manual',
    signal: AbortSignal.timeout(8000)
  });
  if (result.status === 401 || result.type === 'opaqueredirect') {
    window.location.assign('/admin/login');
    return false;
  }
  if (!result.ok) throw new Error(String(result.status));
  return true;
}

const reboot = document.querySelector('#reboot');
reboot.addEventListener('click', async () => {
  if (!confirm("Riavviare l’intero home server? Tutti i servizi e le connessioni attive saranno interrotti.")) return;
  reboot.disabled = true;
  try {
    if (await adminCommand('/admin/api/system/reboot')) {
      announce('Riavvio richiesto.');
    }
  } catch {
    announce('Richiesta di riavvio non riuscita.');
  } finally {
    reboot.disabled = false;
  }
});

// Schedule the next poll after completion so a slow request cannot overwrite a newer one.
async function poll(update, delay) {
  try {
    await update();
  } finally {
    setTimeout(() => poll(update, delay), delay);
  }
}

const states = {
  active: 'Online', inactive: 'Spento', failed: 'Errore',
  activating: 'In avvio…', deactivating: 'In arresto…', unknown: 'Non disponibile'
};
for (const card of document.querySelectorAll('[data-widget="minecraft"]')) {
  const label = card.querySelector('.mc-state');
  const power = card.querySelector('.power');
  const copy = card.querySelector('.copy');
  let action;
  let revision = 0;
  let pending = false;
  async function refresh() {
    if (pending) return;
    const current = revision;
    let data;
    try {
      data = await json('/api/minecraft');
    } catch {
      data = {state: 'unknown'};
    }
    if (revision !== current) return;
    const state = data.state;
    label.textContent = states[state] || states.unknown;
    if (state === 'active' && data.players != null) label.textContent += ' · ' + data.players + ' online';
    action = state === 'active' ? 'stop' : 'start';
    power.textContent = action === 'stop' ? '■ Arresta' : '▶ Avvia';
    power.disabled = !['active', 'inactive', 'failed'].includes(state);
  }
  power.addEventListener('click', async () => {
    if (action === 'stop' && !confirm('Arrestare Minecraft? I giocatori connessi verranno disconnessi.')) return;
    revision++;
    pending = true;
    power.disabled = true;
    label.textContent = action === 'stop' ? states.deactivating : states.activating;
    try {
      await adminCommand('/admin/api/minecraft/' + action);
    } catch {
      announce('Comando non riuscito. Controlla lo stato del server e la sessione Access.');
    } finally {
      pending = false;
      await refresh();
    }
  });
  copy.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(copy.dataset.address);
      announce('Indirizzo copiato');
    } catch {
      announce('Indirizzo Minecraft: ' + copy.dataset.address);
    }
  });
  poll(refresh, 4000);
}

const jellyfin = document.querySelectorAll('[data-widget="jellyfin"] .detail');
if (jellyfin.length) poll(async () => {
  let detail = 'Riproduzione non disponibile';
  try { detail = (await json('/api/jellyfin')).detail; } catch {}
  for (const element of jellyfin) element.textContent = detail;
}, 15000);

const summaries = document.querySelectorAll('[data-detail]');
if (summaries.length) poll(async () => {
  let details = {};
  try { details = await json('/api/details'); } catch {}
  for (const card of summaries) {
    card.querySelector('.detail').textContent = details[card.dataset.detail] || 'Stato non disponibile';
  }
}, 30000);

const number = new Intl.NumberFormat('it-IT', {maximumFractionDigits: 1});
poll(async () => {
  let metrics = {};
  try {
    const data = await json('/api/system');
    const format = (value, unit) => value == null ? '—' : number.format(value) + unit;
    metrics = {
      cpu: format(data.cpu, '%'), ram: format(data.ram, ' GiB'),
      temperature: format(data.temperature, ' °C'),
      '/': format(data.disks['/'], '%'), '/tank': format(data.disks['/tank'], '%'),
      uptime: Math.floor(data.uptime / 86400) + 'g ' + Math.floor(data.uptime % 86400 / 3600) + 'h'
    };
  } catch {}
  for (const element of document.querySelectorAll('[data-metric]')) {
    element.textContent = metrics[element.dataset.metric] ?? '—';
  }
}, 10000);
