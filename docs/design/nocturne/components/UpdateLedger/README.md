# UpdateLedger

The Home page's "Latest updates" section: one Featured update with a live screenshot beside a flat Update ledger of the next few. It answers "what has Daniel been working on?"

## What the consumer provides

- **Featured update**: the most recently updated project that has a screenshot and is not this site itself (the home page never features a screenshot of itself). Its thumbnail path and alt text, name, short date ("Sep 6"), tagline and latest note.
- **Update ledger**: the three newest projects by `Updates[0].Date` other than the featured one, newest first. A project newer than the featured one (BitOfBytes, usually) still appears here.
- The recent count for the eyebrow: every update (latest and previous, across all projects) within the rolling 30-day `RecentWindow`, not the calendar month. "1 update" or "N updates"; omit the count when zero.
- The featured update and each ledger row render the project's `Updates[0].Note` directly.

## Markup

```html
<section class="nc-wrap nc-section" aria-labelledby="latest-title">
  <div class="nc-section__titles">
    <p class="nc-eyebrow">Changelog · 6 updates in the last 30 days</p>
    <h2 class="nc-heading nc-heading--section" id="latest-title">Latest <span class="nc-em">updates.</span></h2>
  </div>
  <div class="nc-latest">
    <a class="nc-featured" href="/projects/dined">
      <img class="nc-featured__shot" src="…" alt="…" width="520" height="390" loading="lazy">
      <span class="nc-featured__meta">
        <span class="nc-featured__head"><span class="nc-featured__name">Dined</span><span class="nc-featured__date">Sep 6</span></span>
        <span class="nc-featured__tagline">Proof that nobody actually agreed on dinner.</span>
        <span class="nc-featured__note">Improved visit reliability under load and tightened redirect safety.</span>
      </span>
    </a>
    <div class="nc-ledger">
      <a class="nc-ledger__row" href="/projects/bitofbytes">
        <span class="nc-ledger__date">Sep 24</span>
        <span class="nc-ledger__body"><span class="nc-ledger__name">BitOfBytes</span><span class="nc-ledger__note">…</span></span>
      </a>
      <!-- two more rows -->
      <a class="nc-link-arrow nc-ledger__all" href="/updates">See all updates <svg>…</svg></a>
    </div>
  </div>
</section>
```

## Layout

The featured project and ledger sit side by side on wide screens and stack on smaller screens. Without a feature the ledger spans the full width. See [the live stylesheet](../../../../../static/styles.css) for type, spacing and breakpoints.

- The featured link combines a single screenshot, project name, short date, italic tagline and latest note. Hovering highlights the name.
- Each ledger row links the date, name and note together. Hovering underlines the name. On phones the note sits below the name and date.
- “See all updates” links to `/updates` after the rows.
