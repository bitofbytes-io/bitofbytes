# Nocturne

Midnight Counterpoint is the current design for Daniel Waters’ portfolio. The piano belongs on Home. On a project page, the app takes its place.

## Sources

- [Live styles](../../../static/styles.css) define both color schemes, type, layout and components. The site serves this file directly. Keep [tokens.json](tokens.json) in sync.
- [Components](components/) includes static specimens. Run the Go site for the working keyboard, filters and viewer. The [Home](../../../static/projects/bitofbytes/home.webp) and [Projects](../../../static/projects/bitofbytes/projects.webp) previews are 1280 × 900 WebP captures.
- The [original system](https://claude.ai/artifact/3K9kPLTfxgeoVsRgiZH2ie), [page designs](https://claude.ai/artifact/MyWmR2h4hcnTgwGSB6kbBG), [earlier keyboard](https://claude.ai/artifact/9xLLZe6GRGPad5WcedBekm) and [canvas exports](mockups/) are historical references.

## Content fundamentals

- **Voice.** First person, plain and warm. Daniel talks about his own work: "I build live video and real-time collaboration software at Cisco." Never "we", never marketing superlatives.
- **No em dashes.** Anywhere: headings, copy, taglines, alt text, captions. Use a period, comma or colon instead. "Your permit pal: less yelling, more tracking." A middle dot (`·`) is fine as a separator in eyebrows and meta lines.
- **Casing.** Sentence case for headings and buttons ("See the projects", "Open live site"). The wordmark `bitofbytes` is always lower case. Eyebrows and definition-list labels are set uppercase by CSS; write them in normal case in the markup.
- **Headings with a turn.** Headings may carry one italic accent phrase: "Side *projects*", "Off the clock, *mostly keys.*", "Real-time video at work. *Small apps* at home." One italic phrase per heading, never more.
- **Dates.** "Sep 6, 2026" in meta and timelines; "Sep 6" in the Latest updates feature and ledger. Reserve relative times for service status.
- **Update notes.** One sentence, past tense, what changed for the user: "Improved visit reliability under load and tightened redirect safety." Store each note exactly as displayed, without a "Most recent work" lead-in.
- **Placeholders.** Never invent a piece, a game or a stat. In mockups, any missing personal detail stays a visible placeholder in brackets, like `[GAME YOU'RE PLAYING]`; on the live site that content is simply left out until Daniel supplies it.
- **No emoji.** Icons are inline stroke SVG (see Iconography).

## Visual foundations

- Night uses navy `#08152A`, ivory `#EEF3FB` and periwinkle `#ACCBFF`. Day follows the OS light preference, including the lake artwork. Use the stronger control border for controls and the fine line for row boundaries.
- Load the local fonts from `static/fonts/`. Instrument Serif carries names and headings. Give at most one phrase an italic accent. DM Sans carries the wordmark, reading text and controls. IBM Plex Mono carries numbers, dates and labels.
- The wrapper is 87% wide up to 1380px, with 20px side margins on phones. The Home hero splits 41/59 and stacks at 720px. Keep paragraphs near 65 characters per line and let filters wrap.
- Use numbered rows, shared rules, underlined primary links and simple inline icons. Keep focus visible, including when a visitor uses the arrow keys on the piano. Respect reduced motion for strikes, water ripples and entrances.
- The header uses a piano mark with the lowercase wordmark as the Home link. Keep Projects, About, Résumé and Get in touch visible on desktop. The mobile menu and footer also include Updates and Status. The footer carries the feed and contact links.

## Pages

- **Home** pairs the bio with the [two-octave keyboard](components/OctaveKeyboard/README.md). Four numbered project links follow. Keep the full catalogue count dynamic. Latest updates and the About band use the same data as before.
- **Projects** shows numbered rows with an optional recent badge, thumbnail, tagline, latest change, tech links and dates. Preserve the technology filter when sorting and the sort order when clearing the filter.
- **Project detail** pairs the title and actions with a full screenshot when available. Set `Hero` on a screenshot to override the thumbnail here. Keep prose, highlights, stack, timeline, gallery, previous and next links readable without JavaScript.
- **Updates** aligns dates, project links and notes. Keep the project filter in the URL and match the Atom feed to it.
- **Status** shows explicit states, response times, uptime and any recent failure. Preserve the collecting state and live snapshot.
- **Missing pages** use the shared header and footer with direct links to Home, Projects and Updates. Return HTTP 404 with no canonical URL and keep the page out of the index.

## Implementation

- The Go templates share `templates/base.gohtml`. Load the instrument script only on Home. Gallery links open in a native dialog with `static/screenshot-viewer.js` and still open their image when scripting is unavailable.
- Project content stays in `models/project.go`; display helpers (dates, sorting) are in `models/project_display.go`. "Recently updated" means `Updates[0].Date` within 30 days of the request (`models.RecentWindow`); the projects page sorts by `Updates[0].Date` unless `?sort=newest`, and `?tech=<name>` (case-insensitive, matched against `Project.Tech`) limits it to projects using that technology. The canonical URL stays `/projects` and the sitemap lists only that.
- The now ledger's values come from `models.CurrentActivities()`, written with the first letter capitalized as displayed. An empty field hides its value and its label suffix; the live site never shows a bracketed placeholder.
- The featured update is the most recently updated project with a screenshot whose slug is not `bitofbytes`; the ledger is the three newest by `Updates[0].Date` other than the featured one, so a project newer than the featured one (this site, usually) still appears.
