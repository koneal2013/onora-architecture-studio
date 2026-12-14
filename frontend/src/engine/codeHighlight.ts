import type { CodeLanguage, HighlightToken, HighlightTokenKind } from '../types/game';

export type { HighlightToken, HighlightTokenKind };

/**
 * Onora Design System CSS custom properties for syntax token styling in IacModal / PlaybookModal.
 * Zero hardcoded hexes; adapts seamlessly across Light Cream and Dark Forest modes.
 */
export const TOKEN_CSS_COLOR: Readonly<Record<HighlightTokenKind, string>> = {
  plain: 'var(--text)',
  keyword: 'var(--accent)',
  string: 'var(--success)',
  comment: 'var(--muted)',
  number: 'var(--warning)',
  type: 'var(--info)',
  key: 'var(--accent2)',
  punctuation: 'var(--muted)',
};

const KEYWORDS_BY_LANG: Readonly<Record<CodeLanguage, ReadonlySet<string>>> = {
  go: new Set([
    'package',
    'import',
    'func',
    'type',
    'struct',
    'interface',
    'return',
    'if',
    'else',
    'for',
    'range',
    'switch',
    'case',
    'default',
    'select',
    'go',
    'defer',
    'chan',
    'map',
    'var',
    'const',
    'break',
    'continue',
    'fallthrough',
    'nil',
    'true',
    'false',
  ]),
  typescript: new Set([
    'import',
    'from',
    'export',
    'default',
    'const',
    'let',
    'var',
    'function',
    'async',
    'await',
    'return',
    'if',
    'else',
    'for',
    'of',
    'in',
    'while',
    'switch',
    'case',
    'break',
    'continue',
    'try',
    'catch',
    'finally',
    'throw',
    'new',
    'class',
    'extends',
    'implements',
    'interface',
    'type',
    'enum',
    'as',
    'readonly',
    'typeof',
    'keyof',
    'true',
    'false',
    'null',
    'undefined',
  ]),
  yaml: new Set([
    'apiVersion',
    'kind',
    'metadata',
    'spec',
    'services',
    'depends_on',
    'volumes',
    'networks',
    'environment',
    'ports',
    'true',
    'false',
    'null',
  ]),
  hcl: new Set([
    'terraform',
    'required_version',
    'required_providers',
    'provider',
    'resource',
    'variable',
    'output',
    'module',
    'locals',
    'data',
    'dynamic',
    'for_each',
    'count',
    'true',
    'false',
    'null',
  ]),
  caddy: new Set([
    'reverse_proxy',
    'handle',
    'handle_path',
    'route',
    'respond',
    'redir',
    'header',
    'encode',
    'tls',
    'log',
    'file_server',
    'try_files',
    'root',
    'import',
    'rate_limit',
    'health_uri',
    'health_interval',
    'lb_policy',
    'transport',
    'flush_interval',
  ]),
  json: new Set(['true', 'false', 'null']),
};

const TYPES_BY_LANG: Readonly<Record<CodeLanguage, ReadonlySet<string>>> = {
  go: new Set([
    'string',
    'int',
    'int32',
    'int64',
    'uint',
    'uint64',
    'float32',
    'float64',
    'bool',
    'byte',
    'rune',
    'error',
    'any',
    'Context',
    'Handler',
    'ResponseWriter',
    'Request',
    'DB',
    'Tx',
    'Duration',
    'Mutex',
    'RWMutex',
  ]),
  typescript: new Set([
    'string',
    'number',
    'boolean',
    'void',
    'unknown',
    'never',
    'any',
    'Promise',
    'Record',
    'Partial',
    'Readonly',
    'Array',
    'Map',
    'Set',
    'Response',
    'RequestInit',
    'AbortSignal',
    'EventSource',
    'Error',
  ]),
  yaml: new Set([
    'Deployment',
    'Service',
    'Ingress',
    'ConfigMap',
    'HorizontalPodAutoscaler',
    'StatefulSet',
    'PodDisruptionBudget',
  ]),
  hcl: new Set(['string', 'number', 'bool', 'list', 'map', 'object', 'any']),
  caddy: new Set(['gzip', 'zstd', 'round_robin', 'least_conn', 'http', 'https', 'internal']),
  json: new Set(),
};

const PUNCTUATION_RE = /[{}[\]().,:;=<>&|!?+\-*/]/;

function pushToken(tokens: HighlightToken[], kind: HighlightTokenKind, text: string): void {
  if (!text) return;
  const prev = tokens[tokens.length - 1];
  if (prev && prev.kind === kind) {
    prev.text += text;
  } else {
    tokens.push({ kind, text });
  }
}

function findLineCommentStart(line: string, marker: '#' | '//'): number {
  let quote: '"' | "'" | '`' | null = null;
  for (let i = 0; i < line.length; i += 1) {
    const ch = line[i];
    if (quote) {
      if (ch === '\\' && quote !== '`') {
        i += 1;
        continue;
      }
      if (ch === quote) {
        quote = null;
      }
      continue;
    }
    if (ch === '"' || ch === "'" || ch === '`') {
      quote = ch;
      continue;
    }
    if (marker === '#' && ch === '#') {
      return i;
    }
    if (marker === '//' && ch === '/' && line[i + 1] === '/') {
      return i;
    }
  }
  return -1;
}

function tokenizeSegment(segment: string, language: CodeLanguage): HighlightToken[] {
  const tokens: HighlightToken[] = [];
  const keywords = KEYWORDS_BY_LANG[language];
  const types = TYPES_BY_LANG[language];
  const supportsBacktick = language === 'go' || language === 'typescript';

  let i = 0;
  while (i < segment.length) {
    const ch = segment[i];

    // Whitespace
    if (ch === ' ' || ch === '\t' || ch === '\r') {
      let j = i + 1;
      while (j < segment.length && (segment[j] === ' ' || segment[j] === '\t' || segment[j] === '\r')) {
        j += 1;
      }
      pushToken(tokens, 'plain', segment.slice(i, j));
      i = j;
      continue;
    }

    // String literal ("...", '...', or `...`)
    if (ch === '"' || ch === "'" || (supportsBacktick && ch === '`')) {
      const quote = ch;
      let j = i + 1;
      while (j < segment.length) {
        if (segment[j] === '\\' && quote !== '`') {
          j += 2;
          continue;
        }
        if (segment[j] === quote) {
          j += 1;
          break;
        }
        j += 1;
      }
      const raw = segment.slice(i, j);
      let lookahead = j;
      while (lookahead < segment.length && segment[lookahead] === ' ') {
        lookahead += 1;
      }
      const isJsonKey = language === 'json' && segment[lookahead] === ':';
      pushToken(tokens, isJsonKey ? 'key' : 'string', raw);
      i = j;
      continue;
    }

    // Numbers (integers, floats, hex, duration suffixes like 10s / 250ms / 5m)
    if (
      /[0-9]/.test(ch) &&
      (i === 0 || !/[A-Za-z0-9_-]/.test(segment[i - 1]))
    ) {
      let j = i + 1;
      if (ch === '0' && (segment[j] === 'x' || segment[j] === 'X')) {
        j += 1;
        while (j < segment.length && /[0-9A-Fa-f_]/.test(segment[j])) {
          j += 1;
        }
      } else {
        while (j < segment.length && /[0-9._]/.test(segment[j])) {
          j += 1;
        }
        if (
          (language === 'caddy' || language === 'yaml' || language === 'hcl') &&
          /^(ms|s|m|h|d|Mi|Gi|m)\b/.test(segment.slice(j))
        ) {
          const suffixMatch = /^(ms|s|m|h|d|Mi|Gi)/.exec(segment.slice(j));
          if (suffixMatch) {
            j += suffixMatch[1].length;
          }
        }
      }
      pushToken(tokens, 'number', segment.slice(i, j));
      i = j;
      continue;
    }

    // Caddy matchers (@api, @sse) & environment placeholders ({$PORT})
    if (language === 'caddy' && ch === '@' && /[A-Za-z_]/.test(segment[i + 1] ?? '')) {
      let j = i + 2;
      while (j < segment.length && /[A-Za-z0-9_-]/.test(segment[j])) {
        j += 1;
      }
      pushToken(tokens, 'key', segment.slice(i, j));
      i = j;
      continue;
    }

    // Identifiers, keywords, types, and keys
    if (/[A-Za-z_]/.test(ch)) {
      let j = i + 1;
      while (j < segment.length && /[A-Za-z0-9_-]/.test(segment[j])) {
        j += 1;
      }
      const word = segment.slice(i, j);
      let lookahead = j;
      while (lookahead < segment.length && segment[lookahead] === ' ') {
        lookahead += 1;
      }
      const nextChar = segment[lookahead];

      if (keywords.has(word)) {
        pushToken(tokens, 'keyword', word);
      } else if (types.has(word)) {
        pushToken(tokens, 'type', word);
      } else if (
        (language === 'yaml' && nextChar === ':') ||
        (language === 'hcl' && nextChar === '=' && segment[lookahead + 1] !== '=') ||
        (language === 'typescript' && nextChar === ':' && segment[lookahead + 1] !== ':')
      ) {
        pushToken(tokens, 'key', word);
      } else if (
        (language === 'go' || language === 'typescript') &&
        /^[A-Z][A-Za-z0-9_]*$/.test(word) &&
        word.length > 1
      ) {
        pushToken(tokens, 'type', word);
      } else {
        pushToken(tokens, 'plain', word);
      }
      i = j;
      continue;
    }

    // Punctuation
    if (PUNCTUATION_RE.test(ch)) {
      pushToken(tokens, 'punctuation', ch);
      i += 1;
      continue;
    }

    pushToken(tokens, 'plain', ch);
    i += 1;
  }

  return tokens;
}

export function tokenizeCodeLine(line: string, language: CodeLanguage): HighlightToken[] {
  if (line.length === 0) {
    return [{ kind: 'plain', text: ' ' }];
  }

  const commentMarker: '#' | '//' | null =
    language === 'yaml' || language === 'hcl' || language === 'caddy'
      ? '#'
      : language === 'go' || language === 'typescript'
        ? '//'
        : null;

  if (commentMarker) {
    const commentIdx = findLineCommentStart(line, commentMarker);
    if (commentIdx === 0) {
      return [{ kind: 'comment', text: line }];
    }
    if (commentIdx > 0) {
      const codePart = line.slice(0, commentIdx);
      const commentPart = line.slice(commentIdx);
      if (codePart.trim().length === 0) {
        return [{ kind: 'comment', text: line }];
      }
      return [
        ...tokenizeSegment(codePart, language),
        { kind: 'comment', text: commentPart },
      ];
    }
  }

  return tokenizeSegment(line, language);
}

/**
 * Zero-dependency regex/scanner syntax highlighter for Go, TypeScript, YAML, HCL, Caddy, and JSON.
 * Returns one array of HighlightTokens per line for crisp line-numbered rendering.
 */
export function tokenizeCode(code: string, language: CodeLanguage): HighlightToken[][] {
  const lines = code.split('\n');
  const supportsBlockComments = language === 'go' || language === 'typescript';

  if (!supportsBlockComments) {
    return lines.map((line) => tokenizeCodeLine(line, language));
  }

  const out: HighlightToken[][] = [];
  let inBlockComment = false;

  for (let l = 0; l < lines.length; l += 1) {
    const line = lines[l];
    if (line.length === 0) {
      out.push([{ kind: 'plain', text: ' ' }]);
      continue;
    }

    if (inBlockComment) {
      const endIdx = line.indexOf('*/');
      if (endIdx === -1) {
        out.push([{ kind: 'comment', text: line }]);
      } else {
        inBlockComment = false;
        const commentPart = line.slice(0, endIdx + 2);
        const rest = line.slice(endIdx + 2);
        out.push(
          rest.length > 0
            ? [{ kind: 'comment', text: commentPart }, ...tokenizeCodeLine(rest, language)]
            : [{ kind: 'comment', text: commentPart }],
        );
      }
      continue;
    }

    const lineCommentIdx = findLineCommentStart(line, '//');
    const blockStartIdx = line.indexOf('/*');
    if (blockStartIdx !== -1 && (lineCommentIdx === -1 || blockStartIdx < lineCommentIdx)) {
      const before = line.slice(0, blockStartIdx);
      const closeIdx = line.indexOf('*/', blockStartIdx + 2);
      if (closeIdx === -1) {
        inBlockComment = true;
        const tokens: HighlightToken[] = [];
        if (before.length > 0) tokens.push(...tokenizeSegment(before, language));
        tokens.push({ kind: 'comment', text: line.slice(blockStartIdx) });
        out.push(tokens);
      } else {
        const tokens: HighlightToken[] = [];
        if (before.length > 0) tokens.push(...tokenizeSegment(before, language));
        tokens.push({ kind: 'comment', text: line.slice(blockStartIdx, closeIdx + 2) });
        const after = line.slice(closeIdx + 2);
        if (after.length > 0) tokens.push(...tokenizeCodeLine(after, language));
        out.push(tokens);
      }
      continue;
    }

    out.push(tokenizeCodeLine(line, language));
  }

  return out;
}
