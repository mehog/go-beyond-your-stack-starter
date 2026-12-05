package learning

import "testing"

func TestParseSkillKey(t *testing.T) {
	k, err := ParseSkillKey("g:221")
	if err != nil || k.GraphID != 221 {
		t.Fatalf("got %+v %v", k, err)
	}
	_, err = ParseSkillKey("bad")
	if err == nil {
		t.Fatal("expected error")
	}
}
