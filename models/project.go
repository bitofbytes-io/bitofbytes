package models

type Project struct {
	Slug    string
	Name    string
	Summary string // Optional short introduction on the home page.
	Tagline string
	RepoURL string
	LiveURL string
	// HealthURL is the public endpoint the /status page polls.
	HealthURL       string
	LastUpdate      string
	FirstCommitDate string
	Notes           string
	// PreviousUpdates holds up to two older update notes, newest first.
	PreviousUpdates []ProjectUpdate
	// Hobby ties a project to one of the hobbies on the home page ("piano" or
	// "videogames"); it sets the eyebrow on the project's detail page.
	Hobby       string
	Tech        []string
	Highlights  []string
	Paragraphs  []string
	Screenshots []ProjectScreenshot
}

type ProjectUpdate struct {
	Date string
	Note string
}

type ProjectScreenshot struct {
	Hero  bool // Prefer this screenshot on the detail page.
	Title string
	Path  string
	Alt   string
	Note  string
}

func Projects() []Project {
	projects := []Project{
		{
			Slug:            "carma",
			Name:            "Carma",
			Summary:         "Service records and upcoming repairs for our cars.",
			Tagline:         "A shared household garage for maintenance history and what needs attention next.",
			RepoURL:         "https://github.com/bitofbytes-io/carma",
			LiveURL:         "https://carma.bitofbytes.io",
			HealthURL:       "https://carma.bitofbytes.io/health",
			LastUpdate:      "December 14, 2026",
			FirstCommitDate: "2026-07-31",
			Notes:           "Keeps the year and mileage on a vehicle form when another field is rejected, so fixing the name does not erase them. A photo that cannot be read shows an error and leaves the vehicle unchanged.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 1, 2026", Note: "Adds a Next 12 months forecast on the garage dashboard, listing each vehicle's expected services with a date and an estimated cost, plus a total. A record dated in the future no longer changes the current mileage or reminders until that date."},
				{Date: "November 30, 2026", Note: "Shows cost per mile on the vehicle page for the last 12 months and all time, each with the spend and mileage behind that figure."},
			},
			Tech: []string{
				"Go",
				"HTMX",
				"PostgreSQL",
				"Docker",
				"Google OIDC",
				"Filesystem/NFS receipt storage",
				"SMTP reminders",
			},
			Highlights: []string{
				"Keeps a shared household garage in one place so every approved user can see the same vehicles and maintenance context.",
				"Makes service and repair records searchable, with receipt attachments kept beside the history that explains them.",
				"Surfaces mileage- and time-based maintenance reminders before they are missed, then exports records to CSV when needed.",
			},
			Paragraphs: []string{
				"Carma is a private household vehicle-maintenance tracker for keeping every car's service history understandable. It brings vehicles, repairs, routine maintenance, vendors, costs, and receipts into one shared garage instead of scattering the details between glove boxes and memory.",
				"The app is designed around the next useful action: see what needs attention, open a vehicle's maintenance history, log the work, and set a time- or mileage-based reminder for the next interval. When the history needs to travel with a vehicle, it can be exported as CSV.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Local garage dashboard",
					Path:  "/static/projects/carma/local-garage-dashboard.webp",
					Alt:   "Carma local garage dashboard with a sample Ranger and an overdue oil-change reminder.",
					Note:  "Captured from a local Carma preview using clearly labelled sample data.",
				},
				{
					Title: "Local reminder settings",
					Path:  "/static/projects/carma/local-reminders.webp",
					Alt:   "Carma local reminder settings for a sample Ranger, showing an overdue oil-change interval.",
					Note:  "Captured from a local Carma preview using clearly labelled sample data.",
				},
			},
		},
		{
			Slug:            "noted",
			Name:            "Noted",
			Summary:         "A sheet music binder for the iPad on my piano.",
			Tagline:         "A private digital binder for finding and reading sheet music without breaking the flow.",
			RepoURL:         "https://github.com/bitofbytes-io/noted",
			LiveURL:         "https://noted.bitofbytes.io",
			HealthURL:       "https://noted.bitofbytes.io/api/health",
			LastUpdate:      "December 18, 2026",
			FirstCommitDate: "2026-07-13",
			Notes:           "Library search matches an opus number written in more than one way and highlights the matching part. Prepare keeps unsaved page edits while a save or reload is still finishing.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 14, 2026", Note: "Replacing a page in Prepare stays on that page, and Undo remains after the last page is removed. Reloading a draft clears the old selection and Undo history, and a favorite stays put when a status change fails."},
				{Date: "November 23, 2026", Note: "Adds a Half turn layout in page mode. Each turn moves half a page and the next one finishes it, and that choice stays on the device."},
			},
			Hobby: "piano",
			Tech: []string{
				"Go",
				"Angular",
				"TypeScript",
				"PDF.js",
				"PostgreSQL",
				"Google OIDC",
				"Docker",
				"Persistent PDF storage",
			},
			Highlights: []string{
				"Gives each approved user a separate digital binder for the scores they upload and keep organized.",
				"Finds a score by title or composer, then opens its PDF directly from the library.",
				"Supports page and auto-scroll reading modes, zoom, and saved per-score reader state on an iPad-friendly interface.",
			},
			Paragraphs: []string{
				"Noted is a private digital sheet-music binder for approved pianists. Each person keeps a separate library of PDF scores, can upload new pieces, and can find a familiar title or composer without searching through a physical stack of music.",
				"Its reader is made for a music stand: open a score in a full-screen, iPad-friendly view, choose page or auto-scroll mode, adjust zoom, and return to the saved reading state for that piece. The product stays focused on the binder and reader rather than practice, playback, or other music-learning features.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Local binder library",
					Path:  "/static/projects/noted/local-library.webp",
					Alt:   "Noted local library preview with a searchable score entry and a composer name.",
					Note:  "Captured from a local Noted preview with a rights-safe sample score.",
				},
				{
					Title: "Local iPad reader",
					Hero:  true,
					Path:  "/static/projects/noted/local-reader-ipad.webp",
					Alt:   "Noted local iPad-sized reader showing a score page and page-reading controls.",
					Note:  "Captured from a local Noted preview with a rights-safe sample score.",
				},
			},
		},
		{
			Slug:            "dined",
			Name:            "Dined",
			Summary:         "A log of where we ate and who picked the place.",
			Tagline:         "Proof that nobody actually agreed on dinner.",
			RepoURL:         "https://github.com/bitofbytes-io/dined",
			LiveURL:         "https://dined.bitofbytes.io",
			HealthURL:       "https://dined.bitofbytes.io/health",
			LastUpdate:      "December 18, 2026",
			FirstCommitDate: "2026-05-10",
			Notes:           "A rejected restaurant or visit edit keeps what you typed. Changing the address keeps the Google place you chose, and a save for a closed place explains why it did not go through.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 13, 2026", Note: "Search matches a place's name, address, city, category, and tags. The log page can find a place on Google or from a Maps link, and a restaurant you typed in can be linked to that place."},
				{Date: "November 23, 2026", Note: "Lets you add a restaurant to Want to Try by pasting a Google Maps link. The save form fills in the place, and a link that does not lead to a place shows an error and keeps what you pasted."},
			},
			Tech: []string{
				"Go",
				"HTMX",
				"Tailwind-style CSS",
				"PostgreSQL",
				"Goose",
				"Google Places API",
				"Docker Swarm",
			},
			Highlights: []string{
				"Logs restaurant visits with picker, attendee ratings, price level, tags, and notes so the family can remember what happened next time.",
				"Keeps public readonly browsing separate from authenticated write controls for adding visits and managing restaurant metadata.",
				"Wraps the workflow in a retro diner identity with booth, ticket-pad, and trophy-case screens.",
			},
			Paragraphs: []string{
				"Dined is a private family restaurant memory ledger for answering the question: have we eaten here before, who picked it, and did we like it? It tracks restaurants, dining visits, pickers, participant ratings, tags, and notes without trying to become a public review network.",
				"The app is built around a mobile-first logging workflow with Google Places lookup, a chronological public dine history, restaurant detail pages, and playful trophy-case stats. The visual direction leans into an authentic retro diner booth and jukebox feel so the product has a distinct personality around a simple family habit.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Booth home",
					Path:  "/static/projects/dined/booth-home.webp",
					Alt:   "Dined home screen with a retro diner booth scene and recent dine cards.",
					Note:  "Captured from the local Dined memory preview.",
				},
				{
					Title: "Trophy case",
					Path:  "/static/projects/dined/trophy-case.webp",
					Alt:   "Dined trophy case screen with record-style stats, a dining map, and top restaurant rankings.",
					Note:  "Captured from the live Dined trophy case.",
				},
			},
		},
		{
			Slug:            "permitpal",
			Name:            "PermitPal",
			Tagline:         "Your permit pal: less yelling, more tracking.",
			RepoURL:         "https://github.com/bitofbytes-io/permitpal",
			LiveURL:         "https://permitpal.bitofbytes.io",
			HealthURL:       "https://permitpal.bitofbytes.io/health",
			LastUpdate:      "December 18, 2026",
			FirstCommitDate: "2026-05-01",
			Notes:           "Dashboard saves work without JavaScript, keep what you typed when a value is rejected, and no longer drop a skill rating when two saves overlap. An empty hour field is rejected; enter 0 to clear the hours.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 14, 2026", Note: "A road-test readiness link to a skill hidden by the current filter shows every skill and scrolls to that row."},
				{Date: "November 16, 2026", Note: "Uses a dark palette when the device prefers dark colors, and shows badges for 10, 30, 45, and 60 total hours and for finishing the night hours. You can save a road-test appointment, and the page counts down to that date and warns when it falls before the permit hold ends or the hours are likely to come up short."},
			},
			Tech: []string{
				"Go",
				"HTMX",
				"Templ",
				"Tailwind CSS",
				"PostgreSQL",
				"Goose",
				"Docker",
			},
			Highlights: []string{
				"Shows permit-readiness progress at a glance so studying feels measurable instead of vague.",
				"Breaks the exam material into trackable practice areas and completion states.",
				"Keeps the workflow narrow: check progress, see weak spots, and decide what to study next.",
			},
			Paragraphs: []string{
				"PermitPal is for turning learner permit prep into a simple progress dashboard. It gives a driver-in-training a place to see what has been reviewed, what still needs attention, and whether the next study session should focus on signs, rules, or weak areas.",
				"The app is intentionally small and task-focused. Instead of becoming a general learning platform, it keeps the experience centered on readiness: open the dashboard, review the current state, and make the next study decision quickly.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Local dashboard",
					Path:  "/static/projects/permitpal/dashboard.webp",
					Alt:   "PermitPal local dashboard with progress meters and a skill mastery checklist.",
					Note:  "Captured from the local PermitPal preview at localhost:4600.",
				},
				{
					Title: "Mobile dashboard",
					Path:  "/static/projects/permitpal/dashboard-mobile.webp",
					Alt:   "PermitPal dashboard captured at a mobile viewport.",
					Note:  "Captured from the local in-memory workflow.",
				},
			},
		},
		{
			Slug:            "learnd",
			Name:            "Learn'd",
			Tagline:         "A personal learning journal for capturing and reviewing resources.",
			RepoURL:         "https://github.com/bitofbytes-io/learnd",
			LiveURL:         "https://learnd.bitofbytes.io",
			HealthURL:       "https://learnd.bitofbytes.io/health",
			LastUpdate:      "December 18, 2026",
			FirstCommitDate: "2026-01-02",
			Notes:           "Saving a link that is already in the journal asks before adding another copy, and the dashboard updates an entry in place as its status changes. A failed summary refresh keeps the text you typed.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 16, 2026", Note: "Lets you record when you watched or listened, separate from when you saved the entry, and uses that date on the dashboard and in reports. You can preview a YouTube watch history and then import it, keeping repeat watches and skipping entries that do not fit."},
				{Date: "November 11, 2026", Note: "Tells you when a saved resource could not be filled in or summarized, lets you show just those entries, and retries them together. A failed summary is marked on its entry."},
			},
			Tech: []string{
				"Go",
				"Templ",
				"Tailwind CSS",
				"PostgreSQL",
				"Goose",
				"JavaScript",
				"Playwright",
			},
			Highlights: []string{
				"Saves useful courses, articles, videos, and references into one private review space.",
				"Helps turn one-off learning links into a backlog that can be revisited later.",
				"Supports a personal workflow for tracking what was worth keeping and what should be reviewed next.",
			},
			Paragraphs: []string{
				"Learn'd is for capturing training material before it disappears into bookmarks, chat threads, or browser history. It gives learning resources a dedicated home so useful material can be saved, organized, and revisited when there is time to go deeper.",
				"The app is shaped around a private learning habit: collect the resource, remember why it mattered, and make it easier to come back to the right item later.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Resource journal",
					Path:  "/static/projects/learnd/dashboard.webp",
					Alt:   "Learn'd resource journal with a capture form and recent learning entries.",
					Note:  "Captured from the authenticated Learn'd live site.",
				},
				{
					Title: "Mobile capture",
					Path:  "/static/projects/learnd/mobile.webp",
					Alt:   "Learn'd mobile view showing the resource capture form and recent entries.",
					Note:  "Captured from the authenticated mobile workflow.",
				},
			},
		},
		{
			Slug:            "dejaview",
			Name:            "DejaView",
			Summary:         "Our family movie nights, one pick at a time.",
			Tagline:         "A family movie-night tracker for remembering picks, groups, and stats.",
			RepoURL:         "https://github.com/bitofbytes-io/dejaview",
			LiveURL:         "https://dejaview.bitofbytes.io",
			HealthURL:       "https://dejaview.bitofbytes.io/health",
			LastUpdate:      "December 18, 2026",
			FirstCommitDate: "2026-01-04",
			Notes:           "Signing in after a failed attempt still opens the page you asked for. Moving a movie saves only the drop you complete, and canceling the drag puts the list back.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 14, 2026", Note: "Deleting a movie returns you to the collection. Saving a rating leaves scores you did not change, including another person's rating on a page you already had open."},
				{Date: "November 18, 2026", Note: "Adds Picks Over Time to the Trophy Room, showing the movies added each month for the last 12 months and who picked them."},
			},
			Tech: []string{
				"Go",
				"Templ",
				"Tailwind CSS",
				"PostgreSQL",
				"Goose",
				"TMDB API",
			},
			Highlights: []string{
				"Organizes movie lists around repeat viewing, family picks, and collection context.",
				"Turns movie tracking into a browsable catalogue instead of a plain spreadsheet.",
				"Includes a stats page with funny trophies for family movie-night bragging rights.",
			},
			Paragraphs: []string{
				"DejaView is for keeping a personal movie collection understandable at a glance. It gives watched films and family movie-night lists a place to live, making it easier to remember what has been watched, what belongs together, and what might be worth revisiting.",
				"The experience is built around browsing and recognition: poster-forward entries, grouped lists, and enough detail to make the collection feel useful without turning movie tracking into busywork.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Movie collection",
					Path:  "/static/projects/dejaview/movie-collection-posters.webp",
					Alt:   "DejaView public movie collection in the Late Show design, posters grouped by family movie night lists.",
					Note:  "Captured from the public DejaView site.",
				},
				{
					Title: "Stats view",
					Path:  "/static/projects/dejaview/stats.webp",
					Alt:   "DejaView authenticated Trophy Room with family movie-night totals, the next movie night bonus and awards.",
					Note:  "Captured from the authenticated DejaView Trophy Room.",
				},
			},
		},
		{
			Slug:            "bitofbytes",
			Name:            "BitOfBytes",
			Tagline:         "The personal landing page and project portfolio for Daniel Waters.",
			RepoURL:         "https://github.com/bitofbytes-io/bitofbytes",
			LiveURL:         "https://www.bitofbytes.io",
			HealthURL:       "https://bitofbytes.io/health",
			LastUpdate:      "December 14, 2026",
			FirstCommitDate: "2024-06-29",
			Notes:           "Adds a playable two-octave piano on the home page. Notes hold until you let go, the keys follow reduced motion, and screenshot captions stay readable in light colors.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "November 19, 2026", Note: "Adds previous and next links on each project page, and the status page shows uptime over the last 24 hours. The updates page can show a single project, and each project has its own update feed."},
				{Date: "November 18, 2026", Note: "Shows a page in the site's design when an address does not match anything, with links to home, projects, and updates."},
			},
			Tech: []string{
				"Go",
				"HTML templates",
				"CSS",
				"Web Audio",
				"Docker",
			},
			Highlights: []string{
				"Presents resume details, contact links, and selected personal projects in one focused site.",
				"Gives each project room for screenshots, purpose, highlights, and links to the live app or code.",
				"Plays two octaves of sampled piano, with sustained chords, a key guide and a short melody.",
			},
			Paragraphs: []string{
				"BitOfBytes is the portfolio site for presenting who Daniel is, how to get in touch, and what personal projects are worth looking at. The project pages are meant to give each app enough context that a visitor can understand its purpose before opening the repo.",
				"The Midnight Counterpoint home page pairs a playable piano with a moonlit lake. The project list has its own links, so you can play a chord without leaving the page.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Home page",
					Path:  "/static/projects/bitofbytes/home.webp",
					Alt:   "Daniel Waters beside the moonlit piano and selected projects on BitOfBytes.",
					Note:  "Captured from a local build of BitOfBytes.",
				},
				{
					Title: "Project index",
					Path:  "/static/projects/bitofbytes/projects.webp",
					Alt:   "BitOfBytes projects with screenshots, dates and technology filters, sorted by most recent update.",
					Note:  "Captured from a local build of BitOfBytes.",
				},
			},
		},
		{
			Slug:            "anthology",
			Name:            "Anthology",
			Tagline:         "A two-tier catalogue for personal books, games, movies, and music.",
			RepoURL:         "https://github.com/bitofbytes-io/anthology",
			LiveURL:         "https://anthology.bitofbytes.io",
			HealthURL:       "https://anthology.bitofbytes.io/api/health",
			LastUpdate:      "December 15, 2026",
			FirstCommitDate: "2025-10-30",
			Notes:           "Assigning an item to a shelf no longer leaves it on two shelves when two assignments happen together.",
			PreviousUpdates: []ProjectUpdate{
				{Date: "December 14, 2026", Note: "The alphabet index follows the shelf filter, clearing a book's genre stays cleared, and Enter or Space opens a volume in a series. Overlapping edits to the same item no longer drop one of the changes."},
				{Date: "October 8, 2026", Note: "Added a CSV import preview with duplicate checks and explicit save, and improved book lookup using either ISBN format."},
			},
			Hobby: "videogames",
			Tech: []string{
				"Go",
				"Chi",
				"Angular",
				"Angular Material",
				"TypeScript",
				"PostgreSQL",
				"Google OAuth",
				"Google Books API",
			},
			Highlights: []string{
				"Catalogues books, games, movies, and music across one personal media inventory.",
				"Models where items physically live so shelves and storage locations are part of the collection.",
				"Supports import and lookup workflows for growing the catalogue without hand-entering every detail.",
			},
			Paragraphs: []string{
				"Anthology is for managing a personal media collection that spans formats: books, games, movies, music, and the places they are stored. It treats the catalogue as both a list of items and a map of where those items live.",
				"The app is aimed at collection maintenance. It helps add items, enrich them with useful metadata, import larger batches, and keep shelves or storage areas understandable over time.",
			},
			Screenshots: []ProjectScreenshot{
				{
					Title: "Catalogue dashboard",
					Path:  "/static/projects/anthology/catalogue.webp",
					Alt:   "Anthology catalogue table with filters and media items.",
					Note:  "Captured from the authenticated Anthology live site.",
				},
				{
					Title: "Shelves workflow",
					Path:  "/static/projects/anthology/shelves.webp",
					Alt:   "Anthology shelves screen showing storage locations and item counts.",
					Note:  "Captured from the authenticated shelves workflow.",
				},
			},
		},
	}

	return ByFirstCommit(projects)
}
