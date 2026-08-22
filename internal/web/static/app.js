async function fetchJSON(path, opts) {
  const res = await fetch(path, opts);
  if (!res.ok) throw new Error(await res.text());
  return res.json();
}
async function loadSnapshot() {
  const data = await fetchJSON('/api/v1/snapshot');
  const dl = document.getElementById('snapshot-data');
  dl.innerHTML = '';
  for (const [k, v] of Object.entries({Chamber:data.ID,Pressure:data.Pressure,Phase:data.Phase,GaugeOK:data.GaugeOK})) {
    const dt = document.createElement('dt'); dt.textContent = k;
    const dd = document.createElement('dd'); dd.textContent = String(v);
    dl.append(dt, dd);
  }
}
document.getElementById('refresh-btn').onclick = () => loadSnapshot().catch(console.error);
document.getElementById('regen-form').onsubmit = async (ev) => {
  ev.preventDefault();
  const body = Object.fromEntries(new FormData(ev.target).entries());
  const status = document.getElementById('regen-status');
  try {
    await fetchJSON('/api/v1/regen', {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body)});
    status.textContent = 'accepted';
  } catch (e) { status.textContent = e.message; }
};
loadSnapshot().catch(console.error);
