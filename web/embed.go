package web

import "embed"

// DistFS stores built frontend assets for the annotate command.
//
//go:embed dist/*
var DistFS embed.FS
