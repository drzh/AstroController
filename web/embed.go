package web

import "embed"

//go:embed *.html *.css *.js *.svg
var Files embed.FS

//go:embed inspect
var Inspect embed.FS
