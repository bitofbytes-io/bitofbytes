# Timeline

The project's history in the detail page aside, newest first. It is the only place the latest update appears on a detail page.

- `ol.nc-timeline` with a 2px `line-strong` rail. Each `nc-timeline__item` has a `meta` date and one sentence in `ink` 16px.
- The newest item adds `nc-timeline__item--latest` (filled `accent` dot) and a `<b>latest</b>` tag after its date. Older items have hollow `line-control` dots.
- On a project page, show up to three dated update notes, newest first. The latest note comes from `LastUpdate` and `Notes`; the two older notes come from `PreviousUpdates`. Do not show a generic first-commit item or add a separate "latest update" box elsewhere on the page.

## Updates page

`/updates` lists every entry from `models.UpdatesOf(projects)` in one `ol.nc-timeline.nc-timeline--page`. Each `a.nc-timeline__entry` links the date, project name and note to the project page. Only the first date carries the “latest” marker. See [the live stylesheet](../../../../../static/styles.css) for layout and type.

`?project=<slug>` narrows the page to one project. The `nav.nc-filter` chips include “All projects” and one link per project with updates. The current chip carries `aria-current="true"`. Filtering changes the count, heading and feed link. An unknown slug shows the full list.

The project timeline ends with links to `/updates?project=<slug>` and `/projects/<slug>/feed.xml`.
