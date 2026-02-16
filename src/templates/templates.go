package templates

import "embed"

//go:embed layouts
var Layouts embed.FS

//go:embed pages
var Pages embed.FS

//go:embed partials
var Partials embed.FS
