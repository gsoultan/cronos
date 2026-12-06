import { useState } from 'react'
import {
  RENDERERS, TARGETS, embedSteps,
  type EmbedContext, type EmbedTarget, type FlutterRenderer,
} from '../../lib/embed'

const GUIDE = 'https://github.com/gsoultan/cronos/tree/main/integrations'

/**
 * How to show this report inside another product: pick where, copy three
 * blocks. Everything specific to this report is already filled in, so the
 * only thing a developer writes is their own sign-in.
 */
export function EmbedPanel({ context }: { context: EmbedContext }) {
  const [target, setTarget] = useState<EmbedTarget>('flutter')
  const [renderer, setRenderer] = useState<FlutterRenderer>('auto')
  const steps = embedSteps(target, context, renderer)
  const hint = RENDERERS.find((r) => r.id === renderer)!.hint

  return (
    <div className="grid max-w-[640px] gap-5 p-4" data-testid="embed-panel">
      <p className="text-small text-ink-secondary">
        Show this report inside your own app. Your backend signs a short-lived token
        for each user, so they only ever see their own rows.
      </p>

      <Segmented label="Where" value={target} onChange={setTarget}
        options={TARGETS} testid="embed-target" />

      {target === 'flutter' && (
        <div className="grid gap-2">
          <Segmented label="Draw with" value={renderer} onChange={setRenderer}
            options={RENDERERS} testid="embed-renderer" />
          <p className="text-caption text-ink-muted" data-testid="embed-renderer-hint">{hint}</p>
        </div>
      )}

      <ol className="grid gap-5">
        {steps.map((s, i) => (
          <li key={`${target}-${i}`} className="flex gap-3" data-testid="embed-step">
            <span aria-hidden className="flex size-6 shrink-0 items-center justify-center rounded-full
              bg-accent-wash text-caption font-semibold text-accent-hover">
              {i + 1}
            </span>
            <div className="grid min-w-0 flex-1 gap-2">
              <div className="grid gap-0.5">
                <h3 className="text-body font-semibold text-ink">{s.title}</h3>
                <p className="text-small text-ink-secondary">{s.text}</p>
              </div>
              {s.copy === false ? (
                <code className="justify-self-start rounded-md bg-sunken px-3 py-1.5 font-mono text-caption text-ink"
                  data-testid="embed-code">{s.code}</code>
              ) : (
                <Snippet code={s.code} language={s.language} />
              )}
            </div>
          </li>
        ))}
      </ol>

      <p className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-3
        text-caption text-ink-muted">
        <span>The embed key is set on this server as CRONOS_EMBED_KEY.</span>
        <a href={GUIDE} target="_blank" rel="noreferrer"
          className="font-medium text-accent">
          Full guide
        </a>
      </p>
    </div>
  )
}

function Segmented<T extends string>({ label, value, onChange, options, testid }: {
  label: string
  value: T
  onChange: (v: T) => void
  options: { id: T, label: string }[]
  testid: string
}) {
  return (
    <div role="radiogroup" aria-label={label}
      className="inline-flex justify-self-start gap-1 rounded-lg bg-sunken p-1">
      {options.map((o) => (
        <button key={o.id} type="button" role="radio" aria-checked={value === o.id}
          data-testid={`${testid}-${o.id}`} onClick={() => onChange(o.id)}
          className={`cursor-pointer rounded-md px-3 py-1.5 text-small font-medium ${
            value === o.id ? 'bg-surface text-ink shadow-card'
              : 'text-ink-secondary hover:text-ink'}`}>
          {o.label}
        </button>
      ))}
    </div>
  )
}

function Snippet({ code, language }: { code: string, language: string }) {
  const [copied, setCopied] = useState(false)
  return (
    <div className="overflow-hidden rounded-md border border-line bg-sunken">
      <div className="flex items-center justify-between border-b border-line px-3 py-1">
        <span className="text-micro font-medium uppercase text-ink-muted">{language}</span>
        <button type="button" data-testid="embed-copy"
          aria-label={copied ? `${language} copied` : `Copy ${language}`}
          onClick={() => {
            void navigator.clipboard?.writeText(code)
            setCopied(true)
            setTimeout(() => setCopied(false), 1500)
          }}
          className="cursor-pointer rounded px-2 py-1 text-caption font-medium text-ink-secondary hover:bg-hover hover:text-ink">
          {copied ? 'Copied' : 'Copy'}
        </button>
      </div>
      <pre className="overflow-x-auto px-3 py-2.5 font-mono text-caption leading-relaxed text-ink"
        data-testid="embed-code"><code>{code}</code></pre>
    </div>
  )
}
