import { NumberInput, Switch, TextInput } from '@mantine/core'
import { Field } from '../components/form/Field'
import { FormSection } from '../components/form/FormShell'

/** What a schedule waits on before it sends: a stat and the lines it crosses. */
export interface When {
  on: boolean
  stat: string
  below?: number
  above?: number
}

interface Props {
  value: When
  onChange: (next: When) => void
  /** A personalised send decides per recipient, so it cannot also wait on one figure. */
  bursting: boolean
}

/** Whether `w` says enough to publish: a stat and a line, with the band the right way round. */
export function whenReady(w: When): boolean {
  if (!w.on) return true
  if (w.stat.trim() === '' || (w.below === undefined && w.above === undefined)) return false
  return w.below === undefined || w.above === undefined || w.below < w.above
}

const asNumber = (x: string | number) => (x === '' ? undefined : Number(x))

/**
 * Turns a schedule into an alert.
 *
 * Said as the sentence it means, "send only when Revenue is below 500,000",
 * rather than as a threshold rule, because the person writing it is thinking
 * about the number and not about the mechanism.
 */
export function ScheduleWhen({ value, onChange, bursting }: Props) {
  const set = (patch: Partial<When>) => onChange({ ...value, ...patch })
  return (
    <FormSection title="Only when a number crosses a line?"
      description="Runs on its timing as usual, reads one stat from the report, and sends nothing while that stat is inside its lines.">
      <Switch checked={value.on && !bursting} disabled={bursting} data-testid="when-on"
        onChange={(e) => set({ on: e.currentTarget.checked })}
        label="Send only when a stat crosses a line"
        description={bursting
          ? 'Not with a personalised copy per recipient: each would have its own figure.'
          : 'Runs that stay inside the lines show as "Nothing to send" in Activity.'}
        mb={value.on && !bursting ? 16 : 0} />
      {value.on && !bursting && (
        <div className="flex flex-wrap items-end gap-3">
          <Field label="Stat" help="Its label, as the report shows it above the number.">
            <TextInput value={value.stat} placeholder="Revenue" w={220} data-testid="when-stat"
              onChange={(e) => set({ stat: e.currentTarget.value })} />
          </Field>
          <Field label="Is below" required={false}>
            <NumberInput value={value.below ?? ''} w={160} thousandSeparator="," data-testid="when-below"
              onChange={(x) => set({ below: asNumber(x) })} />
          </Field>
          <Field label="Or above" required={false}>
            <NumberInput value={value.above ?? ''} w={160} thousandSeparator="," data-testid="when-above"
              onChange={(x) => set({ above: asNumber(x) })} />
          </Field>
        </div>
      )}
    </FormSection>
  )
}
