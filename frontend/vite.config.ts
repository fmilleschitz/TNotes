import { defineConfig, type Plugin } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

/**
 * Strips legacy .woff and .ttf font fallbacks from KaTeX's stylesheet, keeping only .woff2
 * (natively supported by WebView2 / Chromium and WebKitGTK 4.0). Removes ~40 duplicate font
 * assets (~1.5 MB) from the embedded Wails binary (OPT-06.2).
 */
function stripLegacyKatexFonts(): Plugin {
  return {
    name: 'strip-legacy-katex-fonts',
    enforce: 'pre',
    transform(code, id) {
      const normalized = id.replace(/\\/g, '/').split('?')[0];
      if (!normalized.endsWith('/katex/dist/katex.min.css')) {
        return null;
      }
      const transformed = code
        .replace(/,url\(fonts\/[^)]+\.woff\) format\("woff"\)/g, '')
        .replace(/,url\(fonts\/[^)]+\.ttf\) format\("truetype"\)/g, '');
      return { code: transformed, map: null };
    },
  };
}

export default defineConfig({
  plugins: [stripLegacyKatexFonts(), svelte()],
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
