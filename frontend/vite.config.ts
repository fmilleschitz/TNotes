import { defineConfig, type Plugin } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

/**
 * Strips legacy .woff and .ttf font fallbacks from KaTeX and @fontsource stylesheets,
 * keeping only .woff2 (natively supported by WebView2 / Chromium and WebKitGTK 4.0).
 * Removes duplicate legacy font assets from the embedded Wails binary (OPT-06.2).
 */
function stripLegacyFontFormats(): Plugin {
  return {
    name: 'strip-legacy-font-formats',
    enforce: 'pre',
    transform(code, id) {
      const normalized = id.replace(/\\/g, '/').split('?')[0];
      if (normalized.endsWith('/katex/dist/katex.min.css')) {
        const transformed = code
          .replace(/,url\(fonts\/[^)]+\.woff\) format\("woff"\)/g, '')
          .replace(/,url\(fonts\/[^)]+\.ttf\) format\("truetype"\)/g, '');
        return { code: transformed, map: null };
      }
      if (normalized.includes('/@fontsource/') && normalized.endsWith('.css')) {
        const transformed = code.replace(/,\s*url\([^)]+\.woff\)\s*format\(['"]woff['"]\)/g, '');
        return { code: transformed, map: null };
      }
      return null;
    },
  };
}

export default defineConfig({
  plugins: [stripLegacyFontFormats(), svelte()],
  server: {
    port: 5173,
    strictPort: true,
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    target: 'esnext',
    rollupOptions: {
      output: {
        manualChunks: {
          codemirror: [
            '@codemirror/state',
            '@codemirror/view',
            '@codemirror/commands',
            '@codemirror/language',
            '@codemirror/search',
            '@codemirror/autocomplete',
            '@codemirror/lang-markdown',
            '@codemirror/merge',
          ],
          katex: ['katex'],
        },
      },
    },
  },
});
