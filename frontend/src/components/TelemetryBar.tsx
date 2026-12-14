import React, { useEffect, useRef, useState } from 'react';
import type {
  MissionDefinition,
  SimulationState,
  StackProfile,
  StackProfileId,
  ThemeMode,
} from '../types/game';
import { formatHourlyCost, statusTokens } from '../theme/onoraTokens';
import {
  IconBook,
  IconChart,
  IconCode,
  IconHelp,
  IconMoon,
  IconPause,
  IconPlay,
  IconShare,
  IconSoundOff,
  IconSoundOn,
  IconSun,
  IconTools,
  IconUndo,
  IconZap,
} from './Icons';

export interface TelemetryBarProps {
  mission: MissionDefinition;
  state: SimulationState;
  stackProfiles: Record<StackProfileId, StackProfile>;
  soundEnabled: boolean;
  theme: ThemeMode;
  showTriangleOverlay: boolean;
  isSyllabusOpen: boolean;
  isIacOpen: boolean;
  isLessonRailOpen: boolean;
  inSolution: boolean;
  canUndo: boolean;
  onToggleLessonRail: () => void;
  onToggleTriangleOverlay: () => void;
  onChangeStack: (stack: StackProfileId) => void;
  onToggleRunning: () => void;
  onChangeSpeed: (speed: 1 | 2 | 4) => void;
  onToggleSound: () => void;
  onToggleTheme: () => void;
  onOpenCampaign: () => void;
  onOpenIac: () => void;
  onOpenDebrief: () => void;
  onOpenSnapshots: () => void;
  onToggleChaos: () => void;
  onToggleSolution: () => void;
  onUndo: () => void;
}

const STACK_ORDER: StackProfileId[] = [
  'onora-lightsail',
  'go-react-std',
  'aws',
  'gcp',
  'k8s-oss',
];

function formatCompactInt(value: number): string {
  if (!Number.isFinite(value)) return '—';
  return Math.round(value).toLocaleString('en-US', {
    notation: value >= 10000 ? 'compact' : 'standard',
  });
}

export function TelemetryBar(props: TelemetryBarProps): React.ReactElement {
  const { state, mission, inSolution, theme, stackProfiles } = props;
  const stats = state.telemetry;
  const [openMenu, setOpenMenu] = useState<'metrics' | 'tools' | null>(null);
  const headerRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    if (!openMenu) return;
    const onPointerDown = (event: PointerEvent) => {
      if (headerRef.current && !headerRef.current.contains(event.target as Node)) {
        setOpenMenu(null);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.stopPropagation();
        setOpenMenu(null);
      }
    };
    document.addEventListener('pointerdown', onPointerDown, true);
    window.addEventListener('keydown', onKeyDown, true);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown, true);
      window.removeEventListener('keydown', onKeyDown, true);
    };
  }, [openMenu]);

  const hasBudget = mission.act !== 'sandbox' && mission.budgetPerHour > 0 && mission.budgetPerHour < 9000;
  const overBudget = hasBudget && stats.costPerHour > mission.budgetPerHour;
  const hasSpeedSample = stats.totalCompleted > 0 || stats.deliveredQps > 0;
  const hasTraffic = stats.incomingQps > 0;
  const isLightMode = theme === 'light';
  const st = statusTokens[theme];
  // Header is always Dark Forest surface, so header status accents must always use dark-surface tokens for WCAG AA contrast.
  const headerStatus = statusTokens.dark;
  const uptimeColor = hasTraffic
    ? stats.availabilityPct >= 98
      ? headerStatus.success
      : stats.availabilityPct >= 94
        ? headerStatus.warning
        : headerStatus.danger
    : undefined;
  const costSummary = hasBudget
    ? `${formatHourlyCost(stats.costPerHour).replace('/hr', '')}/${formatHourlyCost(mission.budgetPerHour)}`
    : formatHourlyCost(stats.costPerHour);

  const flowLegend: Array<{ label: string; color: string; dashed?: boolean }> = [
    { label: 'Free flowing · under 65% load', color: st.success },
    { label: 'Busy · 65% to 89% load', color: st.warning },
    { label: 'Congested · 90% or degraded', color: st.danger },
    { label: 'No traffic on link', color: 'var(--muted)' },
    { label: 'Connection down or severed', color: st.danger, dashed: true },
  ];

  const invokeFromMenu = (fn: () => void) => () => {
    setOpenMenu(null);
    fn();
  };

  const orderedStacks = STACK_ORDER.map((id) => stackProfiles[id]).filter(Boolean);

  return (
    <header ref={headerRef} className="studio-header">
      <div className="header-brand">
        <img
          src="/onora-logo.png"
          alt="Onora"
          className="onora-plaque onora-plaque-sm"
        />
        <div className="header-brand-title">
          <span className="header-brand-kicker">ONORA ARCHITECTURE STUDIO</span>
          <span className="header-brand-name">Go &amp; React Workbench</span>
        </div>
      </div>

      <nav className="header-nav-group" aria-label="Studio sections">
        <button
          type="button"
          className="btn-header"
          onClick={props.onOpenCampaign}
          aria-expanded={props.isSyllabusOpen}
        >
          <IconBook size={15} />
          <span>Lessons</span>
        </button>

        <button
          type="button"
          className="btn-header"
          onClick={props.onOpenIac}
          aria-expanded={props.isIacOpen}
          title="View Go, React, Docker, Terraform, and Kubernetes code for this architecture"
        >
          <IconCode size={15} />
          <span>Code &amp; IaC</span>
        </button>

        {!props.isLessonRailOpen && (
          <button
            type="button"
            className="btn-header"
            onClick={props.onToggleLessonRail}
          >
            <span>{inSolution ? 'Why It Works' : 'Open Lesson'}</span>
          </button>
        )}
      </nav>

      <button
        type="button"
        className="header-metrics-btn"
        aria-expanded={openMenu === 'metrics'}
        aria-label="Explain live telemetry numbers"
        onClick={() => setOpenMenu((cur) => (cur === 'metrics' ? null : 'metrics'))}
      >
        <span className="header-metric-item">
          <span className="header-metric-label">Traffic</span>
          <span className="header-metric-value">
            {hasTraffic
              ? `${formatCompactInt(stats.deliveredQps)}/${formatCompactInt(stats.incomingQps)}`
              : '—'}
          </span>
        </span>

        <span aria-hidden="true" style={{ color: 'var(--header-muted)' }}>·</span>

        <span className="header-metric-item">
          <span className="header-metric-label">p99</span>
          <span className="header-metric-value">
            {hasSpeedSample ? `${Math.round(stats.p99LatencyMs)}ms` : '—'}
          </span>
        </span>

        <span aria-hidden="true" style={{ color: 'var(--header-muted)' }}>·</span>

        <span className="header-metric-item">
          <span className="header-metric-label">Uptime</span>
          <span
            className="header-metric-value"
            style={uptimeColor ? { color: uptimeColor } : undefined}
          >
            {hasTraffic ? `${stats.availabilityPct.toFixed(1)}%` : '—'}
          </span>
        </span>

        <span aria-hidden="true" style={{ color: 'var(--header-muted)' }}>·</span>

        <span className="header-metric-item">
          <span className="header-metric-label">Cost</span>
          <span
            className="header-metric-value"
            style={overBudget ? { color: headerStatus.danger } : undefined}
          >
            {costSummary}
          </span>
        </span>

        <IconHelp size={14} style={{ color: 'var(--header-accent)' }} />
      </button>

      {openMenu === 'metrics' && (
        <div
          role="dialog"
          aria-label="Live telemetry guide"
          className="header-popover header-popover-metrics onora-enter"
        >
          <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
            LIVE TELEMETRY GUIDE
          </div>
          <h2 className="onora-display-s" style={{ marginTop: 4, marginBottom: 'var(--space-3)' }}>
            Reading the Clinic Numbers
          </h2>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)', font: 'var(--body-s)' }}>
            <p style={{ margin: 0 }}>
              <strong>Traffic</strong> · {formatCompactInt(stats.deliveredQps)} handled out of{' '}
              {formatCompactInt(stats.incomingQps)} arriving each second. Check unlinked or saturated
              tiers if requests drop.
            </p>
            <div
              style={{
                padding: 'var(--space-2) var(--space-3)',
                background: 'var(--bg)',
                border: '1px solid var(--border)',
                borderRadius: 'var(--radius-control-web)',
              }}
            >
              <div className="onora-kicker" style={{ marginBottom: 6 }}>
                LINK CONGESTION KEY
              </div>
              {flowLegend.map((item) => (
                <div
                  key={item.label}
                  style={{ display: 'flex', alignItems: 'center', gap: 10, padding: '3px 0' }}
                >
                  <span
                    aria-hidden="true"
                    style={{
                      width: 28,
                      borderTop: `3px ${item.dashed ? 'dashed' : 'solid'} ${item.color}`,
                      flex: 'none',
                    }}
                  />
                  <span>{item.label}</span>
                </div>
              ))}
              <p style={{ margin: '6px 0 0', color: 'var(--muted)' }}>
                If only the receiving tip turns copper or brick, inspect the destination component.
              </p>
            </div>
            <p style={{ margin: 0 }}>
              <strong>p99 Speed</strong> · 99 of 100 clinic responses complete within this latency.
            </p>
            <p style={{ margin: 0 }}>
              <strong>Uptime</strong> · Share of legitimate requests succeeding in the model (leaked
              abuse probes reduce this score).
            </p>
            <p style={{ margin: 0 }}>
              <strong>Cost/hr</strong> · {formatHourlyCost(stats.costPerHour)} modeled hourly spend
              {hasBudget ? ` against a ${formatHourlyCost(mission.budgetPerHour)} cap.` : '.'}
            </p>
          </div>
        </div>
      )}

      <div className="header-actions">
        <button
          type="button"
          className="btn-header"
          onClick={props.onToggleRunning}
          aria-label={state.running ? 'Pause simulation' : 'Resume simulation'}
          title={state.running ? 'Pause simulation (Space)' : 'Resume simulation (Space)'}
        >
          {state.running ? <IconPause size={15} /> : <IconPlay size={15} />}
        </button>

        <button
          type="button"
          className="btn-header"
          disabled={!props.canUndo}
          onClick={props.onUndo}
          aria-label="Undo last edit"
          title="Undo last edit (Cmd/Ctrl+Z)"
        >
          <IconUndo size={15} />
        </button>

        <button
          type="button"
          className="btn-header"
          onClick={props.onToggleTheme}
          aria-pressed={!isLightMode}
          aria-label={
            isLightMode
              ? 'Light Cream active — switch to Dark Forest'
              : 'Dark Forest active — switch to Light Cream'
          }
          title={isLightMode ? 'Switch to Dark Forest theme' : 'Switch to Light Cream theme'}
        >
          {isLightMode ? <IconSun size={15} /> : <IconMoon size={15} />}
        </button>

        <button
          type="button"
          className="btn-header"
          aria-expanded={openMenu === 'tools'}
          aria-label="Workspace tools and settings"
          onClick={() => setOpenMenu((cur) => (cur === 'tools' ? null : 'tools'))}
        >
          <IconTools size={15} />
          <span>Tools</span>
        </button>

        <button
          type="button"
          className="btn-header btn-header-accent"
          onClick={props.onToggleSolution}
        >
          <span>{inSolution ? 'Try It Yourself' : 'Show Solution'}</span>
        </button>
      </div>

      {openMenu === 'tools' && (
        <div
          role="dialog"
          aria-label="Tools and workspace settings"
          className="header-popover header-popover-tools onora-enter"
        >
          <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
            STUDIO TOOLS
          </div>

          <div className="tools-menu-list">
            <button
              type="button"
              className="tools-menu-row"
              onClick={invokeFromMenu(props.onToggleChaos)}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                <IconZap size={15} />
                <span>Stress Tests</span>
              </span>
              <span className="onora-mono" style={{ color: 'var(--muted)' }}>
                {state.activeChaos.length > 0 ? `${state.activeChaos.length} active` : 'Deck'}
              </span>
            </button>

            <button
              type="button"
              className="tools-menu-row"
              onClick={invokeFromMenu(props.onToggleTriangleOverlay)}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                <IconChart size={15} />
                <span>{props.showTriangleOverlay ? 'Hide' : 'Show'} Health Radar</span>
              </span>
              <span className="onora-pill onora-pill-accent">
                Grade {stats.overallGrade}
              </span>
            </button>

            <button
              type="button"
              className="tools-menu-row"
              onClick={invokeFromMenu(props.onOpenDebrief)}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                <IconBook size={15} />
                <span>Debrief Report</span>
              </span>
              <span className="onora-kicker">Inspect</span>
            </button>

            <button
              type="button"
              className="tools-menu-row"
              onClick={invokeFromMenu(props.onOpenSnapshots)}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                <IconShare size={15} />
                <span>Share / Snapshots</span>
              </span>
              <span className="onora-kicker">JSON · URL</span>
            </button>

            <label className="tools-field-row">
              <span>Stack Profile</span>
              <select
                className="onora-select"
                disabled={inSolution}
                value={state.stackProfile}
                onChange={(event) => props.onChangeStack(event.target.value as StackProfileId)}
              >
                {orderedStacks.map((profile) => (
                  <option key={profile.id} value={profile.id}>
                    {profile.name}
                  </option>
                ))}
              </select>
            </label>
            {inSolution && (
              <p className="onora-body-s" style={{ margin: 0 }}>
                Switch stack profiles from your own build.
              </p>
            )}

            <label className="tools-field-row">
              <span>Playback Speed</span>
              <select
                className="onora-select"
                value={state.speed}
                onChange={(event) =>
                  props.onChangeSpeed(Number(event.target.value) as 1 | 2 | 4)
                }
              >
                <option value={1}>1×</option>
                <option value={2}>2×</option>
                <option value={4}>4×</option>
              </select>
            </label>

            <button
              type="button"
              className="tools-menu-row"
              onClick={props.onToggleTheme}
              aria-pressed={!isLightMode}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                {isLightMode ? <IconSun size={15} /> : <IconMoon size={15} />}
                <span>Surface Theme</span>
              </span>
              <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
                {isLightMode ? 'Cream' : 'Forest'}
              </span>
            </button>

            <button
              type="button"
              className="tools-menu-row"
              onClick={props.onToggleSound}
              aria-pressed={props.soundEnabled}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
                {props.soundEnabled ? <IconSoundOn size={15} /> : <IconSoundOff size={15} />}
                <span>Studio Audio</span>
              </span>
              <span className="onora-kicker">
                {props.soundEnabled ? 'On' : 'Muted'}
              </span>
            </button>
          </div>
        </div>
      )}
    </header>
  );
}

export default TelemetryBar;
