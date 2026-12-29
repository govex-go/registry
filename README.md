# GoVex Package Registry

Official package index for [`govex add`](https://github.com/govex-go/govex) and `govex search`.

## Installing packages

```bash
govex add icons
govex search ui
```

Full repository URLs (`govex add github.com/owner/repo`) continue to work as before.

## Submitting your extension

1. Fork this repository and add a single file `packages/<name>.json`:

```json
{
  "name": "myui",
  "repo": "https://github.com/your-org/myui",
  "homepage": "https://myui.example.com",
  "cover": "https://myui.example.com/cover.webp",
  "description": "Short description of your GoVex extension",
  "author": "your-github-handle",
  "tags": ["ui", "components"]
}
```

2. Fields & rules:
   - `name` *(required)*: must match `^[a-z0-9][a-z0-9-]{1,31}$` and cannot be a reserved GoVex/stdlib name.
   - `repo` *(required)*: `https://` Git repository containing a valid `_mod.gox` with `pkg { name -> "...", entry -> "..." }`.
   - `description` *(required)* & `author` *(required)*: concise summary and GitHub handle.
   - `homepage` *(optional)*: `https://` custom docs, landing page, or live demo URL opened when clicking your extension card on the GoVex Extensions page (defaults to `repo` when omitted).
   - `cover` *(optional)*: `https://` image (`.png`, `.jpg`, `.jpeg`, `.webp`, `.gif`, `.svg`, `.avif` — 16:9 recommended) or short muted loop video (`.mp4`, `.webm`) displayed as the card cover on the GoVex Extensions page (defaults to the GoVex extension mascot cover when omitted).
   - `tags` *(optional)*: topic keywords (e.g. `"components"`, `"icons"`, `"charts"`, `"forms"`, `"tools"`).
   - `author` *(required)*: must match the authenticated GitHub username opening the PR.
   - **Security & ownership rules**:
     - Each PR must touch a single `packages/<name>.json` file, and CI verifies that `repo` clones cleanly and declares `pkg { ... }` in its root `_mod.gox`.
     - Only the registered `author` on `main` can open an update PR for `packages/<name>.json` (`description`, `homepage`, `cover`, `tags`).
     - `repo` and `author` are **immutable** after initial registration to prevent supply-chain repository swapping (open an issue for maintainer review if a repository migrates).
3. Open a Pull Request. CI validates the manifest automatically, and once merged, `index.json` and `p/<name>.json` are published to GitHub Pages.
