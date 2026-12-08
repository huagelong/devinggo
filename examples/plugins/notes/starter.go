// Package notes provides the starter used by plugin:create.
package notes

import "embed"

//go:embed backend/main.go frontend plugin.json
var Starter embed.FS
