package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
)

func WriteHTML(w io.Writer, doc Document) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("marshal report data: %w", err)
	}
	view := struct {
		Document Document
		DataJSON template.JS
	}{
		Document: doc,
		DataJSON: template.JS(data), //nolint:gosec
	}
	tpl, err := template.New("report").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("parse html report template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, view); err != nil {
		return fmt.Errorf("execute html report template: %w", err)
	}
	if _, err := w.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("write html report: %w", err)
	}
	return nil
}

const htmlTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>goload report</title>
  <style>
    body { font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; margin: 0; color: #172026; background: #f6f7f9; }
    header { background: #172026; color: white; padding: 28px 32px; }
    main { max-width: 1120px; margin: 0 auto; padding: 24px; }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; }
    .card, table, canvas { background: white; border: 1px solid #d8dde3; border-radius: 6px; }
    .card { padding: 16px; }
    .label { color: #64707d; font-size: 13px; }
    .value { font-size: 24px; font-weight: 700; margin-top: 6px; }
    table { width: 100%; border-collapse: collapse; margin-top: 16px; overflow: hidden; }
    th, td { text-align: left; padding: 10px 12px; border-bottom: 1px solid #e4e8ed; }
    th { background: #eef2f5; }
    canvas { width: 100%; height: 280px; margin-top: 16px; padding: 12px; box-sizing: border-box; }
  </style>
</head>
<body>
  <header>
    <h1>goload report</h1>
    <div>{{ .Document.Config.Target }} · {{ .Document.Config.Mode }} · concurrency {{ .Document.Config.Concurrency }}</div>
  </header>
  <main>
    <section class="grid">
      <div class="card"><div class="label">Total requests</div><div class="value">{{ .Document.Summary.Total }}</div></div>
      <div class="card"><div class="label">RPS</div><div class="value">{{ printf "%.2f" .Document.Summary.RPS }}</div></div>
      <div class="card"><div class="label">Error rate</div><div class="value">{{ printf "%.2f" .Document.Summary.ErrorRate }}%</div></div>
      <div class="card"><div class="label">p95</div><div class="value">{{ .Document.Summary.P95 }}</div></div>
    </section>
    <canvas id="latency" width="900" height="280"></canvas>
    <h2>Status codes</h2>
    <table>
      <thead><tr><th>Status</th><th>Count</th></tr></thead>
      <tbody>
        {{ range $code, $count := .Document.Summary.StatusCodes }}<tr><td>{{ $code }}</td><td>{{ $count }}</td></tr>{{ end }}
      </tbody>
    </table>
    <h2>Steps</h2>
    <table>
      <thead><tr><th>Step</th><th>Total</th><th>Errors</th><th>p95</th></tr></thead>
      <tbody>
        {{ range $name, $step := .Document.Summary.Steps }}<tr><td>{{ $name }}</td><td>{{ $step.Total }}</td><td>{{ $step.Errors }}</td><td>{{ $step.P95 }}</td></tr>{{ end }}
      </tbody>
    </table>
    <script id="report-data" type="application/json">{{ .DataJSON }}</script>
    <script>
      const data = JSON.parse(document.getElementById('report-data').textContent);
      const canvas = document.getElementById('latency');
      const ctx = canvas.getContext('2d');
      const samples = data.summary.series || [];
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      ctx.strokeStyle = '#1f7a8c';
      ctx.lineWidth = 3;
      ctx.beginPath();
      samples.forEach((sample, index) => {
        const x = samples.length === 1 ? 20 : 20 + index * ((canvas.width - 40) / (samples.length - 1));
        const y = canvas.height - 30 - Math.min(canvas.height - 60, (sample.p95 || 0) / 1000000);
        if (index === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
      });
      ctx.stroke();
      ctx.fillStyle = '#64707d';
      ctx.fillText('p95 latency over time', 20, 20);
    </script>
  </main>
</body>
</html>`
