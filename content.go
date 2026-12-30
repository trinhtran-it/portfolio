package main

// All page text lives here. Edit, then restart the server (or re-run -export).
// Leave a URL empty to hide its link or button.

type Link struct {
	Label string
	URL   string
}

type Service struct {
	Title string
	Body  string
}

type Stat struct {
	Value string
	Label string
}

type Point struct {
	Lead string // bold opening, may be empty
	Body string
}

type Shot struct {
	Src     string
	Alt     string
	Caption string
	Width   int
	Height  int
}

type Featured struct {
	Name      string
	Tagline   string
	Status    string
	LiveURL   string
	Problem   string
	Built     string
	Stats     []Stat
	Points    []Point
	BrokeText string
	Shots     []Shot
	Stack     []string
}

// Video is a demo told in two parts: a short silent Loop that plays by itself, and the full
// clip with sound (Src), which loads only when the visitor opens and plays it.
type Video struct {
	Loop      string
	LoopAlt   string // what the loop shows, for screen readers and as the still's alt text
	Src       string
	Poster    string // first frame of the loop; shown before it plays and when motion is reduced
	FullStill string // shown on the full clip before it plays
	FullLabel string
	Credit    string
	Width     int
	Height    int
}

// Showcase is a featured project told with a video instead of a live link.
type Showcase struct {
	ID      string // section anchor
	Name    string
	Tagline string
	Status  string
	Lead    string
	Video   Video
	Stats   []Stat
	Does    string
	Points  []Point
	Shot    Shot
	Stack   []string
	CTA     Link
}

type Job struct {
	Role    string
	Period  string
	Summary string
	Points  []Point
}

// Clip is a short video of a project, shown in a popup.
type Clip struct {
	ID     string // the popup's id
	Src    string
	Still  string // shown before it plays
	Label  string
	Width  int
	Height int
}

type Project struct {
	Name    string
	Tagline string
	Body    string
	Stack   []string
	Links   []Link
	Shots   []Shot // optional pictures; more than one makes a swipeable gallery
	Clip    *Clip  // optional video, opened in a popup
}

type Site struct {
	Name        string
	FullName    string   // full Vietnamese name, for search engines
	KnowsAbout  []string // skills for search engines (structured data)
	Avatar      string   // round photo in the hero; empty hides it
	SiteURL     string   // public address, ending in /; link previews need absolute URLs
	OGImage     string   // link preview card, 1200x630
	Title       string
	Description string // meta description and social preview
	// The headline is three parts; the middle one gets the gradient.
	HeadlineStart string
	HeadlineGlow  string
	HeadlineEnd   string
	Intro         string
	HeroStats     []Stat
	HeroShot      Shot
	HeroBadge     Stat // floating card over the phone
	Location      string
	Availability  string
	AvailShort    string // shown instead of Availability and Location on phones
	Email         string
	CVURL         string
	Profiles      []Link
	Services      []Service
	Featured      Featured
	Showcases     []Showcase
	Jobs          []Job
	Earlier       string
	Projects      []Project
	Games         []Project
	HowIWork      []string
	ContactLine   string
}

var site = Site{
	Name:     "Trinh Tran",
	FullName: "Trần Thị Diễm Trinh",
	KnowsAbout: []string{"Node.js", "TypeScript", "Microservices", "RabbitMQ", "Payment integration", "Stripe",
		"Claude API", "AI agents", "LLM evaluation", "PostgreSQL", "MongoDB", "Go", "Next.js", "AWS", "Terraform"},
	Avatar:  "static/img/avatar.jpg",
	SiteURL: "https://trinhtran-it.github.io/portfolio/",
	OGImage: "static/img/og-card.jpg",
	Title:   "Senior Software Engineer: backend and full-stack, Node.js and TypeScript",
	Description: "Trinh Tran, senior software engineer in Ho Chi Minh City. Booking and marketplace " +
		"backends, payments, event-driven microservices and grounded AI features.",
	HeadlineStart: "I build backends for ",
	HeadlineGlow:  "booking,\u00a0payments and\u00a0AI", // non-breaking spaces: "booking, payments" / "and AI products." stay together
	HeadlineEnd:   "\u00a0products.",
	Intro: "Senior engineer, 10+ years. 7 of them as a founding engineer on a production booking platform: " +
		"event-driven microservices, payments, and AI features that give answers people can trust.",
	HeroStats: []Stat{
		{"10+ yrs", "building products"},
		{"98%", "AI eval pass rate"},
		{"min → sec", "search speed-up"},
	},
	HeroShot: Shot{"static/img/askmai-answer.jpg", "Ask Mai answering a tourist with place cards from checked places",
		"", 900, 1280},
	HeroBadge:    Stat{"0", "invented places in 97 test chats"},
	Location:     "Ho Chi Minh City, Vietnam · UTC+7",
	Availability: "Open to full-time roles and contract work from January 2027",
	AvailShort:   "Open to work from Jan 2027 · HCMC, UTC+7",
	Email:        "trinhttd.it@gmail.com",
	CVURL:        "static/Trinh_Tran_CV.pdf", // public version: no phone number
	Profiles: []Link{
		{"GitHub", "https://github.com/trinhtran-it"},
		{"LinkedIn", "https://www.linkedin.com/in/trinh-tran-it"},
		{"Upwork", "https://www.upwork.com/freelancers/~012d67ad17710e2883"},
	},
	Services: []Service{
		{"Backend and microservices",
			"Node.js services (AdonisJS, NestJS) talking over RabbitMQ events and RPC, on MongoDB, MySQL, " +
				"PostgreSQL and Redis. Domain-Driven Design (bounded contexts, domain events), design documents " +
				"and cross-service impact review before release."},
		{"Payments you can trust",
			"Stripe, GMO-PG and Veritrans integrations, and payout services. Idempotent and safe to retry, " +
				"so a timeout never charges or pays someone twice."},
		{"AI features in your product",
			"Claude API agents with tool use, answers built from your own data, an eval suite that measures " +
				"every prompt change, and spending caps that keep costs predictable."},
		{"Full-stack delivery",
			"React and Next.js frontends, AWS and Vercel, Terraform, CI/CD on GitHub Actions, " +
				"and tests at every level."},
	},
	Featured: Featured{
		Name:    "Ask Mai",
		Tagline: "AI travel concierge for tourists",
		Status:  "Working prototype · Dec 2026 – now",
		LiveURL: "https://ask-mai.vercel.app",
		Problem: "A general AI chatbot will happily recommend a restaurant that closed last year, or never " +
			"existed. Tourists can't tell the difference.",
		Built: "A chat guide in five languages (English, Korean, Chinese, Japanese and Russian) that helps " +
			"tourists in Ho Chi Minh City plan their days, using only places someone has checked in person. " +
			"The AI looks places up with tools, and every place card and timed plan is built from database " +
			"records, so the model cannot invent a place.",
		Stats: []Stat{
			{"98%", "pass rate on a 97-conversation eval set"},
			{"0", "invented places in evaluation"},
			{"556", "tests in CI on every pull request"},
			{"$0.0005", "median AI cost per conversation"},
		},
		Points: []Point{
			{"Evaluation.", "A 97-conversation test set with automated AI grading: 98% pass rate, 0 invented places, " +
				"and all 6 prompt-injection cases passed. Every prompt version is measured, at about $0.10 per full run."},
			{"Planning tools.", "Travel time, weather, opening hours and the buffer before a flight are checked by a " +
				"plan validator before the tourist sees the plan, then drawn on a map (PostGIS, MapLibre)."},
			{"Cost and safety.", "A monthly spending cap enforced before every AI call, rate limits, budget alerts, " +
				"and error reports with personal data removed. Median AI cost is $0.0005 per conversation."},
			{"Deployment.", "Production infrastructure is defined in Terraform with remote state in HCP Terraform: " +
				"Vercel, Neon Postgres, Upstash Redis and generated secrets, with the database protected from deletion. " +
				"Production deploys only from a manual GitHub Actions workflow that requires CI to pass first and " +
				"ends with a smoke test."},
			{"Quality.", "319 unit, 129 integration and 108 end-to-end tests run in CI on every pull request. " +
				"Lighthouse accessibility score: 100."},
		},
		BrokeText: "I added wheelchair and family filters. When nothing nearby matched, the model kept widening " +
			"the search, again and again. The eval suite caught it: only 3 of 6 cases passed. Now an empty result " +
			"lists nearby categories that do match, or tells the model not to search again, and it answers after " +
			"one or two searches.",
		Shots: []Shot{
			{"static/img/askmai-start.jpg", "Ask Mai start screen with suggested questions and quick plans",
				"Ask in five languages, typed or spoken", 900, 1018},
			{"static/img/askmai-plan.jpg", "A timed day plan with stops drawn on a map",
				"A timed plan, validated and drawn on a map", 900, 1055},
		},
		Stack: []string{"Next.js", "TypeScript", "Claude API (tool use)", "PostgreSQL / PostGIS", "Drizzle",
			"Redis", "Terraform", "Vercel", "Vitest", "Playwright", "GitHub Actions"},
	},
	Showcases: []Showcase{{
		ID:      "lo-to",
		Name:    "Lô Tô",
		Tagline: "a Tết game night on the\u00a0web",
		Status:  "Finished · Dec 2026 · private family release",
		Lead: "A TV is the stage, every phone is a ticket, and relatives far away join by link. Lô tô is the " +
			"Vietnamese New Year bingo, where a caller sings a verse before each number. I built a private " +
			"version for my family: free, with no money or prizes.",
		Video: Video{
			Loop:      "static/video/lo-to-loop.mp4",
			LoopAlt:   "A verse appears on the TV, then the number 39 lands on the TV and on every phone at once",
			Src:       "static/video/lo-to.mp4",
			Poster:    "static/img/loto-poster.jpg",
			FullStill: "static/img/loto-title.jpg",
			FullLabel: "Watch the full demo (1:37, with sound)",
			Credit:    "Voice made with Piper and the VAIS-1000 corpus (CC BY 4.0).",
			Width:     1280, Height: 720,
		},
		Stats: []Stat{
			{"2.6 s", "longest cut-off when the live server was restarted mid-round"},
			{"0", "numbers lost or repeated: 500 clients in 50 rooms, 1,769 calls"},
			{"~550", "automated tests, including real-browser runs"},
			{"70 KB", "loaded on a first visit, before any audio"},
		},
		Does: "Guests join with a link or a QR code, with no account or app. The server draws the numbers and " +
			"calls them by itself: an original verse is read by a voice, then the number appears on every screen " +
			"at once. Players call “Kinh!” when a row is full, the server checks the row, and more than one player " +
			"can win. In Vietnamese and English, and easy for grandparents.",
		Points: []Point{
			{"A round survives anything.", "Each call is saved before it is sent, and every event is numbered. " +
				"A phone that missed one notices the gap and asks for the whole state. On the real site, a forced " +
				"restart cut players off for at most 2.6 seconds, and nothing was lost."},
			{"On time, without an always-on server.", "Each room is a Cloudflare Durable Object with its own " +
				"SQLite database. An alarm wakes it for each call, and it sleeps in between. Alarms can run twice " +
				"or late, so the time of the next call is saved together with each call."},
			{"Nobody has to trust the server.", "Every player gets a fingerprint of the draw order before the " +
				"first number, and can check it after the round."},
			{"Light.", "A first visit loads about 70 KB before any audio."},
		},
		Shot: Shot{"static/img/loto-phone.jpg", "A player's ticket on a phone, with the KINH button lit up",
			"Every phone is a ticket", 540, 1169},
		Stack: []string{"TypeScript", "Preact", "Cloudflare Workers", "Durable Objects", "SQLite", "Web Audio",
			"Vitest", "Playwright"},
		CTA: Link{"The game is private. Ask me for a live demo", "#contact"},
	}},
	Jobs: []Job{
		{
			Role:   "Founding engineer, C2C booking platform for the Japanese market",
			Period: "2019 – 2026",
			Summary: "Customers book a licensed professional to come to their home, on iOS, Android and web. " +
				"I worked on it from the first commit to a production system of 10+ microservices, in a team of 8–10.",
			Points: []Point{
				{"Search from minutes to seconds.", "Redesigned how provider availability is stored, so provider " +
					"search went from several minutes to a few seconds."},
				{"Payments.", "Integrated Stripe, GMO-PG and Veritrans, and built the therapist payout service as " +
					"its own context, with idempotent, retry-safe processing so a payment or payout is never applied twice."},
				{"Domain-driven design.", "Built and maintained services in a platform split into bounded contexts " +
					"by business capability (accounts, bookings, matching, payments, payouts, reviews, notifications), " +
					"each owning its own data and business rules. Contexts integrate through domain events over " +
					"RabbitMQ (e.g. booking confirmed, cancelled, completed), with RPC only where an immediate answer " +
					"is needed. Scheduled jobs run through AWS CloudWatch and Lambda."},
				{"Technical leadership.", "Act as Technical Project Lead when needed: analyse requirements with the " +
					"business side, model the domain and write design documents (PlantUML), and review cross-service " +
					"impact before release."},
				{"Quality.", "Unit test coverage above 80%; load testing with k6."},
			},
		},
	},
	Earlier: "Full-stack developer at Designveloper (2018–2019, Node.js and React on a document-editing web app) " +
		"and Rakumo Vietnam (2015–2018, websites and backend systems for Japanese clients).",
	Projects: []Project{
		{
			Name:    "slotd",
			Tagline: "Booking engine in Go",
			Body: "1,000 concurrent requests for one time slot give exactly one winner, verified 20 times under " +
				"Go's race detector. Transactional outbox to NATS JetStream, idempotency keys, and a job queue " +
				"where every job finishes even if a worker is killed. 3,351 requests/s at 26 ms p95.",
			Stack: []string{"Go", "PostgreSQL", "NATS JetStream", "OpenTelemetry", "k6"},
			Links: []Link{
				{"Code on GitHub", "https://github.com/trinhtran-it/slotd"},
				{"Design notes", "https://github.com/trinhtran-it/slotd#design-notes"},
			},
		},
		{
			Name:    "oss-pulse",
			Tagline: "Daily data pipeline for GitHub activity",
			Body: "Loads 30M events a month through Spark, BigQuery and dbt, orchestrated by Airflow, with all " +
				"infrastructure in Terraform. Partitioning cut query scan size by 99.7%; a full month costs " +
				"about $2 to run.",
			Stack: []string{"Python", "GCP", "Spark", "dbt", "Airflow", "Terraform"},
			Links: []Link{
				{"Code on GitHub", "https://github.com/trinhtran-it/oss-pulse"},
				{"Live dashboard", "https://datastudio.google.com/reporting/b792d5da-dff2-41cb-b080-cb675a64c5ca"},
			},
		},
	},
	Games: []Project{
		{
			Name:    "Ghost Market (Chợ Âm Dương)",
			Tagline: "Horror story game for the web",
			Shots: []Shot{
				{Src: "static/img/ghostmarket-1.jpg", Alt: "The market gate at midnight, drawn like a woodblock print: an old man at his table, red lanterns, and long-haired figures walking in", Width: 960, Height: 540},
				{Src: "static/img/ghostmarket-2.jpg", Alt: "A rice stall with ghostly customers; a whisper says: whoever tastes it stays to wash the bowls", Width: 960, Height: 540},
				{Src: "static/img/ghostmarket-3.jpg", Alt: "A stall of paper offerings: a paper house with a padlocked door, paper animals and a telephone", Width: 960, Height: 540},
				{Src: "static/img/ghostmarket-4.jpg", Alt: "A mirror seller beside five mirrors, with three choices for the player", Width: 960, Height: 540},
			},
			Body: "You walk alive into a midnight market where every price is said twice, and the whispered one is " +
				"real. Five endings, in Vietnamese and English, with Vietnamese voices. Built without a game engine: " +
				"the scenes are drawn in code, in the style of Đông Hồ woodblock prints. 48 unit tests, plus " +
				"end-to-end runs that play ten whole nights. Made with Claude; the voices are synthesised.",
			Stack: []string{"TypeScript", "Vite", "SVG", "Web Audio", "Vitest", "Playwright"},
			Clip: &Clip{ID: "ghost-market-clip", Src: "static/video/ghostmarket.mp4", Still: "static/img/ghostmarket-2.jpg",
				Label: "Watch a scene (0:27)", Width: 1280, Height: 720},
			Links: []Link{
				{"Demo on request", "#contact"},
			},
		},
		{
			Name:    "Seventh Month: Don't Answer (Tháng Bảy Đừng Trả Lời)",
			Tagline: "Folk-horror puzzle game for the web",
			Shots: []Shot{
				{Src: "static/img/thangbay-2.jpg", Alt: "An evening alley in Saigon, with neighbours and children sitting outside", Width: 960, Height: 480},
				{Src: "static/img/thangbay-1.jpg", Alt: "A fire burning in a dark corridor, with three choices for the player", Width: 960, Height: 480},
				{Src: "static/img/thangbay-3.jpg", Alt: "A dark stairwell at floor 2: your mother's voice, right behind you", Width: 960, Height: 480},
				{Src: "static/img/thangbay-4.jpg", Alt: "A livestream on a phone loses its connection while the chat keeps talking", Width: 960, Height: 480},
			},
			Body: "Five chapters and three endings, in Vietnamese and English, built without a game engine: the art " +
				"is SVG drawn in code, lit by a WebGL2 renderer, and the sound effects are synthesised with Web Audio. " +
				"The Vietnamese voices are AI-generated recordings. Frame pacing cut the first room's CPU use from 84% " +
				"to 29% in Chrome and from 134% to 22% in Safari. 210 unit tests, plus end-to-end runs that play all " +
				"five chapters.",
			Stack: []string{"TypeScript", "Vite", "SVG", "WebGL2", "Web Audio", "Vitest", "Playwright"},
			Clip: &Clip{ID: "seventh-month-clip", Src: "static/video/seventhmonth.mp4", Still: "static/img/thangbay-3.jpg",
				Label: "Watch a scene (0:27)", Width: 1280, Height: 720},
			Links: []Link{
				{"Demo on request", "#contact"},
			},
		},
	},
	HowIWork: []string{
		"I own features end to end: requirements, design document, code, tests, release.",
		"I write things down. Clear written updates and design notes, so you always know where the work stands across time zones.",
		"I use Claude Code every day, with project rules and review, to ship faster without lowering quality.",
		"Based in UTC+7, with a few hours of overlap with Europe or the US evening.",
	},
	ContactLine: "Looking for a senior engineer for your backend, payments or AI feature?",
}
