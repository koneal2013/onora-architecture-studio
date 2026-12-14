import React, { useEffect, useMemo, useState } from 'react';
import type {
  BlueprintEdgeSpec,
  BlueprintNodeSpec,
  IacGenerateResponse,
  IacStackId,
  StackProfile,
  StackProfileId,
} from '../types/game';
import { gameApi } from '../engine/apiClient';
import { tokenizeCode } from '../engine/codeHighlight';
import { IconCheck, IconClose, IconCode, IconCopy, IconRefresh } from './Icons';

export interface IacModalProps {
  missionId: string;
  missionTitle: string;
  stackProfileId: StackProfileId;
  stackProfiles: Record<StackProfileId, StackProfile>;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  inSolution: boolean;
  onChangeStackProfile: (profile: StackProfileId) => void;
  onClose: () => void;
}

const CODE_TABS: Array<{ id: IacStackId; label: string }> = [
  { id: 'go-service', label: 'Go Service' },
  { id: 'react-client', label: 'React Client' },
  { id: 'docker-caddy', label: 'Docker & Caddy' },
  { id: 'terraform', label: 'Terraform HCL' },
  { id: 'kubernetes', label: 'Kubernetes YAML' },
];

const PROFILE_ORDER: StackProfileId[] = [
  'onora-lightsail',
  'go-react-std',
  'aws',
  'gcp',
  'k8s-oss',
];

export function IacModal({
  missionId,
  missionTitle,
  stackProfileId,
  stackProfiles,
  nodes,
  edges,
  inSolution,
  onChangeStackProfile,
  onClose,
}: IacModalProps): React.ReactElement {
  const [selectedStack, setSelectedStack] = useState<IacStackId>('go-service');
  const [selectedProfile, setSelectedProfile] = useState<StackProfileId>(stackProfileId);
  const [data, setData] = useState<IacGenerateResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [retryToken, setRetryToken] = useState(0);

  useEffect(() => {
    setSelectedProfile(stackProfileId);
  }, [stackProfileId]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    gameApi
      .generateIac({
        stack: selectedStack,
        stackProfile: selectedProfile,
        missionId,
        nodes,
        edges,
      })
      .then((res) => {
        if (!cancelled) {
          setData(res);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Unable to generate architecture code');
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [selectedStack, selectedProfile, missionId, nodes, edges, retryToken]);

  const highlightedLines = useMemo(() => {
    if (!data?.result?.code) return [];
    return tokenizeCode(data.result.code, data.result.stack.language);
  }, [data]);

  const handleCopy = async () => {
    if (!data?.result?.code) return;
    try {
      await navigator.clipboard.writeText(data.result.code);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      // clipboard unavailable
    }
  };

  const handleProfileChange = (next: StackProfileId) => {
    setSelectedProfile(next);
    if (!inSolution) {
      onChangeStackProfile(next);
    }
  };

  const result = data?.result;

  return (
    <div
      className="studio-scrim"
      role="dialog"
      aria-modal="true"
      aria-label="Live Go, React, and Infrastructure Code"
      onClick={(ev) => {
        if (ev.target === ev.currentTarget) onClose();
      }}
    >
      <div className="studio-modal onora-enter">
        <div className="modal-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <IconCode size={22} style={{ color: 'var(--header-accent)' }} />
            <div>
              <div className="onora-kicker" style={{ color: 'var(--header-accent)' }}>
                BOARD-REACTIVE CODEGEN · {missionTitle}
              </div>
              <h2 className="onora-display-m" style={{ color: 'var(--header-text)', marginTop: 2 }}>
                Go, React &amp; Infrastructure Blueprints
              </h2>
            </div>
          </div>
          <button type="button" className="btn-header" aria-label="Close code viewer" onClick={onClose}>
            <IconClose size={16} />
          </button>
        </div>

        <div className="modal-body" style={{ gap: 'var(--space-4)' }}>
          {/* 5 Code Tabs + Stack Profile Selector */}
          <div
            style={{
              display: 'flex',
              flexWrap: 'wrap',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 'var(--space-3)',
            }}
          >
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }} role="tablist" aria-label="Code formats">
              {CODE_TABS.map((tab) => (
                <button
                  key={tab.id}
                  type="button"
                  role="tab"
                  aria-selected={selectedStack === tab.id}
                  className={selectedStack === tab.id ? 'btn-primary' : 'btn-ghost'}
                  onClick={() => setSelectedStack(tab.id)}
                >
                  {tab.label}
                </button>
              ))}
            </div>

            <label style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
              <span className="onora-kicker">STACK PROFILE</span>
              <select
                className="onora-select"
                value={selectedProfile}
                onChange={(ev) => handleProfileChange(ev.target.value as StackProfileId)}
              >
                {PROFILE_ORDER.map((id) => {
                  const prof = stackProfiles[id];
                  if (!prof) return null;
                  return (
                    <option key={id} value={id}>
                      {prof.name}
                    </option>
                  );
                })}
              </select>
            </label>
          </div>

          {error && (
            <div className="calibrated-notice">
              <span>{error}</span>
              <button
                type="button"
                className="btn-primary"
                onClick={() => setRetryToken((t) => t + 1)}
              >
                <IconRefresh size={13} />
                <span>Retry</span>
              </button>
            </div>
          )}

          {result && (
            <>
              {/* Metadata Bar */}
              <div
                style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))',
                  gap: 'var(--space-3)',
                }}
              >
                <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                  <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    {result.stack.label} · {result.stack.filename}
                  </div>
                  <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
                    {result.stack.whatIsStack}
                  </p>
                  <p className="onora-body-s" style={{ margin: '4px 0 0' }}>
                    {result.stack.stackNotes}
                  </p>
                </div>

                <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                  <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    {result.provider.stackName} · {result.resourceCount} nodes ·{' '}
                    {result.connectionCount} links
                  </div>
                  <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
                    {result.provider.whatIsProvider}
                  </p>
                  <div className="onora-mono" style={{ marginTop: 6, color: 'var(--muted)' }}>
                    {result.provider.providerPackage}
                  </div>
                </div>
              </div>

              {/* Deploy Command Bar */}
              <div
                style={{
                  display: 'flex',
                  flexWrap: 'wrap',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 'var(--space-2)',
                  padding: 'var(--space-2) var(--space-3)',
                  background: 'var(--card)',
                  border: '1px solid var(--border)',
                  borderRadius: 'var(--radius-control-web)',
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0 }}>
                  <span className="onora-kicker">DEPLOY / RUN</span>
                  <code className="onora-mono" style={{ color: 'var(--text)', overflowWrap: 'anywhere' }}>
                    {result.stack.deployCommand}
                  </code>
                </div>
                <button type="button" className="btn-primary" onClick={handleCopy}>
                  {copied ? <IconCheck size={14} /> : <IconCopy size={14} />}
                  <span>{copied ? 'Copied' : 'Copy Code'}</span>
                </button>
              </div>

              {/* Syntax-Highlighted Code Block with Line Numbers */}
              <div className="code-viewer-surface" style={{ maxHeight: '46dvh', padding: 'var(--space-3) 0' }}>
                {highlightedLines.map((tokens, lineIdx) => (
                  <div key={lineIdx} className="code-line">
                    <span className="code-line-num">{lineIdx + 1}</span>
                    <span style={{ whiteSpace: 'pre' }}>
                      {tokens.length === 0 ? ' ' : tokens.map((tok, ti) => (
                        <span key={ti} className={`tok-${tok.kind}`}>
                          {tok.text}
                        </span>
                      ))}
                    </span>
                  </div>
                ))}
              </div>
            </>
          )}

          {loading && !result && (
            <div className="onora-card" style={{ padding: 'var(--space-6)', textAlign: 'center' }}>
              <span className="onora-kicker">GENERATING ARCHITECTURE CODE…</span>
            </div>
          )}
        </div>

        <div className="modal-footer">
          <span className="onora-body-s">
            Generated live by the Go backend from your active topology, numeric knobs, and stack profile.
          </span>
          <button type="button" className="btn-ghost" onClick={onClose}>
            <span>Close</span>
          </button>
        </div>
      </div>
    </div>
  );
}

export default IacModal;
