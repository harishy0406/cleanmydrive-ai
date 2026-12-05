package rulespack

import "embed"

//go:embed windows/*.yaml browsers/*.yaml gaming/*.yaml creators/*.yaml developers/*.yaml
var EmbeddedRules embed.FS
