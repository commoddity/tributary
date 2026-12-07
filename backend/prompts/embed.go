package prompts

import "embed"

// FS holds embedded Dotprompt files.
//
//go:embed all:*.prompt
var FS embed.FS
