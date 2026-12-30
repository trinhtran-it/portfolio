# portfolio

One-page portfolio site in Go, standard library only, with a small script for the gallery and video popup.

- All text is in `content.go`. Empty URLs hide their link or button.
- Page layout: `templates/index.html`. Styles: `static/css/site.css` (light and dark).
- Templates and static files are embedded, so the binary is the whole site.

## Run

    go run .                  # http://localhost:8080 (or $PORT)
    go test ./...

## Deploy

**As a static site** (GitHub Pages, Cloudflare Pages, Netlify; free):

    go run . -export dist     # upload dist/

**As a container** (Fly.io, Render, Google Cloud Run): the `Dockerfile` builds a small
distroless image that listens on `$PORT`. `/healthz` returns `ok` for health checks.
