package curriculum

import (
	"fmt"
	"html"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

// RenderPlaybookHTML renders a standalone, print-ready HTML document styled strictly
// with Onora Design System Cream/Forest/Gold tokens and Cormorant/Lora/Montserrat/IBM Plex Mono typography.
func RenderPlaybookHTML(pb model.LessonPlaybook) string {
	var b strings.Builder

	b.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n")
	b.WriteString("<meta charset=\"utf-8\" />\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" />\n")
	b.WriteString(fmt.Sprintf("<title>Onora Study Playbook · %s %s</title>\n", html.EscapeString(pb.Code), html.EscapeString(pb.Title)))
	b.WriteString("<link rel=\"preconnect\" href=\"https://fonts.googleapis.com\" />\n")
	b.WriteString("<link rel=\"preconnect\" href=\"https://fonts.gstatic.com\" crossorigin />\n")
	b.WriteString("<link href=\"https://fonts.googleapis.com/css2?family=Cormorant+Garamond:wght@500;600&family=IBM+Plex+Mono:wght@400;500&family=Lora:ital,wght@0,400;1,400&family=Montserrat:wght@500;600;700&display=swap\" rel=\"stylesheet\" />\n")
	b.WriteString("<style>\n")
	b.WriteString(`:root {
  --bg: #F6F1E7;
  --card: #FFFFFF;
  --text: #13241C;
  --muted: #6E7D6F;
  --accent: #B8932E;
  --on-accent: #13241C;
  --border: #E6E2D2;
  --track: #E3E7DC;
  --accent-soft: rgba(184, 147, 46, 0.10);
  --accent-line: rgba(184, 147, 46, 0.30);
  --header-bg: #13241C;
  --header-text: #EFE7D3;
  --header-muted: #9DAE9E;
  --header-accent: #C9A24A;
  --success: #38714E;
  --warning: #9E5A1C;
  --danger: #A23A2C;
  --info: #4A6B8C;
  --font-display: "Cormorant Garamond", Georgia, serif;
  --font-body: "Lora", Georgia, serif;
  --font-ui: "Montserrat", "Helvetica Neue", sans-serif;
  --font-mono: "IBM Plex Mono", ui-monospace, monospace;
}
* { box-sizing: border-box; }
body {
  margin: 0;
  background: var(--bg);
  color: var(--text);
  font: 400 14px/1.6 var(--font-body);
  -webkit-font-smoothing: antialiased;
}
.hero {
  background: var(--header-bg);
  color: var(--header-text);
  padding: 28px 36px;
  border-bottom: 1px solid #223A2B;
}
.hero-inner, .page {
  max-width: 920px;
  margin: 0 auto;
}
.kicker {
  font: 700 10px/1.2 var(--font-ui);
  letter-spacing: 1.4px;
  text-transform: uppercase;
  color: var(--header-accent);
  margin: 0 0 8px 0;
}
.hero h1 {
  font: 600 34px/1.12 var(--font-display);
  margin: 0 0 8px 0;
  color: var(--header-text);
}
.hero .subtitle {
  margin: 0 0 14px 0;
  color: var(--header-muted);
  font: 400 15px/1.5 var(--font-body);
}
.flow-pill {
  display: inline-block;
  padding: 8px 12px;
  border-radius: 8px;
  background: #1A3026;
  border: 1px solid rgba(201, 162, 74, 0.30);
  color: var(--header-text);
  font: 400 12px/1.45 var(--font-mono);
}
.page {
  padding: 28px 36px 48px 36px;
}
.section {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 20px 24px;
  margin-bottom: 18px;
  break-inside: avoid;
}
.section-kicker {
  font: 700 10px/1.2 var(--font-ui);
  letter-spacing: 1.4px;
  text-transform: uppercase;
  color: var(--muted);
  margin: 0 0 6px 0;
}
h2 {
  font: 600 24px/1.18 var(--font-display);
  margin: 0 0 12px 0;
  color: var(--text);
}
pre {
  margin: 10px 0 0 0;
  padding: 14px 16px;
  background: #13241C;
  color: #EFE7D3;
  border-radius: 8px;
  border: 1px solid #223A2B;
  font: 400 12px/1.55 var(--font-mono);
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-word;
}
code {
  font-family: var(--font-mono);
  font-size: 0.9em;
  background: var(--accent-soft);
  padding: 1px 5px;
  border-radius: 4px;
}
pre code {
  background: transparent;
  padding: 0;
}
.reality-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
}
.reality-card {
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 12px 14px;
}
.reality-card h3 {
  font: 700 10px/1.2 var(--font-ui);
  letter-spacing: 1.2px;
  text-transform: uppercase;
  color: var(--accent);
  margin: 0 0 6px 0;
}
.reality-card.caveat h3 {
  color: var(--warning);
}
ul, ol {
  margin: 6px 0 0 0;
  padding-left: 20px;
}
li {
  margin-bottom: 6px;
}
.lead {
  font-weight: 600;
  color: var(--text);
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
th {
  text-align: left;
  font: 700 10px/1.2 var(--font-ui);
  letter-spacing: 1.2px;
  text-transform: uppercase;
  color: var(--muted);
  border-bottom: 1px solid var(--border);
  padding: 8px 10px 8px 0;
}
td {
  vertical-align: top;
  padding: 10px 10px 10px 0;
  border-bottom: 1px solid var(--border);
}
tr:last-child td {
  border-bottom: none;
}
.qa-item {
  border-top: 1px solid var(--border);
  padding-top: 12px;
  margin-top: 12px;
}
.qa-item:first-of-type {
  border-top: none;
  padding-top: 0;
  margin-top: 0;
}
.qa-q {
  font: 600 15px/1.4 var(--font-body);
  color: var(--text);
  margin: 0 0 4px 0;
}
.qa-a {
  margin: 0 0 6px 0;
}
.soundbite {
  border-left: 3px solid var(--accent);
  background: var(--accent-soft);
  padding: 14px 18px;
  border-radius: 0 8px 8px 0;
  font: 400 15px/1.55 var(--font-body);
}
.footer {
  text-align: center;
  color: var(--muted);
  font: 600 10px/1.4 var(--font-ui);
  letter-spacing: 1.2px;
  text-transform: uppercase;
  margin-top: 24px;
}
@media print {
  body { background: #FFFFFF; }
  .hero { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  pre { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .page { padding: 18px 0; }
  .section { box-shadow: none; page-break-inside: avoid; }
}
@media (max-width: 720px) {
  .reality-grid { grid-template-columns: 1fr; }
  .hero, .page { padding: 20px; }
}
`)
	b.WriteString("</style>\n</head>\n<body>\n")

	// Dark Forest Brand Lockup Header
	b.WriteString("<header class=\"hero\"><div class=\"hero-inner\">\n")
	b.WriteString(fmt.Sprintf("<p class=\"kicker\">Onora Architecture Studio · Study Playbook %s</p>\n", html.EscapeString(pb.Code)))
	b.WriteString(fmt.Sprintf("<h1>%s</h1>\n", html.EscapeString(pb.Title)))
	b.WriteString(fmt.Sprintf("<p class=\"subtitle\">%s</p>\n", html.EscapeString(pb.Subtitle)))
	b.WriteString(fmt.Sprintf("<div class=\"flow-pill\">%s</div>\n", html.EscapeString(pb.ArchitectureFlow)))
	b.WriteString("</div></header>\n")

	b.WriteString("<main class=\"page\">\n")

	// Section 1: Topology & Real-World Code
	b.WriteString("<section class=\"section\">\n")
	b.WriteString("<p class=\"section-kicker\">Page 1 · Architecture Topology</p>\n")
	b.WriteString("<h2>Production Topology Diagram</h2>\n")
	b.WriteString(fmt.Sprintf("<pre><code>%s</code></pre>\n", html.EscapeString(pb.TopologyDiagram)))
	b.WriteString("</section>\n")

	b.WriteString("<section class=\"section\">\n")
	b.WriteString(fmt.Sprintf("<p class=\"section-kicker\">Idiomatic %s Anchor</p>\n", html.EscapeString(strings.ToUpper(string(pb.RealWorldSnippet.Language)))))
	b.WriteString(fmt.Sprintf("<h2>%s</h2>\n", html.EscapeString(pb.RealWorldSnippet.Title)))
	b.WriteString(fmt.Sprintf("<pre><code>%s</code></pre>\n", html.EscapeString(pb.RealWorldSnippet.Code)))
	b.WriteString("</section>\n")

	// Section 2: Board vs Onora Production Reality
	b.WriteString("<section class=\"section\">\n")
	b.WriteString("<p class=\"section-kicker\">Mental Model Calibration</p>\n")
	b.WriteString("<h2>Board vs. Onora Production Reality</h2>\n")
	b.WriteString("<div class=\"reality-grid\">\n")
	b.WriteString(fmt.Sprintf("<div class=\"reality-card\"><h3>What the Board Shows</h3><p>%s</p></div>\n", renderInlineMarkup(pb.SimulatorVsProd.BoardShows)))
	b.WriteString(fmt.Sprintf("<div class=\"reality-card\"><h3>Onora Production Reality</h3><p>%s</p></div>\n", renderInlineMarkup(pb.SimulatorVsProd.ProdReality)))
	b.WriteString(fmt.Sprintf("<div class=\"reality-card caveat\"><h3>Biggest Production Caveat</h3><p>%s</p></div>\n", renderInlineMarkup(pb.SimulatorVsProd.BiggestCaveat)))
	b.WriteString("</div>\n</section>\n")

	// Section 3: Straight Answers & Zero-Downtime Runbook
	writeBulletSection(&b, "Core Architecture Answers", "Straight Answers", pb.StraightAnswer)
	writeBulletSection(&b, "Page 2 · Operations", "Zero-Downtime Migration & Production Runbook", pb.OperationalSteps)

	// Section 4: Trade-Off Decision Matrix
	if len(pb.TradeoffTable) > 0 {
		b.WriteString("<section class=\"section\">\n")
		b.WriteString("<p class=\"section-kicker\">Design Decisions</p>\n")
		b.WriteString("<h2>Trade-Off Decision Matrix</h2>\n")
		b.WriteString("<table><thead><tr><th>Option</th><th>When It Wins</th><th>Watch Out For</th></tr></thead><tbody>\n")
		for _, row := range pb.TradeoffTable {
			b.WriteString(fmt.Sprintf("<tr><td class=\"lead\">%s</td><td>%s</td><td>%s</td></tr>\n",
				renderInlineMarkup(row.Option),
				renderInlineMarkup(row.WhenItWins),
				renderInlineMarkup(row.WatchOut),
			))
		}
		b.WriteString("</tbody></table>\n</section>\n")
	}

	// Section 5: Capacity Math & Rules of Thumb
	if len(pb.CapacityMath) > 0 || len(pb.RulesOfThumb) > 0 {
		b.WriteString("<section class=\"section\">\n")
		b.WriteString("<p class=\"section-kicker\">Back-of-the-Envelope Sizing</p>\n")
		b.WriteString("<h2>Capacity Math &amp; Engineering Rules of Thumb</h2>\n")
		if len(pb.CapacityMath) > 0 {
			b.WriteString("<ul>\n")
			for _, line := range pb.CapacityMath {
				b.WriteString(fmt.Sprintf("<li>%s</li>\n", renderInlineMarkup(line)))
			}
			b.WriteString("</ul>\n")
		}
		if len(pb.RulesOfThumb) > 0 {
			b.WriteString("<ul>\n")
			for _, line := range pb.RulesOfThumb {
				b.WriteString(fmt.Sprintf("<li>%s</li>\n", renderInlineMarkup(line)))
			}
			b.WriteString("</ul>\n")
		}
		b.WriteString("</section>\n")
	}

	// Section 6: Scale Boundaries & Failure Modes
	writeBulletSection(&b, "Evolution Triggers", "Scale Boundaries", pb.ScaleBoundaries)

	if len(pb.FailureModes) > 0 {
		b.WriteString("<section class=\"section\">\n")
		b.WriteString("<p class=\"section-kicker\">Page 3 · Reliability &amp; Failure Modes</p>\n")
		b.WriteString("<h2>Failure Modes &amp; Guardrails</h2>\n")
		b.WriteString("<table><thead><tr><th>Failure Mode</th><th>Production Guardrail</th></tr></thead><tbody>\n")
		for _, fm := range pb.FailureModes {
			b.WriteString(fmt.Sprintf("<tr><td class=\"lead\">%s</td><td>%s</td></tr>\n",
				renderInlineMarkup(fm.Failure),
				renderInlineMarkup(fm.Guardrail),
			))
		}
		b.WriteString("</tbody></table>\n</section>\n")
	}

	// Section 7: Staff Go & React Interview Q&A
	if len(pb.InterviewQA) > 0 {
		b.WriteString("<section class=\"section\">\n")
		b.WriteString("<p class=\"section-kicker\">Staff Interview Preparation</p>\n")
		b.WriteString("<h2>Staff Go &amp; React Interview Q&amp;A</h2>\n")
		for _, qa := range pb.InterviewQA {
			b.WriteString("<div class=\"qa-item\">\n")
			b.WriteString(fmt.Sprintf("<p class=\"qa-q\">%s</p>\n", renderInlineMarkup(qa.Question)))
			b.WriteString(fmt.Sprintf("<p class=\"qa-a\">%s</p>\n", renderInlineMarkup(qa.ShortAnswer)))
			if len(qa.KeyPoints) > 0 {
				b.WriteString("<ul>\n")
				for _, kp := range qa.KeyPoints {
					b.WriteString(fmt.Sprintf("<li>%s</li>\n", renderInlineMarkup(kp)))
				}
				b.WriteString("</ul>\n")
			}
			b.WriteString("</div>\n")
		}
		b.WriteString("</section>\n")
	}

	// Section 8: Interview Soundbite
	if pb.InterviewSoundbite != "" {
		b.WriteString("<section class=\"section\">\n")
		b.WriteString("<p class=\"section-kicker\">Closing Summary</p>\n")
		b.WriteString("<h2>Interview Soundbite</h2>\n")
		b.WriteString(fmt.Sprintf("<div class=\"soundbite\">%s</div>\n", renderInlineMarkup(pb.InterviewSoundbite)))
		b.WriteString("</section>\n")
	}

	b.WriteString("<p class=\"footer\">Onora Architecture Studio · Longer Life. Higher Purpose.</p>\n")
	b.WriteString("</main>\n</body>\n</html>\n")
	return b.String()
}

func writeBulletSection(b *strings.Builder, kicker, heading string, bullets []model.LessonGuideBullet) {
	if len(bullets) == 0 {
		return
	}
	b.WriteString("<section class=\"section\">\n")
	b.WriteString(fmt.Sprintf("<p class=\"section-kicker\">%s</p>\n", html.EscapeString(kicker)))
	b.WriteString(fmt.Sprintf("<h2>%s</h2>\n", html.EscapeString(heading)))
	b.WriteString("<ul>\n")
	for _, item := range bullets {
		b.WriteString("<li><span class=\"lead\">")
		b.WriteString(renderInlineMarkup(item.Lead))
		b.WriteString("</span>")
		if len(item.Details) > 0 {
			b.WriteString("<ul>\n")
			for _, d := range item.Details {
				b.WriteString(fmt.Sprintf("<li>%s</li>\n", renderInlineMarkup(d)))
			}
			b.WriteString("</ul>")
		}
		b.WriteString("</li>\n")
	}
	b.WriteString("</ul>\n</section>\n")
}

// renderInlineMarkup safely escapes HTML first and converts **bold** and `code` spans.
func renderInlineMarkup(raw string) string {
	escaped := html.EscapeString(raw)
	escaped = replacePairedDelimiter(escaped, "**", "<strong>", "</strong>")
	escaped = replacePairedDelimiter(escaped, "`", "<code>", "</code>")
	return escaped
}

func replacePairedDelimiter(s, delim, openTag, closeTag string) string {
	var out strings.Builder
	rest := s
	for {
		start := strings.Index(rest, delim)
		if start < 0 {
			out.WriteString(rest)
			break
		}
		afterStart := rest[start+len(delim):]
		end := strings.Index(afterStart, delim)
		if end < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:start])
		out.WriteString(openTag)
		out.WriteString(afterStart[:end])
		out.WriteString(closeTag)
		rest = afterStart[end+len(delim):]
	}
	return out.String()
}
