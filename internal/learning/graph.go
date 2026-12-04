package learning

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed skills.json
var embeddedSkills []byte

type GraphSkill struct {
	ID       int64
	Name     string
	ParentID *int64
}

type Taxonomy struct {
	ByID   map[int64]GraphSkill
	ByName map[string]int64
}

func LoadTaxonomy() (*Taxonomy, error) {
	return LoadTaxonomyJSON(embeddedSkills)
}

func LoadTaxonomyJSON(data []byte) (*Taxonomy, error) {
	var raw []struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse skills.json: %w", err)
	}
	t := &Taxonomy{
		ByID:   make(map[int64]GraphSkill, len(raw)),
		ByName: make(map[string]int64, len(raw)),
	}
	seen := make(map[int64]struct{}, len(raw))
	for _, item := range raw {
		if _, dup := seen[item.ID]; dup {
			return nil, fmt.Errorf("duplicate skill id %d", item.ID)
		}
		seen[item.ID] = struct{}{}
		t.ByID[item.ID] = GraphSkill{ID: item.ID, Name: item.Name, ParentID: item.ParentID}
		t.ByName[NormalizeSkillName(item.Name)] = item.ID
	}
	for id, sk := range t.ByID {
		if sk.ParentID != nil {
			if _, ok := t.ByID[*sk.ParentID]; !ok {
				return nil, fmt.Errorf("skill %d references missing parent %d", id, *sk.ParentID)
			}
		}
	}
	return t, nil
}

func (t *Taxonomy) Name(key SkillKey, customNames map[int64]string) string {
	if key.GraphID != 0 {
		if sk, ok := t.ByID[key.GraphID]; ok {
			return sk.Name
		}
		return fmt.Sprintf("skill#%d", key.GraphID)
	}
	if name, ok := customNames[key.CustomID]; ok {
		return name
	}
	return fmt.Sprintf("custom#%d", key.CustomID)
}
