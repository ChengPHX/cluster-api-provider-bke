package crdembed

import (
	"embed"
)

//go:embed config/crd/bases
var CRDs embed.FS
