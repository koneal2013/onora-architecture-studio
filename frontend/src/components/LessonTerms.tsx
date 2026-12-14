import React, {
  createContext,
  Fragment,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';
import { createPortal } from 'react-dom';
import type { GlossaryTerm } from '../types/game';
import { IconBook } from './Icons';

export interface RectLike {
  left: number;
  top: number;
  right: number;
  bottom: number;
  width: number;
  height: number;
}

export interface SizeLike {
  width: number;
  height: number;
}

export interface LessonTipPosition {
  left: number;
  top: number;
  placement: 'top' | 'bottom';
  arrowLeft: number;
}

const DEFAULT_MARGIN = 12;
const DEFAULT_GAP = 10;
const DEFAULT_ESTIMATED_MAX_WIDTH = 336;
const DEFAULT_ESTIMATED_HEIGHT = 152;
const ARROW_EDGE_INSET = 18;

export function computeLessonTipPosition(
  anchor: RectLike,
  tipSize: SizeLike,
  viewport: SizeLike,
  options?: { margin?: number; gap?: number },
): LessonTipPosition {
  const margin = options?.margin ?? DEFAULT_MARGIN;
  const gap = options?.gap ?? DEFAULT_GAP;
  const tipWidth = Math.max(0, tipSize.width);
  const tipHeight = Math.max(0, tipSize.height);

  const anchorCenterX = anchor.left + anchor.width / 2;
  const maxLeft = Math.max(margin, viewport.width - margin - tipWidth);
  const left = Math.min(Math.max(anchorCenterX - tipWidth / 2, margin), maxLeft);

  const belowTop = anchor.bottom + gap;
  const aboveTop = anchor.top - gap - tipHeight;
  const maxTop = Math.max(margin, viewport.height - margin - tipHeight);

  const fitsBelow = belowTop + tipHeight <= viewport.height - margin;
  const fitsAbove = aboveTop >= margin;

  let placement: 'top' | 'bottom';
  let top: number;

  if (fitsBelow) {
    placement = 'bottom';
    top = Math.max(margin, belowTop);
  } else if (fitsAbove) {
    placement = 'top';
    top = Math.min(aboveTop, maxTop);
  } else {
    const spaceBelow = viewport.height - margin - (anchor.bottom + gap);
    const spaceAbove = anchor.top - gap - margin;
    if (spaceBelow >= spaceAbove) {
      placement = 'bottom';
      top = Math.min(Math.max(belowTop, margin), maxTop);
    } else {
      placement = 'top';
      top = Math.min(Math.max(aboveTop, margin), maxTop);
    }
  }

  const maxArrow = Math.max(ARROW_EDGE_INSET, tipWidth - ARROW_EDGE_INSET);
  const arrowLeft = Math.min(Math.max(anchorCenterX - left, ARROW_EDGE_INSET), maxArrow);

  return {
    left: Math.round(left),
    top: Math.round(top),
    placement,
    arrowLeft: Math.round(arrowLeft),
  };
}

function escapeRegex(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

export interface GlossaryIndex {
  map: Map<string, GlossaryTerm>;
  pattern: RegExp | null;
}

export function buildGlossaryIndex(terms: GlossaryTerm[]): GlossaryIndex {
  const map = new Map<string, GlossaryTerm>();
  const keys: string[] = [];
  for (const term of terms) {
    const candidates = [term.name, ...(term.aliases ?? [])];
    for (const candidate of candidates) {
      const cleaned = candidate.trim();
      if (!cleaned) continue;
      const lower = cleaned.toLowerCase();
      if (!map.has(lower)) {
        map.set(lower, term);
        keys.push(cleaned);
      }
    }
  }
  keys.sort((a, b) => b.length - a.length);
  const pattern =
    keys.length > 0
      ? new RegExp(`(?<![A-Za-z0-9_])(${keys.map(escapeRegex).join('|')})(?![A-Za-z0-9_])`, 'gi')
      : null;
  return { map, pattern };
}

const GlossaryContext = createContext<GlossaryIndex>({ map: new Map(), pattern: null });

export function renderRichText(text: string, index: GlossaryIndex): ReactNode {
  if (!text) return null;
  const seen = new Set<string>();
  return text.split('**').map((part, partIdx) => {
    const content = index.pattern
      ? part.split(index.pattern).map((segment, segIdx) => {
          if (segIdx % 2 === 0) return segment;
          const key = segment.toLowerCase();
          const entry = index.map.get(key);
          if (!entry || seen.has(entry.name)) return segment;
          seen.add(entry.name);
          return (
            <button
              type="button"
              key={`${partIdx}-${segIdx}`}
              data-term={key}
              aria-description={`${entry.meaning} Example: ${entry.example}`}
              className="lesson-term-btn"
            >
              {segment}
            </button>
          );
        })
      : part;

    return partIdx % 2 === 1 ? (
      <strong key={partIdx} style={{ fontWeight: 700, color: 'var(--text)' }}>
        {content}
      </strong>
    ) : (
      <Fragment key={partIdx}>{content}</Fragment>
    );
  });
}

export function RichText({ text }: { text: string }): React.ReactElement {
  const index = useContext(GlossaryContext);
  return <>{renderRichText(text, index)}</>;
}

function pickAnchorRect(
  element: HTMLElement,
  pointer: { x: number; y: number } | null,
): RectLike {
  if (pointer && typeof element.getClientRects === 'function') {
    const rects = Array.from(element.getClientRects()).filter(
      (rect) => rect.width > 0 && rect.height > 0,
    );
    if (rects.length === 1) return rects[0];
    if (rects.length > 1) {
      let best = rects[0];
      let bestDistSq = Number.POSITIVE_INFINITY;
      for (const rect of rects) {
        const dx =
          pointer.x < rect.left
            ? rect.left - pointer.x
            : pointer.x > rect.right
              ? pointer.x - rect.right
              : 0;
        const dy =
          pointer.y < rect.top
            ? rect.top - pointer.y
            : pointer.y > rect.bottom
              ? pointer.y - rect.bottom
              : 0;
        const distSq = dx * dx + dy * dy;
        if (distSq < bestDistSq) {
          bestDistSq = distSq;
          best = rect;
        }
      }
      return best;
    }
  }
  return element.getBoundingClientRect();
}

function termAt(target: EventTarget | null): HTMLButtonElement | null {
  return target instanceof Element ? target.closest<HTMLButtonElement>('[data-term]') : null;
}

interface ActiveTermState {
  button: HTMLButtonElement;
  pointer: { x: number; y: number } | null;
}

interface MeasuredPositionState {
  button: HTMLButtonElement;
  pos: LessonTipPosition;
}

export interface LessonTermsProps {
  glossary: GlossaryTerm[];
  children: ReactNode;
}

export function LessonTerms({ glossary, children }: LessonTermsProps): React.ReactElement {
  const index = useMemo(() => buildGlossaryIndex(glossary), [glossary]);
  const [active, setActive] = useState<ActiveTermState | null>(null);
  const [measured, setMeasured] = useState<MeasuredPositionState | null>(null);
  const tipRef = useRef<HTMLDivElement | null>(null);

  const definition = active ? index.map.get(active.button.dataset.term ?? '') : undefined;

  const computeForActive = useCallback(
    (current: ActiveTermState, tipEl: HTMLDivElement | null): LessonTipPosition => {
      const viewport = {
        width: typeof window !== 'undefined' ? window.innerWidth : 1280,
        height: typeof window !== 'undefined' ? window.innerHeight : 800,
      };
      const anchor = pickAnchorRect(current.button, current.pointer);
      const measuredRect = tipEl?.getBoundingClientRect();
      const tipSize: SizeLike =
        measuredRect && measuredRect.width > 0 && measuredRect.height > 0
          ? { width: measuredRect.width, height: measuredRect.height }
          : {
              width: Math.min(
                DEFAULT_ESTIMATED_MAX_WIDTH,
                Math.max(180, viewport.width - DEFAULT_MARGIN * 2),
              ),
              height: DEFAULT_ESTIMATED_HEIGHT,
            };
      return computeLessonTipPosition(anchor, tipSize, viewport);
    },
    [],
  );

  useLayoutEffect(() => {
    if (!active || !definition) return;
    const nextPos = computeForActive(active, tipRef.current);
    setMeasured((prev) => {
      if (
        prev &&
        prev.button === active.button &&
        prev.pos.left === nextPos.left &&
        prev.pos.top === nextPos.top &&
        prev.pos.placement === nextPos.placement &&
        prev.pos.arrowLeft === nextPos.arrowLeft
      ) {
        return prev;
      }
      return { button: active.button, pos: nextPos };
    });
  }, [active, definition, computeForActive]);

  useEffect(() => {
    if (!active) return;
    const close = () => setActive(null);
    const dismiss = (event: PointerEvent) => {
      if (termAt(event.target) !== active.button) close();
    };
    const onEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.stopPropagation();
        close();
      }
    };
    const reposition = () => {
      if (!active.button.isConnected) {
        close();
        return;
      }
      setMeasured({
        button: active.button,
        pos: computeForActive(active, tipRef.current),
      });
    };

    window.addEventListener('keydown', onEscape, true);
    window.addEventListener('blur', close);
    window.addEventListener('resize', reposition);
    document.addEventListener('pointerdown', dismiss, true);
    document.addEventListener('scroll', close, true);
    return () => {
      window.removeEventListener('keydown', onEscape, true);
      window.removeEventListener('blur', close);
      window.removeEventListener('resize', reposition);
      document.removeEventListener('pointerdown', dismiss, true);
      document.removeEventListener('scroll', close, true);
    };
  }, [active, computeForActive]);

  const activePosition =
    active && definition
      ? measured && measured.button === active.button
        ? measured.pos
        : computeForActive(active, null)
      : null;

  return (
    <GlossaryContext.Provider value={index}>
      <div
        style={{ display: 'contents' }}
        onPointerOver={(event) => {
          if (event.pointerType === 'touch') return;
          const button = termAt(event.target);
          setActive(button ? { button, pointer: { x: event.clientX, y: event.clientY } } : null);
        }}
        onPointerOut={(event) => {
          if (event.pointerType === 'touch') return;
          if (!termAt(event.relatedTarget)) setActive(null);
        }}
        onFocus={(event) => {
          const button = termAt(event.target);
          if (!button) return;
          if (typeof event.target.matches === 'function') {
            try {
              if (!event.target.matches(':focus-visible') && event.type === 'focus') {
                // Allow focus activation in tests and keyboard navigation
              }
            } catch {
              // ignore unsupported selector in jsdom
            }
          }
          setActive({ button, pointer: null });
        }}
        onBlur={() => setActive(null)}
        onClick={(event) => {
          const button = termAt(event.target);
          if (!button) return;
          const nativeEv = event.nativeEvent as PointerEvent | MouseEvent;
          const isTouch = 'pointerType' in nativeEv && nativeEv.pointerType === 'touch';
          const pointer =
            event.clientX > 0 || event.clientY > 0
              ? { x: event.clientX, y: event.clientY }
              : null;
          setActive((current) =>
            isTouch && current?.button === button ? null : { button, pointer },
          );
        }}
      >
        {children}
        {definition &&
          activePosition &&
          createPortal(
            <div
              ref={tipRef}
              role="tooltip"
              data-lesson-tip=""
              data-placement={activePosition.placement}
              className="lesson-tip-portal"
              style={{
                left: `${activePosition.left}px`,
                top: `${activePosition.top}px`,
              }}
            >
              <span
                aria-hidden="true"
                className={`lesson-tip-arrow ${
                  activePosition.placement === 'bottom' ? 'is-bottom' : 'is-top'
                }`}
                style={{ left: `${activePosition.arrowLeft}px` }}
              />
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 'var(--space-2)',
                  marginBottom: 'var(--space-1)',
                  font: 'var(--display-s)',
                  color: 'var(--accent)',
                }}
              >
                <IconBook size={16} />
                <span>{definition.name}</span>
              </div>
              <p style={{ margin: 0, color: 'var(--text)' }}>{definition.meaning}</p>
              {definition.example && (
                <p
                  style={{
                    margin: 'var(--space-2) 0 0',
                    paddingTop: 'var(--space-2)',
                    borderTop: '1px solid var(--border)',
                    color: 'var(--muted)',
                  }}
                >
                  <strong style={{ color: 'var(--text)' }}>Onora Example: </strong>
                  {definition.example}
                </p>
              )}
              {definition.onoraNote && (
                <p
                  style={{
                    margin: 'var(--space-1) 0 0',
                    font: 'var(--mono-s)',
                    color: 'var(--muted)',
                  }}
                >
                  {definition.onoraNote}
                </p>
              )}
            </div>,
            document.body,
          )}
      </div>
    </GlossaryContext.Provider>
  );
}
