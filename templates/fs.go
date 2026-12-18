package templates

import "embed"

//go:embed *.gohtml */*.gohtml
var FS embed.FS
