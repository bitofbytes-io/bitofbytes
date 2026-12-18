# Screenshot

How project screenshots are framed: one lifted hero shot, then a flat two-up gallery.

- **Hero** shows the complete screenshot, scaled to fit. The detail image may differ from the list thumbnail.
- **Gallery** (`nc-shots` of `figure.nc-shot`): two columns, 24px gap, images cropped from the top at 548:520, `radius-lg`, `line-image` border. The caption row puts the screenshot title (600, `ink`) left and its note (`ink-subtle`) right.
- Every image needs real `alt` text from the project's screenshot data. Screenshots link to the full-size file, so they work without JavaScript.
- **Viewer** (`nc-viewer`): Project pages with a gallery include a native `<dialog>` and defer `static/screenshot-viewer.js`. The script opens the dialog when a visitor selects a gallery link inside `[data-nc-shots]`. It shows the full image on a dark scrim with its title, note and "N of M" count, close, previous and next buttons (44px round, `line-control` border), and wraps around. The browser supplies the focus trap, Escape to close and focus return to the clicked link; the script adds the left and right arrow keys and a click on the backdrop to close. Ctrl, Cmd, Shift and middle clicks still open the plain link. On phone the previous and next buttons sit under the image.
