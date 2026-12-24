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
  "description": "Short description of your GoVex extension",
  "author": "your-github-handle",
  "tags": ["ui", "components"]
}
```

2. Rules:
   - `name` must match `^[a-z0-9][a-z0-9-]{1,31}$` and cannot be a reserved GoVex/stdlib name.
   - `repo` must be an `https://` Git repository containing a valid `_mod.gox` with `pkg { name -> "...", entry -> "..." }`.
   - PRs may only add a single new `packages/<name>.json` file (modifying or removing existing packages requires maintainer review).
3. Open a Pull Request. CI validates the manifest automatically, and once merged, `index.json` and `p/<name>.json` are published to GitHub Pages.
