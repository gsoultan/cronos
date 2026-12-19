import { report, type ReportInput } from './definitions'

/**
 * The report on paper: the canvas's blocks as a paginated output, to preview
 * the PDF they make before anything is published.
 *
 * Where the report already prints, its own output comes with them — name,
 * page, letterhead — so the preview is that document. Where it does not, a
 * paginated output with nothing set, which is A4 with the built-in header:
 * what this layout would be if PDF were ticked today.
 */
export function paperOf(input: ReportInput): string {
  const printed = input.output?.renderer === 'paginated'
  // One profile, the paper: the report's other outputs are not what is previewed.
  return report({
    ...input, profiles: undefined, outputs: undefined,
    output: printed ? input.output : { name: 'pdf', renderer: 'paginated' },
  })
}
