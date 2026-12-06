package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDashboardRequiresProfileID(t *testing.T) {
	handler, _, _ := testAPI(t)
	rec := httptestNewGet(t, handler, "/api/v1/dashboard")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "X-Profile-Id") {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestTwoProfilesIsolated(t *testing.T) {
	handler, _, _ := testAPI(t)

	regA := postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"alpha@example.com"}`)
	if regA.Code != http.StatusCreated {
		t.Fatalf("register a %d %s", regA.Code, regA.Body.String())
	}
	idA := authProfileID(t, regA.Body.Bytes())
	regB := postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"beta@example.com"}`)
	if regB.Code != http.StatusCreated {
		t.Fatalf("register b %d %s", regB.Code, regB.Body.String())
	}
	idB := authProfileID(t, regB.Body.Bytes())
	if idA == idB {
		t.Fatal("profiles should differ")
	}

	rr := postJSON(t, handler, idA, http.MethodPut, "/api/v1/profile",
		`{"displayName":"Alpha Learner","goalType":"project","goalText":"Alpha goal","dailyBudgetMinutes":20}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("update a %d %s", rr.Code, rr.Body.String())
	}
	rr = postJSON(t, handler, idB, http.MethodPut, "/api/v1/profile",
		`{"displayName":"Beta Learner","goalType":"project","goalText":"Beta goal","dailyBudgetMinutes":25}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("update b %d %s", rr.Code, rr.Body.String())
	}

	dashA := getWithProfile(t, handler, idA, "/api/v1/dashboard")
	if dashA.Code != http.StatusOK {
		t.Fatalf("dashboard a %d", dashA.Code)
	}
	if !strings.Contains(dashA.Body.String(), "Alpha Learner") {
		t.Fatalf("dashboard a %s", dashA.Body.String())
	}
	dashB := getWithProfile(t, handler, idB, "/api/v1/dashboard")
	if dashB.Code != http.StatusOK {
		t.Fatalf("dashboard b %d", dashB.Code)
	}
	if !strings.Contains(dashB.Body.String(), "Beta Learner") {
		t.Fatalf("dashboard b %s", dashB.Body.String())
	}
	if strings.Contains(dashB.Body.String(), "Alpha Learner") {
		t.Fatal("beta dashboard leaked alpha profile")
	}
}

func authProfileID(t *testing.T, body []byte) int64 {
	t.Helper()
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	m, _ := env.Data.(map[string]any)
	idf, _ := m["profileId"].(float64)
	if idf <= 0 {
		t.Fatalf("missing profileId in %s", body)
	}
	return int64(idf)
}

func httptestNewGet(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
