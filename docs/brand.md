# Brand

grove's identity is **Branch**: a tree drawn like `git log --graph`. The trunk is your repo, the branches are its worktrees, and the orange one is the live session you step back into.

<p align="center"><img src="assets/banner/banner.png" alt="grove banner: the Branch mark, the grove wordmark and the tagline beside a git graph"></p>

---

## Name and voice

- **Name:** always lowercase `grove`, in prose and in the wordmark.
- **Meaning:** a grove is a small group of trees growing together. Your git worktrees are the trees.
- **Tagline:** Pick up where your coding agents left off.
- **Description:** Find and resume your AI coding agent sessions across git worktrees, from the terminal.

---

## Logo

| Asset | Use |
|---|---|
| [`logo/logo.svg`](assets/logo/logo.svg) | Master mark, on its dark tile. Scales to any size |
| `logo/logo-{16,32,48,64,128,256,512,1024}.png` | Raster mark for places that don't take SVG |
| [`favicon/favicon.svg`](assets/favicon/favicon.svg) | Simplified mark for 32 px and below: trunk and the orange branch only |

<p>
<img src="assets/logo/logo-128.png" width="96" alt="grove mark">
<img src="assets/favicon/favicon-48.png" width="48" alt="grove favicon">
</p>

Rules:

- Keep the dark tile. The mark is drawn for a dark ground.
- Clear space around the tile is at least a quarter of its width.
- Don't recolor the branches. Orange always marks the live branch.
- Below 32 px, use the favicon, not a shrunk logo.

---

## Palette

The default TUI theme, also called Branch. `branch` is the default theme; other built-ins are opt-in through `theme` or `--theme`. Values live in [`internal/ui/theme.go`](../internal/ui/theme.go).

| Role | Hex | Contrast on background |
|---|---|---|
| Background | `#111111` | |
| Panel | `#1A1A1A` | |
| Border | `#2E2E2E` | |
| Selection | `#2A1A14` | |
| Text | `#EDEDED` | 16.1:1 |
| Muted | `#8A8A8A` | 5.5:1 |
| Accent | `#FF6A3D` | 6.6:1 |
| Fuzzy match | `#FFD166` | 13.1:1 |
| Live | `#4CC38A` | 8.5:1 |
| Stale | `#F2A93B` | 9.5:1 |
| Gone | `#8A8A8A` | 5.5:1 |
| Agent: Claude | `#D99A6C` | 7.9:1 |
| Agent: Codex | `#7FA8D9` | 7.6:1 |
| Agent: Grok | `#A99BD9` | 7.5:1 |
| Agent: Gemini | `#D98BB8` | 7.5:1 |

How it's used:

- **Orange marks focus only:** the active border and the selected row's `▌`. It never fills an area.
- **Status is a dot:** `●` live in green, `○` gone in muted gray. A row is never colored by status.
- **Gone reads as faded, not as an error.** It shares the muted gray.
- **On terminals without 24-bit color,** Lip Gloss picks the nearest ANSI color automatically.

---

## Type

| Use | Font |
|---|---|
| Wordmark, code, TUI mockups | [IBM Plex Mono](https://fonts.google.com/specimen/IBM+Plex+Mono), 700, tight tracking (−4%) |
| Taglines and body copy in graphics | [IBM Plex Sans](https://fonts.google.com/specimen/IBM+Plex+Sans), 400–500 |

The TUI itself uses the terminal's font.

---

## Assets

| File | Size | Use |
|---|---|---|
| [`banner/banner.png`](assets/banner/banner.png) | 2560×800 | README header (rendered at 2x) |
| [`social/github-social-preview.png`](assets/social/github-social-preview.png) | 1280×640 | GitHub repo social preview (Settings › General) |
| [`social/og-image.png`](assets/social/og-image.png) | 1200×630 | Open Graph for websites and link previews |
| [`social/linkedin-post.png`](assets/social/linkedin-post.png) | 1200×627 | LinkedIn post image |
| [`social/linkedin-banner.png`](assets/social/linkedin-banner.png) | 1584×396 | LinkedIn profile or page banner |
| [`social/x-header.png`](assets/social/x-header.png) | 1500×500 | X / Twitter header |
| [`social/square-post.png`](assets/social/square-post.png) | 1080×1080 | Square posts: Instagram, Mastodon, Bluesky |
| [`social/story.png`](assets/social/story.png) | 1080×1920 | Stories and vertical video covers |
| [`favicon/favicon.ico`](assets/favicon/favicon.ico) | 16, 32, 48 | Website favicon |
| `favicon/favicon-{16,32,48}.png` | | PNG favicons |
| [`favicon/apple-touch-icon.png`](assets/favicon/apple-touch-icon.png) | 180×180 | iOS home screen |
| `favicon/icon-{192,512}.png` | | Web app manifest icons |

For a website `<head>`:

```html
<link rel="icon" href="/favicon.ico" sizes="48x48">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="/apple-touch-icon.png">
<meta property="og:image" content="/og-image.png">
```
