/*
 * The screens for scripts/live-screens.sh: each one a loop that does what the
 * embed element does when left open. Prints what reached the database and what
 * cronosd cost while they ran. No thresholds: these are the numbers.
 */
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

const API = process.env.API
const PID = process.env.PID
const RUN = Number(process.env.SECONDS_RUN) * 1000
const screens = readFileSync(process.env.TOKENS, 'utf8').trim().split('\n')
  .map((l) => { const [customer, token] = l.split(' '); return { customer, token } })

const psql = (sql) => execFileSync('psql', ['-Atq', process.env.PGDSN, '-c', sql]).toString().trim()
/** Statements cronosd has sent that read the invoices table, so far. */
const reads = () => Number(psql(`SELECT coalesce(sum(calls), 0) FROM pg_stat_statements
  WHERE dbid = (SELECT oid FROM pg_database WHERE datname = current_database())
    AND query ILIKE '%FROM invoices%' AND query NOT ILIKE 'UPDATE%'`))
/** cronosd's CPU seconds so far and its resident memory now, from /proc. */
const proc = () => {
  const stat = readFileSync(`/proc/${PID}/stat`, 'utf8').split(') ')[1].split(' ')
  const rss = /VmRSS:\s+(\d+)/.exec(readFileSync(`/proc/${PID}/status`, 'utf8'))[1]
  return { cpu: (Number(stat[11]) + Number(stat[12])) / 100, rssMB: Number(rss) / 1024 }
}
const heapMB = async () => {
  const text = await (await fetch(`${API}/v1/metrics`)).text()
  return Number(/^cronos_heap_bytes (\S+)/m.exec(text)?.[1] ?? NaN) / 1048576
}

const counts = { full: 0, unchanged: 0, failed: 0 }
let peakRss = 0
const seen = new Map() // screen -> the stat it shows
let changedAt = 0
const caughtUp = new Map()

async function screen(i, s, until) {
  let tag = null
  let every = 30
  while (Date.now() < until) {
    try {
      const res = await fetch(`${API}/v1/embed/reports/billing-summary`, {
        method: 'POST',
        headers: { authorization: `Bearer ${s.token}`, 'content-type': 'application/json',
          ...(tag ? { 'if-none-match': tag } : {}) },
        body: JSON.stringify({ filters: {} }),
      })
      if (res.status === 304) counts.unchanged++
      else if (res.ok) {
        counts.full++
        tag = res.headers.get('etag')
        const view = await res.json()
        every = view.live ?? every
        seen.set(i, view.blocks[0].value)
        if (changedAt && s.customer === 'c-1' && !caughtUp.has(i) && seen.get(i) !== before.get(i)) {
          caughtUp.set(i, Date.now() - changedAt)
        }
      } else { counts.failed++; await res.text() }
    } catch { counts.failed++ }
    await new Promise((r) => setTimeout(r, every * 1000 * (0.9 + Math.random() * 0.2)))
  }
}

const r0 = reads()
const base = await (await fetch(`${API}/v1/embed/reports/billing-summary`, {
  method: 'POST', body: '{"filters":{}}',
  headers: { authorization: `Bearer ${process.env.BASELINE_TOKEN}`, 'content-type': 'application/json' },
})).text()
if (!base.includes('blocks')) throw new Error(`the baseline render failed: ${base.slice(0, 200)}`)
const perRender = reads() - r0

const idle = { ...proc(), heap: await heapMB() }
const reads0 = reads()
const start = Date.now()
const until = start + RUN
// Screens are switched on over the first few seconds, as a room's would be.
const loops = screens.map((s, i) => new Promise((r) => setTimeout(r, Math.random() * 3000))
  .then(() => screen(i, s, until)))
const sampler = setInterval(() => { peakRss = Math.max(peakRss, proc().rssMB) }, 500)

// Halfway through, an invoice for c-1 is issued.
const before = new Map()
await new Promise((r) => setTimeout(r, RUN / 2))
for (const [i, v] of seen) before.set(i, v)
psql(`UPDATE invoices SET total = total + 1000000 WHERE id = (SELECT id FROM invoices WHERE customer_id = 'c-1' LIMIT 1)`)
changedAt = Date.now()

await Promise.all(loops)
clearInterval(sampler)
const done = { ...proc(), heap: await heapMB() }
const queries = reads() - reads0
const asks = counts.full + counts.unchanged + counts.failed

const c1 = screens.filter((s) => s.customer === 'c-1').length
const lags = [...caughtUp.values()].sort((a, b) => a - b)
const row = (k, v) => console.log('  ' + k.padEnd(40) + v)
console.log(`\n--- ${screens.length} screens over ${new Set(screens.map((s) => s.customer)).size} row scopes, ${RUN / 1000}s ---`)
row('checks made by screens', asks)
row('  answered in full', counts.full)
row('  answered "unchanged" (304)', counts.unchanged)
row('  failed', counts.failed)
row('statements reading invoices', queries)
row('statements per check', (queries / asks).toFixed(3))
row('one render, unshared, costs', `${perRender} statements`)
row('without sharing, would have been', asks * perRender)
row('cronosd CPU used', `${(done.cpu - idle.cpu).toFixed(2)}s over ${RUN / 1000}s (${((done.cpu - idle.cpu) / (RUN / 1000) * 100).toFixed(1)}% of one core)`)
row('cronosd memory, idle → peak (RSS)', `${idle.rssMB.toFixed(0)} MB → ${peakRss.toFixed(0)} MB`)
row('Go heap, idle → end', `${idle.heap.toFixed(1)} MB → ${done.heap.toFixed(1)} MB`)
row('c-1 screens that saw the change', `${lags.length} of ${c1}`)
if (lags.length) row('  time to appear, fastest / slowest', `${(lags[0] / 1000).toFixed(1)}s / ${(lags.at(-1) / 1000).toFixed(1)}s`)
