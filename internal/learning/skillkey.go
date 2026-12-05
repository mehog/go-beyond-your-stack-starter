package learning

import (
	"fmt"
	"strconv"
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
	if k.CustomID != 0 {
		return fmt.Sprintf("c:%d", k.CustomID)
	}
	return ""
}

// ParseSkillKey decodes g:ID or c:ID strings used in API and forms.
func ParseSkillKey(raw string) (SkillKey, error) {
	parts := strings.SplitN(strings.TrimSpace(raw), ":", 2)
	if len(parts) != 2 {
		return SkillKey{}, fmt.Errorf("invalid skill key")
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return SkillKey{}, err
	}
	switch parts[0] {
	case "g":
		return GraphKey(id), nil
	case "c":
		return CustomKey(id), nil
	default:
		return SkillKey{}, fmt.Errorf("invalid skill key prefix")
	}
}

func NormalizeSkillName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
