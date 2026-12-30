package web

import "embed"

//go:embed index.html app.css app.js favicon.svg
var FS embed.FS
