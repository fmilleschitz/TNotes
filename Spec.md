# Projektplan: Text-Editor für technische Dokumentationen

## Rahmenbedingungen & Projektziele

* **Zielplattform:** Native Desktop-App (Fokus zuerst auf Windows, Offline-First)
* **Entwicklung:** Solo-Projekt (optimiert auf geringe Komplexität und wartungsfreie Builds ohne CGO)
* **Dokumentenformat:** Markdown + LaTeX-Formeln für den Start (Architektur vorbereitet für spätere Voll-LaTeX-Anbindung)
* **Kollaboration:** Asynchrone Zusammenarbeit über Git-Branches und Pull/Merge Requests
* **Kernfunktionen:** Live-Vorschau, Code-Notizen & Snippets, Syntax Highlighting, HTML/PDF-Export, Team-Workspaces, Review-Workflows und zentrale Unternehmens-Lizenzverwaltung

---

## 1. Finaler Tech-Stack (Solo- & Windows-optimiert)

Das wichtigste Ziel für ein Solo-Projekt unter Windows ist der **Verzicht auf CGO**, damit `wails build` ohne MinGW-/C-Compiler-Probleme durchläuft.

| Baustein | Technologie | Begründung |
| :--- | :--- | :--- |
| **Desktop-Shell** | **Wails (Go)** | Nutzt Windows' vorinstalliertes Edge WebView2. Ergebnis ist eine ~15 MB große `.exe` statt 150 MB Electron. |
| **Frontend** | **Bun + TypeScript + Svelte 5** | Minimaler Boilerplate-Code, extrem schnelle Builds. In `wails.json` lässt sich `bun` direkt als Package-Manager und Bundler eintragen. |
| **Editor** | **CodeMirror 6** | Branchenstandard für modulare Editoren. Bringt mit **Lezer** bereits schnelles Syntax-Highlighting für C, Go, JS/TS, Python, Java, Rust, SQL und Markdown mit – ohne C/WASM-Build-Hürden. |
| **Markdown & Formeln** | **Goldmark (Go) + KaTeX (JS)** | Goldmark parst Markdown im Go-Backend (Single Source of Truth für Vorschau und Export). KaTeX rendert `$...$` und `$$...$$` im WebView verzögerungsfrei. |
| **Git-Anbindung** | **Lokales `git` via `os/exec`** | Deutlich robuster als `libgit2` (CGO): Nutzt automatisch den Windows Credential Manager, SSH-Keys und GPG-Signing der Entwickler. |
| **Suche & Notizen** | **SQLite (`modernc.org/sqlite`)** | Reines Go (kein CGO). Mit integriertem **FTS5** (Full-Text Search) ideal zum blitzschnellen Durchsuchen von Code-Notizen und Snippets. |
| **Export (HTML/PDF)** | **Goldmark + Edge Headless / Print-CSS** | HTML kommt direkt aus Goldmark. PDF wird ohne externe Abhängigkeiten über das unter Windows vorhandene `msedge --headless --print-to-pdf` (mit eigenem `@media print` CSS) erzeugt. |
| **Lizenzierung** | **Go-API + Ed25519-Keys** | Ein kompakter Go-Service für Firmen-Lizenzen; die Desktop-App prüft signierte Lizenz-Tokens komplett offline. |

---

## 2. Empfohlene Projektstruktur

Ein sauberes Monorepo hält Go-Core und Bun-Frontend strikt getrennt. Wails generiert die TypeScript-Typen für Go-Methoden automatisch.

```text
doc-editor/
├── main.go                    # Wails Entry-Point & Window-Konfiguration
├── wails.json                 # Frontend-Befehle auf "bun install" / "bun run build"
├── internal/
│   ├── app/                   # Wails-Bindings (API-Schicht zum Frontend)
│   ├── renderer/              # Interface für Vorschau & Export
│   │   ├── renderer.go        # Interface: RenderHTML(), ExportPDF()
│   │   └── markdown.go        # Goldmark-Implementierung (später: latex.go)
│   ├── git/                   # Wrapper um git-CLI (Status, Diff, Branch, Commit)
│   ├── snippets/              # Laden/Speichern von Snippets & Code-Notizen (YAML/SQLite)
│   ├── export/                # HTML-Bundler & PDF-Pipeline (Templates)
│   └── license/               # Ed25519-Signaturprüfung für Enterprise-Keys
└── frontend/                  # Bun + TypeScript + Svelte + CodeMirror 6
    ├── package.json
    ├── src/
    │   ├── editor/            # CodeMirror-Setup, Snippet-Autocomplete, Keybindings
    │   ├── preview/           # Live-Preview-Pane + KaTeX + Scroll-Sync
    │   ├── git/               # Branch-Switcher, Diff-Viewer, Commit-Panel
    │   └── stores/            # UI-State (offene Tabs, aktiver Workspace)
```

---

## 3. Solo-Roadmap in 4 Meilensteinen

### Meilenstein 1: Schreibfähiges MVP (Wochen 1–4)
* [ ] Wails-Projekt mit Bun/TypeScript/Svelte aufsetzen
* [ ] Datei-Baum (File-Watcher via `fsnotify`) und Tab-System implementieren
* [ ] CodeMirror 6 mit Markdown- und Code-Block-Highlighting integrieren
* [ ] Split-View mit Live-Vorschau bauen: Go-Funktion `RenderMarkdown(text)` per IPC aufrufen (~50 ms Debounce), im Frontend KaTeX über Mathe-Blöcke laufen lassen
* [ ] Synchronisiertes Scrolling über Zeilennummern-Attribute (`data-line="42"`), die Goldmark beim Rendern in die HTML-Tags injiziert

### Meilenstein 2: Code-Notizen, Snippets & Export (Wochen 5–8)
* [ ] **Snippet-System:** Snippets als `.yaml`- oder `.md`-Dateien speichern (inkl. Sprache, Trigger-Kürzel wie `!http`, Platzhalter wie `$1`) und an die native Tab-Stop-Snippet-Engine von CodeMirror 6 anbinden
* [ ] **Code-Notizen:** Eigenes Seitenpanel für wiederverwendbare Code-Notizen mit Tags und SQLite-FTS5-Volltextsuche
* [ ] **HTML-Export:** Standalone-Datei mit eingebettetem CSS, KaTeX-Styles und Syntax-Highlighting
* [ ] **PDF-Export:** HTML-Template (Deckblatt, Inhaltsverzeichnis, Seitennummern via `@page`-CSS) über Headless-Edge rendern

### Meilenstein 3: Git-Workflows & Team-Funktionen (Wochen 9–14)
* [ ] **Git-Basis:** Status-Anzeige, Staging einzelner Dateien, Commit, Pull/Push, Branch erstellen/wechseln
* [ ] **Diff-Viewer:** Side-by-Side-Diff im Editor (z. B. mit `@codemirror/merge`)
* [ ] **Gemeinsame Arbeitsbereiche (ohne eigenen Sync-Server):** Ein Workspace ist ein Git-Repository mit einem `.doceditor/`-Ordner für Team-Snippets, Export-Templates und Formatierungsregeln
* [ ] **Review-Workflows:** Anbindung der **GitHub- und GitLab-APIs** (Branches erstellen, Pull/Merge Requests öffnen, Review-Kommentare direkt neben den betreffenden Zeilen im Editor anzeigen)

### Meilenstein 4: Enterprise-Lizenzierung & Release (Wochen 15–18)
* [ ] **Lizenzverwaltung:** Kleines Go-Webportal (Admin-Dashboard) mit PostgreSQL für Unternehmen zur Zuweisung und Verwaltung von Seats
* [ ] **Offline-Fähigkeit:** Kryptografisch signierte Lizenzdateien (**Ed25519**) mit Ablaufdatum und Feature-Flags; lokale Verifizierung über eingebetteten Public Key
* [ ] **Windows-Auslieferung:** NSIS-Installer (`.exe`) über Wails bauen
* [ ] **Auto-Updater:** Einfacher Updater in Go (prüft JSON-Manifest auf neue Releases und verifiziert den SHA-256-Hash)

---

## 4. Wichtige Architektur-Weichen für die Zukunft

* **Spätere LaTeX-Anbindung sauber vorbereiten:** Das gesamte Rendering von Tag 1 an hinter einem Go-Interface (`DocumentEngine` mit `ToPreviewHTML` und `ToPDF`) kapseln. Für `.md` greift Goldmark. Wenn später `.tex` dazukommt, wird einfach eine zweite Implementierung eingehängt, die im Hintergrund **Tectonic** (eine selbständige TeX-Engine als einzelne Binary) ansteuert.
* **Kein eigenes Cloud-Storage für Dokumente bauen:** Git bleibt die einzige Datenschicht. Dadurch werden Datenschutz, Versionierung, Rechteverwaltung und Backups direkt über die bestehende Infrastruktur der Unternehmenskunden gelöst.
* **Tastatur-first designen:** Von Anfang an eine Command-Palette (`Ctrl+P` / `Ctrl+Shift+P`) einplanen, über die Dateien, Snippets, Git-Branches und Exporte komplett ohne Maus erreichbar sind.