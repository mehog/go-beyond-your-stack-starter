package app

import (
	"context"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/learning"
)

func TestUpsertProfileSkillUpdatesGap(t *testing.T) {
	ctx := context.Background()
	apiApp, profileID := testAdvisorAPI(t)

	if err := apiApp.UpsertProfileSkill(ctx, profileID, ProfileSkillInput{
		GraphSkillID: 221,
		Level:        "working",
		Years:        3,
	}); err != nil {
		t.Fatal(err)
	}
	d, err := apiApp.LoadDashboard(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range d.Gap {
		if step.GraphSkillID == 221 {
			t.Fatal("expected API off gap after reaching working target")
		}
	}
}

func TestDeleteProfileSkill(t *testing.T) {
	ctx := context.Background()
	apiApp, profileID := testAdvisorAPI(t)
	if err := apiApp.DeleteProfileSkill(ctx, profileID, learning.GraphKey(233)); err != nil {
		t.Fatal(err)
	}
	st, err := apiApp.Service.LoadProfileState(ctx, profileID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.ProfileSkills[learning.GraphKey(233)]; ok {
		t.Fatal("git should be removed")
	}
}
