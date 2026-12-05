package learning

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed skill_tasks.json
var embeddedSkillTasks []byte

var tasksByGraphID map[int64]string

func init() {
	tasksByGraphID = make(map[int64]string)
	var raw map[string]string
	if err := json.Unmarshal(embeddedSkillTasks, &raw); err != nil {
		return
	}
	for idStr, task := range raw {
		var id int64
		if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
			continue
		}
		tasksByGraphID[id] = task
	}
}

// PracticeTask returns deterministic exercise copy for a path/gap step.
func PracticeTask(t *Taxonomy, key SkillKey, customNames map[int64]string) string {
	if key.GraphID != 0 {
		if task, ok := tasksByGraphID[key.GraphID]; ok && task != "" {
			return task
		}
	}
	name := t.Name(key, customNames)
	return fmt.Sprintf("Practice %s in a small exercise for your goal.", name)
}
