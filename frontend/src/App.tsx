import React from 'react';

export function App(): React.ReactElement {
  return (
    <div className="studio-shell">
      <header className="studio-header">
        <img
          src="/onora-logo.png"
          alt="Onora"
          className="onora-plaque onora-plaque-sm"
        />
        <div>
          <div className="onora-kicker" style={{ color: 'var(--header-accent)' }}>
            ONORA ARCHITECTURE STUDIO
          </div>
          <h1
            className="onora-display-s"
            style={{ color: 'var(--header-text)', lineHeight: 1.1 }}
          >
            Go &amp; React System Design Workbench
          </h1>
        </div>
      </header>
      <main
        className="studio-workspace"
        style={{ alignItems: 'center', justifyContent: 'center', padding: 'var(--space-6)' }}
      >
        <section className="onora-card" style={{ padding: 'var(--space-6)', maxWidth: 520 }}>
          <div className="onora-kicker">SCAFFOLD READY</div>
          <h2 className="onora-display-m" style={{ marginTop: 'var(--space-2)' }}>
            Longer Life. Higher Purpose.
          </h2>
          <p className="onora-body" style={{ marginTop: 'var(--space-3)' }}>
            The Onora Architecture Studio scaffold is compiled and ready for the Go simulation
            engine and interactive React workspace modules.
          </p>
          <blockquote className="taylor-voice">
            Start with one clean path from member to PostgreSQL 16, measure latency honestly, and
            scale only the tier that actually bottlenecks.
            <span className="taylor-voice-byline">Taylor Reed · Longevity Coach</span>
          </blockquote>
        </section>
      </main>
    </div>
  );
}

export default App;
