import { useEffect, useState, type ReactNode } from 'react'
import { blockInput, report, tileOf, withCarry, type Loaded, type ReportInput } from '../lib/definitions'
import { usePublish } from '../lib/usePublish'
import { PublishError } from '../components/form/PublishError'
import { UnmodelledWarning } from '../components/form/UnmodelledWarning'
import { useForm, useStore } from '@tanstack/react-form'
import { Button, SegmentedControl, Select, Textarea, TextInput } from '@mantine/core'
import { Field, fieldError } from '../components/form/Field'
import { IdentifierField } from '../components/form/IdentifierField'
import { PALETTE } from '../components/builder/BlockPalette'
import { BuildPanel, type BuildTab } from '../components/builder/BuildPanel'
import { record, redo, start, undo, type History } from '../lib/history'
import { forField } from '../lib/suggest'
import { FiltersEditor } from '../components/builder/FiltersEditor'
import { LayoutCanvas } from '../components/builder/LayoutCanvas'
import { CanvasFilters } from '../components/builder/CanvasFilters'
import { ReportFrame, type Device } from '../components/builder/ReportFrame'
import { useMeasure } from '../lib/useMeasure'
import { StartPanel } from '../components/builder/StartPanel'
import { BlockInspector } from '../components/builder/BlockInspector'
import { paperOf } from '../lib/paper'
import { ReportPreview, type PreviewMedium } from '../components/builder/ReportPreview'
import { BlockHeader } from '../components/builder/BlockHeader'
import { build, convert } from '../lib/blocks'
import { OutputPicker } from './OutputPicker'
import { useDatasets } from '../lib/useDatasets'
import { useCatalog } from '../lib/useCatalog'
import type { Dataset, ReportFilter, Tile, TileKind } from '../lib/types'
import type { Template } from '../lib/templates'
import { required, slug, toSlug } from '../lib/validators'
import { useFocusMode } from '../lib/useSidebar'

interface Props {
  onDone: () => void
  onCancel: () => void
  /** The definition's History button, placed beside Cancel. */
  versions?: ReactNode
  /** An existing report to edit. Absent means a new one. */
  initial?: Loaded<ReportInput>
}

let seq = 0
const nextId = () => `b${++seq}`

/* Taken from the palette rather than written out again: the palette is the
   list of things a canvas can hold, and a second copy of it is a copy that
   goes stale the first time somebody adds an entry to only one. */
const KINDS = new Set<string>(PALETTE.map((p) => p.kind))

/**
 * A loaded report's blocks, as tiles the canvas can draw.
 *
 * Span is not in the file format — layout is the renderer's business, and a
 * report that pinned column counts would render badly in every width it was
 * not authored at. So a reopened block takes the span its kind is created
 * with, the same as a new one.
 */
function tiles(blocks: ReportInput['blocks']): Tile[] {
  return blocks.map((b) => {
    const kind = (KINDS.has(b.kind) ? b.kind : 'bar') as TileKind
    return { ...tileOf(b), id: nextId(), kind }
  })
}

/**
 * The report editor: palette, canvas, inspector.
 *
 * The canvas takes the whole viewport below the toolbar because it is the work.
 * Two moves bought that space. Block configuration left the block and moved to
 * the inspector, so a card is now exactly as tall as the thing it previews —
 * which is the only way a twelve-column layout can be judged. And the report's
 * own settings share that one inspector rather than occupying a permanent rail:
 * with nothing selected the panel is the report, with a block selected it is
 * the block. One panel, never two, and the canvas keeps the rest.
 */
export function ReportForm({ onDone, onCancel, initial, versions }: Props) {
  const stored = initial?.input
  /* Once someone edits the API name, typing in Name must stop
     overwriting it — silently discarding a deliberate edit. */
  const [slugEdited, setSlugEdited] = useState(false)
  /* Collapse the app rail while the editor is open — the canvas needs the
     184px more than the navigation does. The preference itself is untouched. */
  useFocusMode()

  /* The project's own datasets, not a fixture. See useDatasets — the builder
     read two invented ones for as long as the portal talked to nothing. */
  const { datasets } = useDatasets()
  /* Asking for a chart in words, where the server has a model to ask. */
  const catalog = useCatalog()

  /* The blocks, with every change kept so it can be taken back. A change is
     recorded under a tag — the block and the setting — so a burst of typing
     in one field is one step back rather than one a letter. */
  const [history, setHistory] = useState<History<Tile[]>>(() => start(tiles(stored?.blocks ?? [])))
  const blocks = history.present
  const setBlocks = (next: Tile[] | ((bs: Tile[]) => Tile[]), tag = '') =>
    setHistory((h) => record(h, typeof next === 'function' ? next(h.present) : next, tag))
  const [buildTab, setBuildTab] = useState<BuildTab>('add')
  /* Chose to start with nothing, so the canvas shows instead of the layouts. */
  const [blank, setBlank] = useState(() => (stored?.blocks.length ?? 0) > 0)
  /* Seeded from the stored report. These were neither written nor read before,
     so a reopened report showed none of its own filters — and a save relied on
     the carry-over to keep them, which meant they could be read but never
     changed. */
  const [filters, setFilters] = useState<ReportFilter[]>(() => stored?.filters ?? [])
  /* What the report comes out in. Read from the stored profiles, so a report
     that already prints opens with PDF ticked, and written on save. */
  const [outputs, setOutputs] = useState<string[]>(() =>
    stored?.outputs?.length ? stored.outputs : ['interactive'])
  const [selectedId, setSelectedId] = useState<string | null>(null)
  /* Building or previewing. The draft stays in this form either way, so
     switching back and forth loses nothing. */
  const [previewing, setPreviewing] = useState(false)
  /* The reader the canvas and the preview are drawn for. */
  const [device, setDevice] = useState<Device>('desktop')
  /* The editor's width, which is the preview's: the canvas lays the report out
     at it, less the frame's border, and draws it to fit. */
  const [editor, editorWidth] = useMeasure<HTMLDivElement>()
  const [medium, setMedium] = useState<PreviewMedium>('screen')
  /* Which half of a block's settings is showing. Kept across selections, so
     somebody restyling several blocks stays on Look. */
  const [part, setPart] = useState<'data' | 'look'>('data')

  const { publish, error: publishError, busy } = usePublish()

  const form = useForm({
    defaultValues: {
      name: stored?.name ?? '', slug: stored?.slug ?? '',
      description: stored?.description ?? '', folder: stored?.folder ?? 'Finance',
      dataset: stored?.dataset ?? '',
    },
    onSubmit: async ({ value }) => {
      const saved = await publish(withCarry(report(inputOf(value)), initial), initial?.version)
      if (saved) onDone()
    },
  })

  /* The report as the form holds it. One construction for the save and the
     preview, so what is previewed is what would be published. */
  function inputOf(value: typeof form.state.values): ReportInput {
    return {
      name: value.name, slug: value.slug, description: value.description,
      folder: value.folder, dataset: value.dataset, output: stored?.output,
      profiles: stored?.profiles, outputs,
      sheetColumns: fields.filter((f) => !f.hidden).map((f) => f.name),
      // The builder's own vocabulary, translated in one place — see
      // definitions.ts. A block that is a "bar" here is a chart there.
      filters,
      blocks: blocks.map(blockInput),
    }
  }

  /* Subscribe, do not read. `form.state` is a snapshot: reading it in the
     render body does not re-render when a field changes, so the canvas would
     never notice a dataset had been chosen. */
  const values = useStore(form.store, (s) => s.values)
  const dataset = datasets.find((d) => d.name === values.dataset)
  const fields = dataset?.fields ?? []
  const selected = blocks.find((b) => b.id === selectedId) ?? null

  /* A block reads its own dataset if it has one, otherwise the report's. */
  const datasetFor = (b: Tile): Dataset =>
    datasets.find((d) => d.name === b.dataset) ?? dataset!
  const ready = values.name.trim() !== '' && !!dataset && blocks.length > 0
  /* Leaving preview when the draft stops being one: a canvas emptied, or a
     dataset unpicked, has nothing to draw. */
  const showing = previewing && ready

  /* A suggestion arrives with its fields already chosen, laid over the
     kind's own defaults below. */
  function add(kind: TileKind, chosen?: Partial<Tile>) {
    const preset = PALETTE.find((p) => p.kind === kind)!
    const block: Tile = { id: nextId(), ...build(kind, preset.label, fields), ...chosen }
    setBlocks((bs) => [...bs, block])
    setBlank(true)   // past the start: deleting every block leaves the canvas, not the layouts
    setSelectedId(block.id)   // new blocks open their settings, so nothing is a mystery
    setPart('data')
  }

  /* A block made another kind, in place: same position, same id, so the
     canvas keeps it selected and the author sees the new drawing at once. */
  function reshape(kind: TileKind) {
    if (!selected) return
    const label = PALETTE.find((p) => p.kind === kind)!.label
    setBlocks((bs) => bs.map((b) => (b.id === selected.id
      ? convert(b, kind, label, datasetFor(b).fields) : b)))
  }

  /* Every dataset the report actually reads, default first. A filter binds a
     field per dataset, so the editor needs the set rather than just the one
     the toolbar names. */
  const reads = (): Dataset[] => {
    const names = [values.dataset, ...blocks.map((b) => b.dataset ?? '')]
    const seen = new Set<string>()
    const out: Dataset[] = []
    for (const name of names) {
      if (!name || seen.has(name)) continue
      seen.add(name)
      const d = datasets.find((x) => x.name === name)
      if (d) out.push(d)
    }
    return out
  }

  const patch = (p: Partial<Tile>) =>
    setBlocks((bs) => bs.map((b) => (b.id === selectedId ? { ...b, ...p } : b)),
      `${selectedId}:${Object.keys(p).join(',')}`)

  /* ⌘Z and ⇧⌘Z (Ctrl on the rest), except in a text box, which has its own. */
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (!(e.metaKey || e.ctrlKey) || e.key.toLowerCase() !== 'z') return
      const el = document.activeElement
      if (el instanceof HTMLElement && (el.isContentEditable || ['INPUT', 'TEXTAREA'].includes(el.tagName))) return
      e.preventDefault()
      setHistory((h) => (e.shiftKey ? redo(h) : undo(h)))
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  /* The end-of-canvas button opens the way in: the Add tab, its search. */
  function addHere() {
    setBuildTab('add')
    requestAnimationFrame(() => document.querySelector<HTMLInputElement>('[aria-label="Find a block"]')?.focus())
  }

  function dropField(name: string) {
    const f = fields.find((x) => x.name === name)
    if (!f) return
    const s = forField(f, fields)
    add(s.kind, s.seed)
  }

  function applyTemplate(t: Template) {
    if (!dataset) return
    const built: Tile[] = []
    for (const b of t.build(dataset)) built.push(Object.assign({ id: nextId() }, b))
    setBlocks(built)
    setBlank(true)
    setOutputs(t.outputs)
    setSelectedId(null)
  }

  return (
    <form onSubmit={(e) => { e.preventDefault(); e.stopPropagation(); form.handleSubmit() }}
      className="flex h-[calc(100vh-7rem)] flex-col gap-3">

      {/* -- Toolbar -------------------------------------------------------- */}
      <div className="flex flex-wrap items-center gap-3 rounded-lg border border-line
                      bg-surface px-4 py-2.5 shadow-card">
        <form.Field name="name" validators={{ onBlur: ({ value }) => required('A name')(value) }}>
          {(f) => (
            <TextInput variant="unstyled" size="md" aria-label="Report name"
              placeholder="Untitled report" value={f.state.value} onBlur={f.handleBlur}
              classNames={{ input: 'font-semibold text-lead' }} className="min-w-[220px]"
              onChange={(e) => {
                f.handleChange(e.currentTarget.value)
                if (!slugEdited) form.setFieldValue('slug', toSlug(e.currentTarget.value))
              }} />
          )}
        </form.Field>

        <form.Field name="dataset">
          {(f) => (
            <Select data={datasets.map((d) => ({ value: d.name, label: d.label }))}
              value={f.state.value || null} allowDeselect={false} w={200} size="sm"
              placeholder="Choose a dataset" aria-label="Dataset"
              onChange={(v) => f.handleChange(v ?? '')} />
          )}
        </form.Field>

        {dataset && (
          <span className="text-small text-ink-muted">
            {fields.filter((f) => !f.hidden).length} fields
          </span>
        )}

        {dataset && (
          <div className="flex items-center gap-0.5" aria-label="History">
            <HistoryButton label="Undo" keys="⌘Z" disabled={history.past.length === 0}
              onClick={() => setHistory(undo)}>↶</HistoryButton>
            <HistoryButton label="Redo" keys="⇧⌘Z" disabled={history.future.length === 0}
              onClick={() => setHistory(redo)}>↷</HistoryButton>
          </div>
        )}

        <div className="ml-auto flex flex-wrap items-center justify-end gap-2">
          <span className="text-small text-ink-secondary max-sm:hidden">
            {ready ? `${blocks.length} block${blocks.length === 1 ? '' : 's'}`
              : 'Name it, pick a dataset, add a block'}
          </span>
          {/* Build and Preview are two views of one draft, not two places, so
              a switch rather than a button that opens something. Preview
              waits for something to draw. */}
          {/* Not offered on a phone, where the editor is already one. */}
          <SegmentedControl size="sm" value={device} aria-label="Drawn for" data-testid="editor-device"
            className="max-lg:hidden" onChange={(v) => setDevice(v as Device)}
            data={[{ value: 'desktop', label: 'Desktop' }, { value: 'phone', label: 'Phone' }]} />
          <SegmentedControl size="sm" value={showing ? 'preview' : 'build'}
            aria-label="Editor view" data-testid="editor-view"
            onChange={(v) => {
              // Nothing stays selected behind the preview: the canvas's
              // Delete would otherwise remove a block nobody can see.
              setSelectedId(null)
              setPreviewing(v === 'preview')
            }}
            data={[
              { value: 'build', label: 'Build' },
              { value: 'preview', label: 'Preview', disabled: !ready },
            ]} />
          {versions}
          <Button variant="default" onClick={onCancel}>Cancel</Button>
          <Button type="submit" disabled={!ready} loading={busy}>
            {stored ? 'Save report' : 'Create report'}
          </Button>
        </div>
      </div>

      {showing && (
        <ReportPreview draft={withCarry(report(inputOf(values)), initial)}
          paper={withCarry(paperOf(inputOf(values)), initial)} slug={values.slug}
          medium={medium} onMedium={setMedium} device={device} />
      )}

      {/* -- Editor --------------------------------------------------------- */}
      <div ref={editor} className={`min-h-0 flex-1 gap-3 max-lg:flex-col ${showing ? 'hidden' : 'flex'}`}>
        {dataset && (
          <BuildPanel onAdd={add} fields={fields} blocks={blocks} selectedId={selectedId}
            onSelect={setSelectedId} tab={buildTab} onTab={setBuildTab}
            askOf={catalog.data?.explain ? dataset.name : undefined} />
        )}

        {/* The preview's frame, so the canvas is the page it previews. */}
        <div className="min-w-0 flex-1 overflow-auto rounded-lg border border-line bg-plane">
          {dataset && (blocks.length > 0 || blank) ? (
            <ReportFrame width={editorWidth - 2} device={device} onBackground={() => setSelectedId(null)}>
              <LayoutCanvas blocks={blocks} dataset={dataset} datasetFor={datasetFor}
                selectedId={selectedId} onSelect={setSelectedId} onChange={setBlocks}
                onAddHere={addHere} onDropField={dropField}
                title={values.name.trim() || values.slug} description={values.description.trim()}
                filters={filters.length > 0 && ready
                  ? <CanvasFilters draft={withCarry(report(inputOf(values)), initial)} /> : null} />
            </ReportFrame>
          ) : (
            <StartPanel named={values.name.trim() !== ''} datasets={datasets} dataset={dataset}
              onDataset={(name) => form.setFieldValue('dataset', name)}
              onTemplate={applyTemplate} onBlank={() => { setBlank(true); addHere() }} />
          )}
        </div>

        <aside data-testid="inspector"
          className="w-full shrink-0 overflow-auto rounded-lg border border-line bg-surface
                     p-4 lg:w-[320px]">
          {selected ? (
            <>
              <button type="button" onClick={() => setSelectedId(null)}
                className="mb-3 cursor-pointer text-small text-ink-muted hover:text-ink">
                ← Report settings
              </button>
              <BlockHeader block={selected} fields={datasetFor(selected).fields} onConvert={reshape} />
              <div role="tablist" aria-label="Block settings"
                className="my-4 flex gap-1 border-b border-line">
                {(['data', 'look'] as const).map((p) => (
                  <button key={p} type="button" role="tab" aria-selected={part === p}
                    onClick={() => setPart(p)} data-testid={`inspector-${p}`}
                    className={`-mb-px cursor-pointer border-b-2 px-2.5 py-1.5 text-body ${part === p
                      ? 'border-accent font-semibold text-ink' : 'border-transparent text-ink-secondary hover:text-ink'}`}>
                    {p === 'data' ? 'Data' : 'Look'}
                  </button>
                ))}
              </div>
              <BlockInspector block={selected} fields={datasetFor(selected).fields} part={part}
                datasets={datasets} defaultDataset={dataset!.name} onChange={patch} />
            </>
          ) : (
            <>
              <h2 className="mb-4 text-lead font-semibold text-ink">Report</h2>
              <div className="grid gap-4">
                <form.Field name="description">
                  {(f) => (
                    <Field label="Description" required={false}
                      help="Shown in the report list.">
                      <Textarea autosize minRows={2} value={f.state.value} onBlur={f.handleBlur}
                        placeholder="Per-customer statement, mailed on the 1st."
                        onChange={(e) => f.handleChange(e.currentTarget.value)} />
                    </Field>
                  )}
                </form.Field>

                <form.Field name="folder">
                  {(f) => (
                    <Field label="Folder">
                      {/* The report's own folder is always an option. A report filed
                          under Sales opened with an empty box here, as if it
                          had none. */}
                      <Select data={[...new Set(['Finance', 'Operations', 'Executive', f.state.value].filter(Boolean))]}
                        value={f.state.value}
                        allowDeselect={false} onChange={(v) => f.handleChange(v ?? 'Finance')} />
                    </Field>
                  )}
                </form.Field>

                <form.Field name="slug" validators={{ onBlur: ({ value }) => slug(value) }}>
                  {(f) => (
                    <IdentifierField value={f.state.value} onBlur={f.handleBlur}
                      error={fieldError(f.state.meta)} prefix="…/reports/" 
                      usedFor="Reports are addressed by this in the API and in embed URLs."
                      fixed={!!stored}
                      onChange={(v) => { setSlugEdited(true); f.handleChange(v) }} />
                  )}
                </form.Field>

                <Field label="Outputs"
                  help="One layout, several outputs. Add more later without rebuilding.">
                  <OutputPicker value={outputs} onChange={setOutputs} compact />
                </Field>

                {/* The report's shared filters, which every block reads unless
                    it is bound to a dataset they do not narrow. Editable here
                    for the first time: they were stored and carried but never
                    shown, so a report could be given filters in YAML and then
                    never changed from the builder. */}
                <Field label="Filters" required={false}
                  help="One bar above the report. Each says what it narrows in every dataset.">
                  <FiltersEditor filters={filters} datasets={reads()} onChange={setFilters} />
                </Field>

                {blocks.length > 0 && (
                  <p className="rounded-r-md border-l-2 border-line bg-sunken px-3 py-2
                                text-caption text-ink-muted">
                    Select a block on the canvas to change what it shows.
                  </p>
                )}
              </div>
            </>
          )}
        </aside>
      </div>

      <UnmodelledWarning paths={initial?.drops} />
      <PublishError message={publishError} />
    </form>
  )
}

function HistoryButton({ label, keys, disabled, onClick, children }: {
  label: string; keys: string; disabled: boolean; onClick: () => void; children: string
}) {
  return (
    <button type="button" aria-label={label} title={`${label} (${keys})`} disabled={disabled}
      onClick={onClick} data-testid={`history-${label.toLowerCase()}`}
      className="grid size-8 cursor-pointer place-items-center rounded-md text-lead text-ink-secondary
                 hover:bg-hover hover:text-ink disabled:cursor-default disabled:opacity-30
                 disabled:hover:bg-transparent">
      {children}
    </button>
  )
}
