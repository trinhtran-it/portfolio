package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustPage(t *testing.T) []byte {
	t.Helper()
	page, err := renderPage(site)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return page
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHomePage(t *testing.T) {
	rec := get(t, newHandler(mustPage(t)), "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{site.Name, site.HeadlineGlow, "Ask Mai", "98%", "slotd", "oss-pulse", "Lô Tô", "static/video/lo-to.mp4?v=", "static/video/lo-to-loop.mp4?v=", "autoplay muted loop playsinline", `<dialog id="lo-to-demo"`, "static/js/site.js?v=", `id="games"`, `data-dialog="ghost-market-clip"`, `<dialog id="ghost-market-clip"`, "static/video/ghostmarket.mp4?v=", `data-dialog="seventh-month-clip"`, `<dialog id="seventh-month-clip"`, "static/video/seventhmonth.mp4?v=", "Ghost Market", "Tháng Bảy Đừng Trả Lời", `href="#contact" rel="noopener">Demo on request`} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %q", want)
		}
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("missing Content-Security-Policy header")
	}
}

func TestStylesheetURLChangesWithContent(t *testing.T) {
	body := string(mustPage(t))
	if !strings.Contains(body, `href="static/css/site.css?v=`) {
		t.Fatal("stylesheet link has no version tag, so browsers can keep a stale copy")
	}
	h := newHandler(mustPage(t))
	if rec := get(t, h, "/static/css/site.css?v=abc"); rec.Code != http.StatusOK {
		t.Errorf("versioned stylesheet URL: status %d", rec.Code)
	}
}

func TestLinkPreviewAndIcons(t *testing.T) {
	body := string(mustPage(t))
	if !strings.Contains(body, `<meta property="og:image" content="https://`) {
		t.Error("og:image must be an absolute https URL, or link previews show no picture")
	}
	if !strings.HasSuffix(site.SiteURL, "/") {
		t.Error("SiteURL must end in /")
	}
	for _, f := range []string{site.CVURL, site.OGImage, "static/favicon.ico", "static/favicon.svg", "static/apple-touch-icon.png"} {
		if _, err := staticFS.ReadFile(f); err != nil {
			t.Errorf("%s not embedded: %v", f, err)
		}
	}
}

func TestSEO(t *testing.T) {
	body := string(mustPage(t))
	if !strings.Contains(body, `<script type="application/ld+json">{"@context":"https://schema.org"`) {
		t.Error("Person structured data missing or escaped")
	}
	h := newHandler(mustPage(t))
	if rec := get(t, h, "/sitemap.xml"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<loc>"+site.SiteURL+"</loc>") {
		t.Errorf("sitemap: status %d body %q", rec.Code, rec.Body.String())
	}
	if rec := get(t, h, "/robots.txt"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Sitemap: "+site.SiteURL+"sitemap.xml") {
		t.Errorf("robots.txt: status %d", rec.Code)
	}
}

func TestIcons(t *testing.T) {
	body := string(mustPage(t))
	if n := strings.Count(body, `<svg class="icon"`); n < 8 {
		t.Errorf("found %d icons, want at least 8 (hero buttons, profile links, contact buttons)", n)
	}
	if icon("nope") != "" {
		t.Error("unknown icon name should give no output")
	}
}

func TestEmptyLinksAreHidden(t *testing.T) {
	s := site
	s.Email = ""
	s.Profiles = []Link{{"Upwork", ""}, {"GitHub", "https://github.com/x"}}
	page, err := renderPage(s)
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	if strings.Contains(body, "mailto:") {
		t.Error("email button shown although Email is empty")
	}
	if strings.Contains(body, ">Upwork<") {
		t.Error("Upwork link shown although its URL is empty")
	}
}

func TestStaticAndUnknownPaths(t *testing.T) {
	h := newHandler(mustPage(t))
	for _, path := range []string{"/static/css/site.css", "/static/favicon.svg", "/static/img/askmai-plan.jpg", "/healthz"} {
		if rec := get(t, h, path); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", path, rec.Code)
		}
	}
	if rec := get(t, h, "/nope"); rec.Code != http.StatusNotFound {
		t.Errorf("/nope: status %d, want 404", rec.Code)
	}
}

func TestImagesInContentExist(t *testing.T) {
	shots := append([]Shot{site.HeroShot}, site.Featured.Shots...)
	for _, sc := range site.Showcases {
		shots = append(shots, sc.Shot, Shot{Src: sc.Video.Poster}, Shot{Src: sc.Video.Src}, Shot{Src: sc.Video.Loop}, Shot{Src: sc.Video.FullStill})
	}
	for _, p := range append(append([]Project{}, site.Projects...), site.Games...) {
		shots = append(shots, p.Shots...)
		if p.Clip != nil {
			shots = append(shots, Shot{Src: p.Clip.Src}, Shot{Src: p.Clip.Still})
		}
	}
	for _, shot := range shots {
		if _, err := staticFS.ReadFile(shot.Src); err != nil {
			t.Errorf("screenshot %s not embedded: %v", shot.Src, err)
		}
	}
}

func TestExport(t *testing.T) {
	dir := t.TempDir()
	if err := exportSite(dir, mustPage(t)); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "sitemap.xml", "robots.txt", "static/css/site.css", "static/img/askmai-answer.jpg"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("export is missing %s", f)
		}
	}
}
