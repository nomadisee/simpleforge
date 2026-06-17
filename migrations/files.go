// migrations/files.go
package migrations

import "embed"

//go:embed public/*.sql tenant/*.sql
var Files embed.FS
