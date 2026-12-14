import { describe, expect, test } from 'bun:test';
import {
  DEFAULT_APPEARANCE,
  FONT_PRESETS,
  THEME_PRESETS,
  getFontPreset,
  getThemePreset,
  normalizeAppearance,
} from './appearance';

describe('appearance presets & normalization', () => {
  test('includes both dark and light curated themes with complete CSS variables', () => {
    const dark = THEME_PRESETS.filter((t) => t.kind === 'dark');
    const light = THEME_PRESETS.filter((t) => t.kind === 'light');
    expect(dark.length).toBeGreaterThanOrEqual(8);
    expect(light.length).toBeGreaterThanOrEqual(5);

    const requiredVars = ['--bg-editor', '--bg-sidebar', '--text-primary', '--accent', '--syn-keyword'];
    for (const theme of THEME_PRESETS) {
      for (const v of requiredVars) {
        expect(theme.vars[v]).toBeTruthy();
      }
    }
  });

  test('includes mono, sans, and serif font presets', () => {
    expect(FONT_PRESETS.some((f) => f.category === 'mono')).toBe(true);
    expect(FONT_PRESETS.some((f) => f.category === 'sans')).toBe(true);
    expect(FONT_PRESETS.some((f) => f.category === 'serif')).toBe(true);
  });

  test('normalizes invalid or out-of-range appearance values safely', () => {
    const out = normalizeAppearance({
      themeId: 'nonexistent-theme',
      editorFont: 'nonexistent-font',
      editorFontSize: 99,
      editorLineHeight: 0.5,
      fontLigatures: false,
    });
    expect(out.themeId).toBe(DEFAULT_APPEARANCE.themeId);
    expect(out.editorFont).toBe(DEFAULT_APPEARANCE.editorFont);
    expect(out.editorFontSize).toBe(22);
    expect(out.editorLineHeight).toBe(1.4);
    expect(out.fontLigatures).toBe(false);
  });

  test('looks up famous themes and fonts by id', () => {
    expect(getThemePreset('catppuccin-mocha').name).toBe('Catppuccin Mocha');
    expect(getThemePreset('github-light').kind).toBe('light');
    expect(getFontPreset('fira-code').name).toBe('Fira Code');
    expect(getFontPreset('source-serif').category).toBe('serif');
  });
});
