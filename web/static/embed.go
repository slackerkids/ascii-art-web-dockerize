package static

import "embed"

//go:embed *css *svg
var StaticFS embed.FS
