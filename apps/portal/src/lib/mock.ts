import type { Dataset, Report } from './types'

/** Stand-in data until the engine exists. Deterministic, so screenshots are stable. */

export const datasets: Dataset[] = [
  {
    name: 'invoices',
    label: 'Invoices',
    description: 'Issued invoices with customer detail.',
    fields: [
      { name: 'customer_name', label: 'Customer', type: 'string', role: 'dimension' },
      { name: 'issued_at', label: 'Issued date', type: 'date', role: 'dimension' },
      { name: 'due_at', label: 'Due date', type: 'date', role: 'dimension' },
      { name: 'status', label: 'Status', type: 'enum', role: 'dimension', values: ['Draft', 'Sent', 'Paid', 'Overdue'] },
      { name: 'region', label: 'Region', type: 'enum', role: 'dimension', values: ['North', 'South', 'East', 'West'] },
      { name: 'total', label: 'Amount', type: 'decimal', role: 'measure', format: 'currency' },
      { name: 'days_late', label: 'Days late', type: 'number', role: 'measure' },
    ],
  },
  {
    name: 'shipments',
    label: 'Shipments',
    description: 'Outbound shipments and delivery performance.',
    fields: [
      { name: 'carrier', label: 'Carrier', type: 'string', role: 'dimension' },
      { name: 'shipped_at', label: 'Shipped date', type: 'date', role: 'dimension' },
      { name: 'status', label: 'Status', type: 'enum', role: 'dimension', values: ['In transit', 'Delivered', 'Delayed'] },
      { name: 'weight', label: 'Weight (kg)', type: 'number', role: 'measure' },
      { name: 'cost', label: 'Cost', type: 'decimal', role: 'measure', format: 'currency' },
    ],
  },
]

export const reports: Report[] = [
  {
    name: 'monthly-invoice-statement',
    label: 'Monthly invoice statement',
    folder: 'Finance',
    description: 'Per-customer statement, mailed on the 1st.',
    dataset: 'invoices',
    tiles: [],
    filter: { id: 'root', kind: 'group', join: 'and', children: [] },
    updatedAt: '2026-08-04T09:12:00Z',
    updatedBy: 'Dewi',
    outputs: ['interactive', 'pdf', 'xlsx'],
    scheduled: { cron: '0 6 1 * *', recipients: 812 },
  },
  {
    name: 'overdue-receivables',
    label: 'Overdue receivables',
    folder: 'Finance',
    description: 'Everything past due, by region.',
    dataset: 'invoices',
    tiles: [],
    filter: { id: 'root', kind: 'group', join: 'and', children: [] },
    updatedAt: '2026-08-09T16:40:00Z',
    updatedBy: 'Marek',
    outputs: ['interactive', 'xlsx'],
  },
  {
    name: 'carrier-performance',
    label: 'Carrier performance',
    folder: 'Operations',
    description: 'Delivery times and cost per carrier.',
    dataset: 'shipments',
    tiles: [],
    filter: { id: 'root', kind: 'group', join: 'and', children: [] },
    updatedAt: '2026-07-28T11:05:00Z',
    updatedBy: 'Priya',
    outputs: ['interactive'],
    scheduled: { cron: '0 7 * * 1', recipients: 14 },
  },
  {
    name: 'quarterly-revenue',
    label: 'Quarterly revenue',
    folder: 'Executive',
    description: 'Revenue by region and quarter.',
    dataset: 'invoices',
    tiles: [],
    filter: { id: 'root', kind: 'group', join: 'and', children: [] },
    updatedAt: '2026-08-01T08:00:00Z',
    updatedBy: 'Dewi',
    outputs: ['interactive', 'pdf'],
  },
]
