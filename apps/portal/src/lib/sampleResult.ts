/*
 * The sample report's result: what the one report with a drawn layout shows
 * in sample mode.
 *
 * Apart from lib/mock, which the reports list imports and so the first screen
 * carries. These four thousand rows are only ever read by a report page, and
 * as part of the first screen they were both bytes and the work of generating
 * them on every load, before anybody had opened a report.
 */

export const STATUSES = ['Paid', 'Sent', 'Overdue'] as const

/* Keyed `label` rather than `month`, like every other chart datum. The key
   used to be the reason the axis formatted itself as a date — see ColumnChart. */
export const billedByMonth = [
  { label: '2026-02-01', Paid: 284_000, Sent: 61_000, Overdue: 18_400 },
  { label: '2026-03-01', Paid: 312_500, Sent: 74_200, Overdue: 22_100 },
  { label: '2026-04-01', Paid: 298_100, Sent: 68_900, Overdue: 31_800 },
  { label: '2026-05-01', Paid: 341_700, Sent: 82_400, Overdue: 27_600 },
  { label: '2026-06-01', Paid: 366_200, Sent: 79_100, Overdue: 34_900 },
  { label: '2026-07-01', Paid: 388_400, Sent: 91_300, Overdue: 41_200 },
]

export const outstandingTrend = [4.9, 5.2, 4.7, 5.4, 5.1, 5.6]
export const overdueCountTrend = [512, 486, 531, 498, 477, 463]

export const collectionsTrend = [
  { month: '2026-02-01', value: 92.1 },
  { month: '2026-03-01', value: 93.4 },
  { month: '2026-04-01', value: 90.8 },
  { month: '2026-05-01', value: 94.2 },
  { month: '2026-06-01', value: 93.1 },
  { month: '2026-07-01', value: 95.6 },
]

const CUSTOMERS = [
  'Alpine Freight', 'Bergen Logistics', 'Cobalt Manufacturing', 'Delta Foods',
  'Eastward Trading', 'Fjord Systems', 'Granite Supply', 'Harbour Retail',
  'Ivory Chemical', 'Junction Rail', 'Keystone Paper', 'Lumen Energy',
]

export interface InvoiceRow {
  id: string
  customer_name: string
  issued_at: string
  due_at: string
  status: string
  region: string
  total: number
  days_late: number
}

/* Deterministic pseudo-random, so screenshots are stable but the data does not
   fall into visible cycles — a status column that repeats every fourth row
   makes a demo look like a demo. */
function rand(seed: number): number {
  const x = Math.sin(seed * 12.9898) * 43758.5453
  return x - Math.floor(x)
}

/** 4,000 rows — enough that virtualisation is doing real work. */
export const invoiceRows: InvoiceRow[] = Array.from({ length: 4000 }, (_, i) => {
  const r = rand(i + 1)
  const status = r < 0.62 ? 'Paid' : r < 0.82 ? 'Sent' : r < 0.94 ? 'Overdue' : 'Draft'
  const issued = new Date(2026, 1, 1)
  issued.setDate(issued.getDate() + Math.floor(rand(i + 500) * 180))
  const due = new Date(issued)
  due.setDate(due.getDate() + 30)
  return {
    id: `INV-${10_000 + i}`,
    customer_name: CUSTOMERS[Math.floor(rand(i + 900) * CUSTOMERS.length)]!,
    issued_at: issued.toISOString(),
    due_at: due.toISOString(),
    status,
    region: ['North', 'South', 'East', 'West'][Math.floor(rand(i + 1300) * 4)]!,
    total: Math.round(400 + rand(i + 1700) * 24_000),
    days_late: status === 'Overdue' ? 1 + Math.floor(rand(i + 2100) * 90) : 0,
  }
})
