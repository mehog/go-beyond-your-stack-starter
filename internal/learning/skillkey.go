package learning

import (
	"fmt"
	"strings"
)

// SkillKey identifies a graph skill or a profile-scoped custom skill.
type SkillKey struct {
	GraphID  int64 // 0 if custom
	CustomID int64 // 0 if graph
}

func GraphKey(id int64) SkillKey {
	return SkillKey{GraphID: id}
}

func CustomKey(id int64) SkillKey {
	return SkillKey{CustomID: id}
}

func (k SkillKey) String() string {
	if k.GraphID != 0 {
		return fmt.Sprintf("g:%d", k.GraphID)
	}
	return fmt.Sprintf("c:%d", k.CustomID)
}

func NormalizeSkillName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
