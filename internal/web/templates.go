package web

import (
	"html/template"
	"io"
)

var indexTpl = template.Must(template.New("index").Parse(indexHTML))

// faviconSVG is a thermal label printer icon using the app's gold accent colour.
const faviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <!-- paper feed (top) -->
  <rect x="11" y="2" width="10" height="8" rx="1" fill="#e8e8e8"/>
  <!-- printer body -->
  <rect x="3" y="8" width="26" height="15" rx="3" fill="#3a3a3a"/>
  <!-- paper slot shadow -->
  <rect x="11" y="8" width="10" height="2" fill="#1a1a1a"/>
  <!-- output tray -->
  <rect x="9" y="22" width="14" height="8" rx="1" fill="#e8e8e8"/>
  <!-- status LED (gold) -->
  <circle cx="24" cy="15.5" r="2" fill="#c9a84c"/>
  <!-- feed button -->
  <rect x="5" y="13" width="9" height="5" rx="2" fill="#2a2a2a"/>
</svg>`

type indexData struct {
	Printer           string
	AvailablePrinters []string
}

func renderIndexHTML(w io.Writer, printer string, printers []string) error {
	return indexTpl.Execute(w, indexData{
		Printer:           printer,
		AvailablePrinters: printers,
	})
}

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Deckbox Label Printer</title>
<link rel="icon" type="image/svg+xml" href="/favicon.svg">
<style>
@font-face {
  font-family: 'Beleren';
  src: url('/font/beleren-bold.ttf') format('truetype');
  font-weight: bold;
}
@font-face {
  font-family: 'BelerenItalic';
  src: url('/font/beleren-smallcaps-italic.ttf') format('truetype');
  font-style: italic;
}

:root {
  --bg: #1a1a1a;
  --surface: #2a2a2a;
  --border: #444;
  --text: #e8e8e8;
  --text-muted: #888;
  --accent: #c9a84c;
  --accent-hover: #dbbe6a;
  --btn-bg: #333;
  --btn-active-bg: #c9a84c;
  --btn-active-border: #f0d070;
  --btn-active-text: #1a1a1a;
  --preview-bg: #fff;
  --preview-border: #555;
  --input-bg: #2a2a2a;
  --input-border: #555;
}
@media (prefers-color-scheme: light) {
  :root {
    --bg: #f4f0e8;
    --surface: #fff;
    --border: #ccc;
    --text: #222;
    --text-muted: #666;
    --accent: #8b6914;
    --accent-hover: #6a500f;
    --btn-bg: #eee;
    --btn-active-bg: #c9a84c;
    --btn-active-border: #8b6914;
    --btn-active-text: #fff;
    --preview-bg: #fff;
    --preview-border: #aaa;
    --input-bg: #fff;
    --input-border: #bbb;
  }
}

*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

body {
  background: var(--bg);
  color: var(--text);
  font-family: system-ui, sans-serif;
  display: flex;
  flex-direction: column;
  align-items: center;
  min-height: 100vh;
  padding: 2rem 1rem;
}

h1 {
  font-family: 'Beleren', serif;
  font-size: 1.6rem;
  color: var(--accent);
  margin-bottom: 1.5rem;
  letter-spacing: 0.04em;
}

.card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 1.5rem;
  width: 100%;
  max-width: 540px;
  display: flex;
  flex-direction: column;
  gap: 1.2rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}

label {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--text-muted);
}

input[type="text"] {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: 6px;
  color: var(--text);
  font-family: 'Beleren', serif;
  font-size: 1rem;
  padding: 0.5rem 0.7rem;
  width: 100%;
  transition: border-color 0.15s;
}
input[type="text"]:focus {
  outline: none;
  border-color: var(--accent);
}

.color-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.color-row label {
  margin-right: 0.3rem;
}

.mana-btn {
  background: var(--btn-bg);
  border: 2px solid var(--border);
  border-radius: 50%;
  cursor: pointer;
  width: 44px;
  height: 44px;
  padding: 4px;
  transition: border-color 0.15s, background 0.15s, transform 0.1s;
  display: flex;
  align-items: center;
  justify-content: center;
}
.mana-btn img {
  width: 32px;
  height: 32px;
  display: block;
}
.mana-colorless { background-color: #CAC5C0 }
.mana-white { background-color: #F8F6D8 }
.mana-black { background-color: #CAC5C0 }
.mana-blue { background-color: #C1D7E9 }
.mana-red { background-color: #E49977 }
.mana-green { background-color: #A3C095 }

.mana-btn:hover { border-color: var(--accent); transform: scale(1.08); }
.mana-btn.active {
  background: var(--btn-active-bg);
  border-color: var(--btn-active-border);
}
.mana-btn.active img { filter: brightness(0) saturate(100%); }

.preview-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}

.preview-label {
  font-size: 0.7rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--text-muted);
}

.preview-frame {
  border: 1px solid var(--preview-border);
  border-radius: 4px;
  background: var(--preview-bg);
  width: 480px;
  height: 240px;
  overflow: hidden;
  position: relative;
}

.preview-frame img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
}

.preview-placeholder {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  font-size: 0.85rem;
}

.actions {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 1rem;
}

.printer-info {
  font-size: 0.75rem;
  color: var(--text-muted);
}

.print-btn {
  background: var(--accent);
  border: none;
  border-radius: 6px;
  color: #1a1a1a;
  cursor: pointer;
  font-family: 'Beleren', serif;
  font-size: 1rem;
  font-weight: bold;
  letter-spacing: 0.05em;
  padding: 0.6rem 1.6rem;
  transition: background 0.15s, transform 0.1s;
}
.print-btn:hover { background: var(--accent-hover); transform: scale(1.03); }
.print-btn:disabled { opacity: 0.4; cursor: not-allowed; transform: none; }

.toast {
  position: fixed;
  bottom: 1.5rem;
  left: 50%;
  transform: translateX(-50%);
  background: #2d6a2d;
  color: #e8f5e8;
  padding: 0.6rem 1.4rem;
  border-radius: 8px;
  font-size: 0.9rem;
  opacity: 0;
  transition: opacity 0.3s;
  pointer-events: none;
}
.toast.show { opacity: 1; }
</style>
</head>
<body>
<h1>Deckbox Label Printer</h1>
<div class="card">
  <div class="field">
    <label for="title">Title</label>
    <input type="text" id="title" placeholder="e.g. Cloud, Ex-SOLDIER" autocomplete="off">
  </div>

  <div class="field">
    <label for="subtitle">Subtitle <span style="opacity:0.5">(optional)</span></label>
    <input type="text" id="subtitle" placeholder="e.g. Commander" autocomplete="off">
  </div>

  <div class="color-row">
    <label>Colors</label>
    <button class="mana-btn mana-white" data-color="W" aria-label="White" title="White">
      <img src="/mana/W.svg" alt="W">
    </button>
    <button class="mana-btn mana-blue" data-color="U" aria-label="Blue" title="Blue">
      <img src="/mana/U.svg" alt="U">
    </button>
    <button class="mana-btn mana-black" data-color="B" aria-label="Black" title="Black">
      <img src="/mana/B.svg" alt="B">
    </button>
    <button class="mana-btn mana-red" data-color="R" aria-label="Red" title="Red">
      <img src="/mana/R.svg" alt="R">
    </button>
    <button class="mana-btn mana-green" data-color="G" aria-label="Green" title="Green">
      <img src="/mana/G.svg" alt="G">
    </button>
    <button class="mana-btn mana-colorless" data-color="C" aria-label="Colorless" title="Colorless">
      <img src="/mana/C.svg" alt="C">
    </button>
  </div>

  <div class="preview-section">
    <span class="preview-label">Label Preview (60 × 30 mm)</span>
    <div class="preview-frame">
      <div class="preview-placeholder" id="placeholder">Enter a title to preview</div>
      <img id="preview-img" src="" alt="Label preview" style="display:none">
    </div>
  </div>

  <div class="actions">
    <span class="printer-info" id="printer-info">{{if .Printer}}Printer: {{.Printer}}{{else}}No printer detected{{end}}</span>
    <button type="button" class="print-btn" id="print-btn" disabled>Print</button>
  </div>
</div>

<div class="toast" id="toast">Sent to printer!</div>

<script>
(function () {
  const titleInput = document.getElementById('title');
  const subtitleInput = document.getElementById('subtitle');
  const manaButtons = document.querySelectorAll('.mana-btn');
  const previewImg = document.getElementById('preview-img');
  const placeholder = document.getElementById('placeholder');
  const printBtn = document.getElementById('print-btn');
  const toast = document.getElementById('toast');

  let debounceTimer = null;
  let toastTimer = null;

  function activeColors() {
    return Array.from(manaButtons)
      .filter(b => b.classList.contains('active'))
      .map(b => b.dataset.color)
      .join('');
  }

  function showToast(msg, isError) {
    clearTimeout(toastTimer);
    toast.textContent = msg;
    toast.style.background = isError ? '#6a2d2d' : '#2d6a2d';
    toast.classList.add('show');
    toastTimer = setTimeout(() => toast.classList.remove('show'), 2500);
  }

  function scheduleUpdate() {
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(updatePreview, 150);
  }

  function updatePreview() {
    const title = titleInput.value.trim();
    const subtitle = subtitleInput.value.trim();
    const colors = activeColors();

    if (!title) {
      previewImg.style.display = 'none';
      placeholder.style.display = 'flex';
      printBtn.disabled = true;
      return;
    }

    printBtn.disabled = false;

    const params = new URLSearchParams({ title, subtitle, colors });
    const url = '/preview?' + params.toString();

    const img = new Image();
    img.onload = function () {
      previewImg.src = url;
      previewImg.style.display = 'block';
      placeholder.style.display = 'none';
    };
    img.onerror = function () {
      previewImg.style.display = 'none';
      placeholder.style.display = 'flex';
      placeholder.textContent = 'Preview unavailable';
    };
    img.src = url;
  }

  manaButtons.forEach(btn => {
    btn.addEventListener('click', () => {
      btn.classList.toggle('active');
      scheduleUpdate();
    });
  });

  titleInput.addEventListener('input', scheduleUpdate);
  subtitleInput.addEventListener('input', scheduleUpdate);

  printBtn.addEventListener('click', async function () {
    printBtn.disabled = true;
    const params = new URLSearchParams({
      title: titleInput.value.trim(),
      subtitle: subtitleInput.value.trim(),
      colors: activeColors(),
    });
    try {
      const res = await fetch('/print', { method: 'POST', body: params });
      if (res.ok) {
        showToast('Sent to printer!', false);
      } else {
        const msg = await res.text();
        showToast('Print failed: ' + msg.trim(), true);
      }
    } catch (e) {
      showToast('Print failed: ' + e.message, true);
    } finally {
      printBtn.disabled = !titleInput.value.trim();
    }
  });
})();
</script>
</body>
</html>`
