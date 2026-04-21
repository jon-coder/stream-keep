package httpx

import (
	"html/template"
	"net/http"
	"time"

	"video-streaming-go/internal/videos"
)

type libraryPageData struct {
	Videos    []videos.Video
	HasVideos bool
}

type playerPageData struct {
	Video videos.Video
}

var templateFuncs = template.FuncMap{
	"formatTime": func(t time.Time) string {
		return t.UTC().Format("2006-01-02 15:04 UTC")
	},
}

var libraryPageTemplate = template.Must(template.New("library").Funcs(templateFuncs).Parse(`
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Video Library</title>
    <style>` + appStyles + `</style>
  </head>
  <body>
    <main class="shell">
      <section class="hero">
        <div>
          <span class="eyebrow">Video Streaming</span>
          <h1>Manage and play your videos in one place.</h1>
          <p class="lede">Upload a new file, review your catalog, remove outdated content, and jump straight into playback.</p>
        </div>
        <form class="upload-card" action="/videos/upload" method="POST" enctype="multipart/form-data">
          <label class="label" for="file">Upload video</label>
          <input id="file" type="file" name="file" accept="video/*" required />
          <button type="submit">Upload</button>
        </form>
      </section>

      <section class="panel">
        <div class="panel-header">
          <div>
            <span class="eyebrow">Library</span>
            <h2>Your videos</h2>
          </div>
          <a class="ghost-button" href="/health">Health</a>
        </div>

        {{if .HasVideos}}
        <div class="video-list">
          {{range .Videos}}
          <article class="video-card">
            <div class="video-meta">
              <h3>{{.Original}}</h3>
              <p>{{.ContentType}} • {{.SizeBytes}} bytes</p>
              <p>Uploaded {{formatTime .CreatedAt}}</p>
            </div>
            <div class="video-actions">
              <a class="primary-link" href="/player/{{.ID}}">Open player</a>
              <form action="/videos/{{.ID}}/delete" method="POST">
                <button class="danger-button" type="submit" aria-label="Delete {{.Original}}">Remove</button>
              </form>
            </div>
          </article>
          {{end}}
        </div>
        {{else}}
        <div class="empty-state">
          <h3>No videos uploaded yet</h3>
          <p>Use the upload form above to add your first video and start streaming.</p>
        </div>
        {{end}}
      </section>
    </main>
  </body>
</html>
`))

var playerPageTemplate = template.Must(template.New("player").Funcs(templateFuncs).Parse(`
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Video Player</title>
    <style>` + appStyles + `</style>
  </head>
  <body>
    <main class="shell">
      <section class="hero player-hero">
        <div>
          <span class="eyebrow">Now Playing</span>
          <h1>{{.Video.Original}}</h1>
          <p class="lede">Streaming directly from object storage with byte-range support.</p>
        </div>
        <a class="ghost-button" href="/videos">Back to library</a>
      </section>

      <section class="panel">
        <video controls preload="metadata" class="player">
          <source src="/player/stream/{{.Video.ID}}" type="{{.Video.ContentType}}">
          Your browser does not support the video tag.
        </video>
        <div class="player-meta">
          <p><strong>Content-Type:</strong> {{.Video.ContentType}}</p>
          <p><strong>Uploaded:</strong> {{formatTime .Video.CreatedAt}}</p>
          <p><strong>Stream URL:</strong> <code>/player/stream/{{.Video.ID}}</code></p>
        </div>
      </section>
    </main>
  </body>
</html>
`))

const appStyles = `
:root {
  color-scheme: light;
  --bg: #f4efe6;
  --panel: rgba(255,255,255,0.82);
  --panel-border: rgba(95, 73, 48, 0.14);
  --text: #1d1308;
  --muted: #6b5b4c;
  --accent: #bf5b2c;
  --accent-dark: #90411c;
  --accent-soft: #f8dccd;
  --danger: #b93a32;
  --shadow: 0 24px 60px rgba(66, 39, 20, 0.16);
}

* { box-sizing: border-box; }
body {
  margin: 0;
  font-family: "Avenir Next", "Segoe UI", sans-serif;
  color: var(--text);
  background:
    radial-gradient(circle at top left, rgba(255,255,255,0.75), transparent 30%),
    linear-gradient(135deg, #f6efe8 0%, #efe1cf 45%, #e8d2bf 100%);
}

a { color: inherit; text-decoration: none; }
button, input { font: inherit; }

.shell {
  width: min(1120px, calc(100vw - 32px));
  margin: 0 auto;
  padding: 32px 0 56px;
}

.hero,
.panel {
  backdrop-filter: blur(14px);
  background: var(--panel);
  border: 1px solid var(--panel-border);
  border-radius: 28px;
  box-shadow: var(--shadow);
}

.hero {
  display: grid;
  gap: 24px;
  grid-template-columns: minmax(0, 1.6fr) minmax(280px, 0.9fr);
  padding: 32px;
  align-items: start;
}

.player-hero {
  grid-template-columns: minmax(0, 1fr) auto;
}

.eyebrow {
  display: inline-block;
  padding: 6px 12px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent-dark);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

h1, h2, h3, p { margin: 0; }
h1 { margin-top: 14px; font-size: clamp(2rem, 4vw, 3.5rem); line-height: 1.02; }
h2 { margin-top: 12px; font-size: 1.8rem; }
h3 { font-size: 1.1rem; }

.lede {
  margin-top: 16px;
  color: var(--muted);
  font-size: 1.03rem;
  max-width: 60ch;
}

.upload-card,
.panel {
  padding: 28px;
}

.upload-card {
  display: grid;
  gap: 14px;
  align-content: start;
  background: rgba(255,255,255,0.75);
  border-radius: 22px;
  border: 1px solid rgba(95, 73, 48, 0.12);
}

.label {
  font-weight: 700;
}

input[type="file"] {
  width: 100%;
  padding: 12px;
  border-radius: 16px;
  border: 1px dashed rgba(95, 73, 48, 0.28);
  background: rgba(255,255,255,0.85);
}

button,
.ghost-button,
.primary-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 18px;
  border-radius: 999px;
  border: none;
  cursor: pointer;
  transition: transform 150ms ease, box-shadow 150ms ease, background 150ms ease;
}

button,
.primary-link {
  background: var(--accent);
  color: #fff7f2;
  box-shadow: 0 14px 26px rgba(191, 91, 44, 0.24);
}

.ghost-button {
  border: 1px solid rgba(95, 73, 48, 0.18);
  background: rgba(255,255,255,0.74);
  color: var(--text);
}

.danger-button {
  background: rgba(185, 58, 50, 0.12);
  color: var(--danger);
  box-shadow: none;
}

button:hover,
.ghost-button:hover,
.primary-link:hover {
  transform: translateY(-1px);
}

.panel {
  margin-top: 22px;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  margin-bottom: 22px;
}

.video-list {
  display: grid;
  gap: 14px;
}

.video-card {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  padding: 18px 20px;
  border-radius: 20px;
  background: rgba(255,255,255,0.72);
  border: 1px solid rgba(95, 73, 48, 0.08);
}

.video-meta {
  display: grid;
  gap: 6px;
}

.video-meta p,
.player-meta p {
  color: var(--muted);
}

.video-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.empty-state {
  padding: 36px;
  text-align: center;
  border-radius: 24px;
  background: rgba(255,255,255,0.62);
}

.player {
  width: 100%;
  border-radius: 20px;
  background: #120b06;
}

.player-meta {
  display: grid;
  gap: 8px;
  margin-top: 20px;
}

code {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 10px;
  background: rgba(29, 19, 8, 0.08);
}

@media (max-width: 800px) {
  .shell {
    width: min(100vw - 20px, 1120px);
    padding-top: 20px;
  }

  .hero,
  .player-hero,
  .video-card,
  .panel-header {
    grid-template-columns: 1fr;
    flex-direction: column;
    align-items: stretch;
  }

  .video-actions {
    width: 100%;
  }
}
`

func renderHTML(w http.ResponseWriter, tpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = tpl.Execute(w, data)
}
