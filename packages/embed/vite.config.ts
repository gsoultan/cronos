import { defineConfig } from 'vite'
import { chartSheet } from '../charts/build/sheet'

/*
 * One file, no chunks, no CSS asset.
 *
 * A host page adds this with a single script tag and must not discover that it
 * also needed to serve three more. The styles ship as a string in the bundle
 * because they are adopted into a shadow root, not linked from a document —
 * see styles.ts.
 */
export default defineConfig({
  plugins: [chartSheet()],
  build: {
    target: 'es2022',
    lib: {
      entry: 'src/index.ts',
      formats: ['es'],
      fileName: () => 'cronos-embed.js',
    },
    rollupOptions: {
      // Minified whole. Vite's lib mode mangles names but keeps whitespace, on
      // the reasoning that a library is bundled again by its user; this one is
      // served as it is to a host page, so nobody else will. 41.5 KB to 37.4.
      output: { inlineDynamicImports: true, minify: true },
    },
    // The budget is the feature. Anything that pushes past it has to justify
    // itself against an ISV's page weight, not against our convenience.
    reportCompressedSize: true,
  },
})
