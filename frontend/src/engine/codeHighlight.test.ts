import { describe, expect, it } from 'vitest';
import { TOKEN_CSS_COLOR, tokenizeCode } from './codeHighlight';

function joinLine(tokens: { text: string }[]): string {
  return tokens.map((t) => t.text).join('');
}

describe('codeHighlight', () => {
  it('tokenizes Go code with keywords, types, strings, numbers, and comments', () => {
    const goCode = [
      'package main',
      '/* Multi-line',
      '   clinic comment */',
      'func handle(w ResponseWriter) error { // inline note',
      '  pool := 25',
      '  return nil',
      '}',
    ].join('\n');

    const lines = tokenizeCode(goCode, 'go');
    expect(lines).toHaveLength(7);
    expect(lines[0].some((t) => t.kind === 'keyword' && t.text === 'package')).toBe(true);
    expect(lines[1]).toEqual([{ kind: 'comment', text: '/* Multi-line' }]);
    expect(lines[2]).toEqual([{ kind: 'comment', text: '   clinic comment */' }]);
    expect(lines[3].some((t) => t.kind === 'type' && t.text === 'ResponseWriter')).toBe(true);
    expect(lines[3].some((t) => t.kind === 'comment' && t.text === '// inline note')).toBe(true);
    expect(lines[4].some((t) => t.kind === 'number' && t.text === '25')).toBe(true);

    // Lossless text reconstruction
    expect(lines.map(joinLine).join('\n')).toBe(goCode);
  });

  it('tokenizes TypeScript, YAML, HCL, Caddy, and JSON cleanly', () => {
    const tsLines = tokenizeCode('export async function fetchChart(id: string): Promise<Response> {}', 'typescript');
    expect(tsLines[0].some((t) => t.kind === 'keyword' && t.text === 'export')).toBe(true);
    expect(tsLines[0].some((t) => t.kind === 'type' && t.text === 'Promise')).toBe(true);

    const yamlLines = tokenizeCode('apiVersion: apps/v1\nreplicas: 3 # scale', 'yaml');
    expect(yamlLines[0].some((t) => t.kind === 'keyword' && t.text === 'apiVersion')).toBe(true);
    expect(yamlLines[1].some((t) => t.kind === 'key' && t.text === 'replicas')).toBe(true);
    expect(yamlLines[1].some((t) => t.kind === 'number' && t.text === '3')).toBe(true);
    expect(yamlLines[1].some((t) => t.kind === 'comment')).toBe(true);

    const hclLines = tokenizeCode('resource "aws_db_instance" "pg" {\n  max_connections = 100\n}', 'hcl');
    expect(hclLines[0].some((t) => t.kind === 'keyword' && t.text === 'resource')).toBe(true);
    expect(hclLines[0].some((t) => t.kind === 'string' && t.text === '"aws_db_instance"')).toBe(true);
    expect(hclLines[1].some((t) => t.kind === 'key' && t.text === 'max_connections')).toBe(true);
    expect(hclLines[1].some((t) => t.kind === 'number' && t.text === '100')).toBe(true);

    const caddyLines = tokenizeCode('@api path /query\nreverse_proxy go-api:8080 {\n  health_interval 10s\n}', 'caddy');
    expect(caddyLines[0].some((t) => t.kind === 'key' && t.text === '@api')).toBe(true);
    expect(caddyLines[1].some((t) => t.kind === 'keyword' && t.text === 'reverse_proxy')).toBe(true);
    expect(caddyLines[2].some((t) => t.kind === 'number' && t.text === '10s')).toBe(true);

    const jsonLines = tokenizeCode('{\n  "rateLimitRps": 750,\n  "enabled": true\n}', 'json');
    expect(jsonLines[1].some((t) => t.kind === 'key' && t.text === '"rateLimitRps"')).toBe(true);
    expect(jsonLines[1].some((t) => t.kind === 'number' && t.text === '750')).toBe(true);
    expect(jsonLines[2].some((t) => t.kind === 'keyword' && t.text === 'true')).toBe(true);
  });

  it('maps every highlight token kind to an Onora CSS variable without hardcoded hexes', () => {
    for (const color of Object.values(TOKEN_CSS_COLOR)) {
      expect(color.startsWith('var(--')).toBe(true);
    }
  });
});
