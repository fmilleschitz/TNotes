import { describe, expect, test } from 'bun:test';
import { toCodeMirrorTemplate } from './snippets';

describe('toCodeMirrorTemplate', () => {
  test('converts shorthand $1, $2, and $0 to CodeMirror tab-stops', () => {
    const input = 'func $1($2) {\n\t$0\n}';
    expect(toCodeMirrorTemplate(input)).toBe('func ${1}(${2}) {\n\t${}\n}');
  });

  test('preserves ${N:default} placeholders and converts ${0}', () => {
    const input = 'func ${1:handle}(w ${2:http.ResponseWriter}) {\n\t${0}\n}';
    expect(toCodeMirrorTemplate(input)).toBe('func ${1:handle}(w ${2:http.ResponseWriter}) {\n\t${}\n}');
  });

  test('preserves escaped dollar signs literally', () => {
    const input = 'price := "\\$100" // $1';
    expect(toCodeMirrorTemplate(input)).toBe('price := "$100" // ${1}');
  });
});
