package codegen

import "embed"

// BundledSkills embeds all workflow, memory, and PR skills bundled with codegen.
//
//go:embed all:.agents/skills all:.agents/rules
var BundledSkills embed.FS
