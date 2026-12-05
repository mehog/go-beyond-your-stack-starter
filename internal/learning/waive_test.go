package learning

import "testing"

func TestValidateWaiveRejectsAPI(t *testing.T) {
	in := testPlanInput()
	err := ValidateWaive(in, GraphKey(221))
	if err == nil {
		t.Fatal("expected error waiving API")
	}
}

func TestValidateWaiveAllowsDocker(t *testing.T) {
	in := testPlanInput()
	if err := ValidateWaive(in, GraphKey(13)); err != nil {
		t.Fatal(err)
	}
}
