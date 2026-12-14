import React, { useMemo, useRef, useState } from 'react';
import type {
  BlueprintEdgeSpec,
  BlueprintNodeSpec,
  MissionDefinition,
  SavedMissionDesign,
  StackProfileId,
  TrafficMix,
} from '../types/game';
import { gameApi } from '../engine/apiClient';
import {
  IconCheck,
  IconClose,
  IconCopy,
  IconDownload,
  IconShare,
  IconUpload,
} from './Icons';

export interface SnapshotModalProps {
  mission: MissionDefinition;
  stackProfile: StackProfileId;
  gridCols: number;
  gridRows: number;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  sandboxTraffic: TrafficMix;
  onImportDesign: (design: SavedMissionDesign) => void;
  onClose: () => void;
}

export function SnapshotModal({
  mission,
  stackProfile,
  gridCols,
  gridRows,
  nodes,
  edges,
  sandboxTraffic,
  onImportDesign,
  onClose,
}: SnapshotModalProps): React.ReactElement {
  const [title, setTitle] = useState(`${mission.code} · ${mission.title}`);
  const [shareUrl, setShareUrl] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [copiedKey, setCopiedKey] = useState<'url' | 'json' | null>(null);
  const [importText, setImportText] = useState('');
  const [notice, setNotice] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const exportPayload = useMemo<SavedMissionDesign>(
    () => ({
      missionId: mission.id,
      stackProfile,
      gridCols,
      gridRows,
      nodes,
      edges,
      sandboxTraffic,
      updatedAt: new Date().toISOString(),
    }),
    [mission.id, stackProfile, gridCols, gridRows, nodes, edges, sandboxTraffic],
  );

  const exportJson = useMemo(() => JSON.stringify(exportPayload, null, 2), [exportPayload]);

  const handleCopy = async (text: string, key: 'url' | 'json') => {
    try {
      await navigator.clipboard.writeText(text);
      setCopiedKey(key);
      window.setTimeout(() => setCopiedKey(null), 1800);
    } catch {
      setNotice('Clipboard access was denied by the browser.');
    }
  };

  const handleDownloadJson = () => {
    const blob = new Blob([exportJson], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `onora-${mission.id}-architecture.json`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  };

  const handleCreateShareLink = async () => {
    setCreating(true);
    setNotice(null);
    try {
      const res = await gameApi.createSnapshot({
        title: title.trim() || `${mission.code} · ${mission.title}`,
        missionId: mission.id,
        stackProfile,
        gridCols,
        gridRows,
        nodes,
        edges,
        sandboxTraffic,
      });
      const fullUrl =
        typeof window !== 'undefined'
          ? `${window.location.origin}${window.location.pathname}?snapshot=${encodeURIComponent(res.id)}`
          : res.sharePath;
      setShareUrl(fullUrl);
    } catch (err) {
      setNotice(
        err instanceof Error
          ? err.message
          : 'Unable to save shareable snapshot on the Go backend.',
      );
    } finally {
      setCreating(false);
    }
  };

  const parseAndImport = (rawText: string) => {
    setNotice(null);
    try {
      const parsed = JSON.parse(rawText) as Partial<SavedMissionDesign>;
      if (!parsed || typeof parsed !== 'object') {
        setNotice('Imported file must contain a JSON object.');
        return;
      }
      if (!Array.isArray(parsed.nodes) || !Array.isArray(parsed.edges)) {
        setNotice('JSON snapshot must include "nodes" and "edges" arrays.');
        return;
      }
      const nextDesign: SavedMissionDesign = {
        missionId: typeof parsed.missionId === 'string' && parsed.missionId ? parsed.missionId : mission.id,
        stackProfile: parsed.stackProfile ?? stackProfile,
        gridCols: typeof parsed.gridCols === 'number' ? parsed.gridCols : gridCols,
        gridRows: typeof parsed.gridRows === 'number' ? parsed.gridRows : gridRows,
        nodes: parsed.nodes,
        edges: parsed.edges,
        sandboxTraffic: parsed.sandboxTraffic,
      };
      onImportDesign(nextDesign);
      onClose();
    } catch {
      setNotice('Invalid JSON syntax. Verify the file or pasted snapshot and try again.');
    }
  };

  const handleFileChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = () => {
      const content = typeof reader.result === 'string' ? reader.result : '';
      setImportText(content);
      parseAndImport(content);
    };
    reader.readAsText(file);
  };

  return (
    <div
      className="studio-scrim"
      role="dialog"
      aria-modal="true"
      aria-label="Share and Snapshot Architecture"
      onClick={(ev) => {
        if (ev.target === ev.currentTarget) onClose();
      }}
    >
      <div className="studio-modal onora-enter" style={{ width: 'min(760px, 100%)' }}>
        <div className="modal-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <IconShare size={20} style={{ color: 'var(--header-accent)' }} />
            <div>
              <div className="onora-kicker" style={{ color: 'var(--header-accent)' }}>
                PERSISTENCE &amp; COLLABORATION
              </div>
              <h2 className="onora-display-m" style={{ color: 'var(--header-text)', marginTop: 2 }}>
                Share Link &amp; JSON Snapshots
              </h2>
            </div>
          </div>
          <button type="button" className="btn-header" aria-label="Close snapshot modal" onClick={onClose}>
            <IconClose size={16} />
          </button>
        </div>

        <div className="modal-body">
          {notice && (
            <div className="calibrated-notice">
              <span>{notice}</span>
              <button type="button" className="btn-ghost" onClick={() => setNotice(null)}>
                Dismiss
              </button>
            </div>
          )}

          {/* Shareable Snapshot Link */}
          <section className="onora-card" style={{ padding: 'var(--space-4)', display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
            <div>
              <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                CREATE SHAREABLE SNAPSHOT LINK
              </div>
              <p className="onora-body-s" style={{ margin: '4px 0 0' }}>
                Saves an immutable snapshot on the Go backend and returns a direct{' '}
                <code className="onora-mono">?snapshot=&lt;id&gt;</code> URL.
              </p>
            </div>

            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 'var(--space-2)' }}>
              <input
                type="text"
                className="onora-input"
                style={{ flex: '1 1 240px' }}
                value={title}
                aria-label="Snapshot title"
                onChange={(ev) => setTitle(ev.target.value)}
                placeholder="Snapshot title"
              />
              <button
                type="button"
                className="btn-primary"
                disabled={creating}
                onClick={handleCreateShareLink}
              >
                <IconShare size={14} />
                <span>{creating ? 'Creating…' : 'Create Share Link'}</span>
              </button>
            </div>

            {shareUrl && (
              <div
                style={{
                  display: 'flex',
                  flexWrap: 'wrap',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  padding: '8px 12px',
                  background: 'var(--bg)',
                  border: '1px solid var(--accent-line)',
                  borderRadius: 'var(--radius-control-web)',
                }}
              >
                <code className="onora-mono" style={{ overflowWrap: 'anywhere', color: 'var(--text)' }}>
                  {shareUrl}
                </code>
                <button
                  type="button"
                  className="btn-primary"
                  onClick={() => handleCopy(shareUrl, 'url')}
                >
                  {copiedKey === 'url' ? <IconCheck size={14} /> : <IconCopy size={14} />}
                  <span>{copiedKey === 'url' ? 'Copied URL' : 'Copy Link'}</span>
                </button>
              </div>
            )}
          </section>

          {/* JSON Export */}
          <section className="onora-card" style={{ padding: 'var(--space-4)', display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
            <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div>
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  EXPORT CURRENT TOPOLOGY (JSON)
                </div>
                <span className="onora-body-s">
                  {nodes.length} components · {edges.length} links · {gridCols}×{gridRows} floor
                </span>
              </div>
              <div style={{ display: 'flex', gap: 'var(--space-2)' }}>
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() => handleCopy(exportJson, 'json')}
                >
                  {copiedKey === 'json' ? <IconCheck size={14} /> : <IconCopy size={14} />}
                  <span>{copiedKey === 'json' ? 'Copied JSON' : 'Copy JSON'}</span>
                </button>
                <button type="button" className="btn-primary" onClick={handleDownloadJson}>
                  <IconDownload size={14} />
                  <span>Download .json</span>
                </button>
              </div>
            </div>
          </section>

          {/* JSON Import */}
          <section className="onora-card" style={{ padding: 'var(--space-4)', display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
            <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div>
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  IMPORT TOPOLOGY SNAPSHOT
                </div>
                <span className="onora-body-s">
                  Upload a saved <code className="onora-mono">.json</code> file or paste snapshot JSON below.
                </span>
              </div>
              <div>
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="application/json,.json"
                  style={{ display: 'none' }}
                  onChange={handleFileChange}
                />
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() => fileInputRef.current?.click()}
                >
                  <IconUpload size={14} />
                  <span>Upload .json File</span>
                </button>
              </div>
            </div>

            <textarea
              rows={5}
              className="onora-textarea onora-mono"
              value={importText}
              onChange={(ev) => setImportText(ev.target.value)}
              placeholder='Paste exported JSON snapshot ({ "missionId": "L1", "nodes": [...], "edges": [...] })'
            />

            <div>
              <button
                type="button"
                className="btn-primary"
                disabled={importText.trim().length === 0}
                onClick={() => parseAndImport(importText)}
              >
                <span>Load Snapshot onto Board</span>
              </button>
            </div>
          </section>
        </div>

        <div className="modal-footer">
          <span className="onora-body-s">Zero browser cookies — designs save to Go server JSON + localStorage mirror.</span>
          <button type="button" className="btn-ghost" onClick={onClose}>
            <span>Close</span>
          </button>
        </div>
      </div>
    </div>
  );
}

export default SnapshotModal;
