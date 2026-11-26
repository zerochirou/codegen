package codegen

import (
	"io/fs"
	"testing"
)

func TestBundledAssetsIncludeSkills(t *testing.T) {
	requiredFiles := []string{
		".agents/skills/create-pr/SKILL.md",
		".agents/skills/codegen/SKILL.md",
		".agents/skills/codegen-memory/SKILL.md",
		".agents/skills/architect/SKILL.md",
		".agents/skills/build/SKILL.md",
		".agents/skills/review/SKILL.md",
		".agents/skills/ship/SKILL.md",
		".agents/skills/recall/SKILL.md",
		".agents/skills/remember/SKILL.md",
	}
	for _, rel := range requiredFiles {
		data, err := fs.ReadFile(BundledSkills, rel)
		if err != nil {
			t.Fatalf("missing embedded asset %s: %v", rel, err)
		}
		if len(data) == 0 {
			t.Fatalf("embedded asset %s is empty", rel)
		}
	}
}
