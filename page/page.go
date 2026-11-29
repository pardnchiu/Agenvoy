package page

import "embed"

//go:embed index.html monitor config features public vendor.json
var FS embed.FS
