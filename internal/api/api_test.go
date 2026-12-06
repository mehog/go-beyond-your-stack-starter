package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mehog/go-beyond-your-stack/internal/advisor"
	"github.com/mehog/go-beyond-your-stack/internal/app"
	"github.com/mehog/go-beyond-your-stack/internal/learning"
	"github.com/mehog/go-beyond-your-stack/internal/store"
)

func TestDashboardJSON(t *testing.T) {
	handler, _, demoID := testAPI(t)
	rr := getWithProfile(t, handler, demoID, "/api/v1/dashboard")
	rec := rr
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(env.Data)
	if !strings.Contains(string(raw), "Demo Developer") {
		t.Fatal("expected profile in dashboard data")
	}
}

func TestDashboardPlanErrorWithInvalidWaiver(t *testing.T) {
	handler, apiApp, demoID := testAPI(t)
	seedInvalidAPIWaiver(t, apiApp, demoID)
	rr := getWithProfile(t, handler, demoID, "/api/v1/dashboard")
	rec := rr
	var env envelope
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	raw, _ := json.Marshal(env.Data)
	if !strings.Contains(string(raw), "cannot waive") {
		t.Fatal("expected plan error in dashboard")
	}
	if !strings.Contains(string(raw), "Demo Developer") {
		t.Fatal("expected profile still loaded")
	}
}

func TestGapWaiveAPIRejected(t *testing.T) {
	handler, apiApp, demoID := testAPI(t)
	rr := postJSON(t, handler, demoID, http.MethodPost, "/api/v1/gap/waivers", `{"graphSkillId":221}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
	st, err := apiApp.Service.Store.LoadDashboard(context.Background(), demoID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Waivers[learning.GraphKey(221)]; ok {
		t.Fatal("API waiver should not persist")
	}
}

func TestAdvisorRequestSimulateFailure503(t *testing.T) {
	apiApp, demoID := testAPIApp(t)
	srv := httptest.NewServer(mountHandler(apiApp))
	t.Cleanup(srv.Close)
	apiApp.AdvisorSimulateV1Base = srv.URL + "/v1"

	rr := postJSONAt(t, srv.URL, demoID, http.MethodPost, "/api/v1/advisor/request", `{"simulateFailure":true}`)
	if rr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("simulate status %d %s", rr.StatusCode, rr.Body)
	}
	if !strings.Contains(rr.Body, "unchanged") {
		t.Fatalf("expected path unchanged message %s", rr.Body)
	}
	st, err := apiApp.Service.Store.LoadDashboard(context.Background(), demoID)
	if err != nil {
		t.Fatal(err)
	}
	if st.PendingProposal != nil {
		t.Fatal("simulate failure should not save a proposal")
	}
}

func TestAdvisorRequestSuccess(t *testing.T) {
	handler, apiApp, demoID := testAPI(t)
	apiApp.AdvisorSimulateV1Base = "http://127.0.0.1:0/v1"
	rr := postJSON(t, handler, demoID, http.MethodPost, "/api/v1/advisor/request", `{}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
}

func TestGapWaiveDockerAccepted(t *testing.T) {
	handler, _, demoID := testAPI(t)
	rr := postJSON(t, handler, demoID, http.MethodPost, "/api/v1/gap/waivers", `{"graphSkillId":13}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
}

func TestProfileUpdate(t *testing.T) {
	handler, apiApp, demoID := testAPI(t)
	rr := postJSON(t, handler, demoID, http.MethodPut, "/api/v1/profile", `{"displayName":"Updated Name","goalType":"project","goalText":"Ship it","dailyBudgetMinutes":25}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
	st, err := apiApp.Service.Store.LoadDashboard(context.Background(), demoID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Profile.DisplayName != "Updated Name" {
		t.Fatalf("profile %+v", st.Profile)
	}
}

func TestDemoReset(t *testing.T) {
	apiApp, demoID := testAPIApp(t)
	apiApp.DemoResetEnabled = true
	handler := mountHandler(apiApp)
	_ = apiApp.Service.Store.WaiveGraphSkill(context.Background(), demoID, 13)
	rr := postJSON(t, handler, demoID, http.MethodPost, "/api/v1/demo/reset", `{}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
	var env envelope
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	m, _ := env.Data.(map[string]any)
	newIDf, _ := m["profileId"].(float64)
	newID := int64(newIDf)
	st, err := apiApp.Service.Store.LoadDashboard(context.Background(), newID)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Waivers) != 0 {
		t.Fatal("expected waivers cleared")
	}
}

func TestAuthRegisterLogin(t *testing.T) {
	handler, _, _ := testAPI(t)
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"learner@example.com"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("register status %d %s", rr.Code, rr.Body.String())
	}
	rr = postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"learner@example.com"}`)
	if rr.Code != http.StatusConflict {
		t.Fatalf("duplicate register status %d %s", rr.Code, rr.Body.String())
	}
	rr = postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/login", `{"email":"unknown@example.com"}`)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("login unknown status %d %s", rr.Code, rr.Body.String())
	}
	rr = postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/login", `{"email":"learner@example.com"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("login ok status %d %s", rr.Code, rr.Body.String())
	}
}

func TestAuthDemo(t *testing.T) {
	handler, _, _ := testAPI(t)
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/demo", `{}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("demo login status %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "demo@demo.com") {
		t.Fatalf("expected demo email in %s", rr.Body.String())
	}
}

func TestDemoResetForbiddenForNonDemoProfile(t *testing.T) {
	apiApp, demoID := testAPIApp(t)
	apiApp.DemoResetEnabled = true
	handler := mountHandler(apiApp)
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"not-demo@example.com"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("register %d", rr.Code)
	}
	var env envelope
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	m, _ := env.Data.(map[string]any)
	userPID := int64(m["profileId"].(float64))
	rr = postJSON(t, handler, userPID, http.MethodPost, "/api/v1/demo/reset", `{}`)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("non-demo reset status %d %s", rr.Code, rr.Body.String())
	}
	_ = demoID
}

func TestDashboardIncludesProfileIsDemo(t *testing.T) {
	handler, _, demoID := testAPI(t)
	rec := getWithProfile(t, handler, demoID, "/api/v1/dashboard")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"isDemo":true`) {
		t.Fatalf("expected isDemo true in %s", rec.Body.String())
	}
}

func TestAuthRegisterClearedOnDemoReset(t *testing.T) {
	apiApp, demoID := testAPIApp(t)
	apiApp.DemoResetEnabled = true
	handler := mountHandler(apiApp)
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"reset-me@example.com"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("register %d", rr.Code)
	}
	rr = postJSON(t, handler, demoID, http.MethodPost, "/api/v1/demo/reset", `{}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("reset %d %s", rr.Code, rr.Body.String())
	}
	rr = postJSON(t, handler, 0, http.MethodPost, "/api/v1/auth/register", `{"email":"reset-me@example.com"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("re-register after reset status %d %s", rr.Code, rr.Body.String())
	}
}

func TestMetaGraphPicks(t *testing.T) {
	handler, _, _ := testAPI(t)
	rr := httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, rr)
	body := rec.Body.String()
	for _, name := range []string{"Playwright", "Kubernetes", "GraphQL", "REST API"} {
		if !strings.Contains(body, name) {
			t.Fatalf("missing %q", name)
		}
	}
	if !strings.Contains(body, "graphSkills") {
		t.Fatal("expected graphSkills in meta")
	}
	if strings.Contains(body, `"aiPoweredGraph":true`) {
		t.Fatal("aiPoweredGraph should default false in tests")
	}
}

func TestGraphSuggestForbiddenWhenFlagOff(t *testing.T) {
	handler, _, _ := testAPI(t)
	rr := postJSON(t, handler, 0, http.MethodPost, "/api/v1/graph/suggest", `{"goalType":"project","goalText":"Build an API"}`)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
}

func TestGapCustomRequirement(t *testing.T) {
	handler, _, demoID := testAPI(t)
	rr := postJSON(t, handler, demoID, http.MethodPost, "/api/v1/gap/requirements", `{"customSkillName":"Internal CMS"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body.String())
	}
	rec := getWithProfile(t, handler, demoID, "/api/v1/dashboard")
	body := rec.Body.String()
	if !strings.Contains(body, "Internal CMS") {
		t.Fatalf("expected custom skill in dashboard %s", body)
	}
}

func TestDashboardGapAPISkipLocked(t *testing.T) {
	handler, _, demoID := testAPI(t)
	rec := getWithProfile(t, handler, demoID, "/api/v1/dashboard")
	body := rec.Body.String()
	if !strings.Contains(body, `"canSkip":false`) || !strings.Contains(body, "Required by REST API") {
		t.Fatalf("expected API skip lock in gap, got %s", body)
	}
}

func testAPI(t *testing.T) (http.Handler, *app.API, int64) {
	t.Helper()
	apiApp, demoID := testAPIApp(t)
	return mountHandler(apiApp), apiApp, demoID
}

func testAPIApp(t *testing.T) (*app.API, int64) {
	t.Helper()
	tax, err := learning.LoadTaxonomy()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := learning.NewPrerequisiteGraph(learning.DefaultPrerequisites())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "app.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	id, err := st.EnsureDemoProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	svc := &app.Service{
		Store:    st,
		Taxonomy: tax,
		Prereqs:  pg,
		Advisor:  &advisor.StaticAdvisor{Out: advisor.ProposalPayload{BridgeNotes: "test"}},
	}
	return &app.API{
		Service:          svc,
		DemoResetEnabled: true,
	}, id
}

func getWithProfile(t *testing.T, handler http.Handler, profileID int64, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	setProfileIDHeader(req, profileID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func setProfileIDHeader(req *http.Request, profileID int64) {
	if profileID > 0 {
		req.Header.Set(profileIDHeader, strconv.FormatInt(profileID, 10))
	}
}

func mountHandler(apiApp *app.API) http.Handler {
	csrf := NewCSRF()
	srv := &Server{App: apiApp, CSRF: csrf}
	mux := http.NewServeMux()
	srv.Mount(mux)
	return CORSMiddleware(csrf.Middleware(mux))
}

func sessionAndCSRF(t *testing.T, handler http.Handler) (cookie string, token string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("session %d", rec.Code)
	}
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	m, _ := env.Data.(map[string]any)
	token, _ = m["csrfToken"].(string)
	res := rec.Result()
	defer res.Body.Close()
	for _, c := range res.Cookies() {
		if c.Name == sessionCookie {
			cookie = c.Name + "=" + c.Value
		}
	}
	if token == "" || cookie == "" {
		t.Fatal("missing session")
	}
	return cookie, token
}

func postJSON(t *testing.T, handler http.Handler, profileID int64, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	cookie, token := sessionAndCSRF(t, handler)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(csrfHeader, token)
	req.Header.Set("Cookie", cookie)
	setProfileIDHeader(req, profileID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

type httpResponse struct {
	StatusCode int
	Body       string
}

func postJSONAt(t *testing.T, baseURL string, profileID int64, method, path, body string) httpResponse {
	t.Helper()
	cookie, token := sessionAt(t, baseURL)
	req, err := http.NewRequest(method, baseURL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(csrfHeader, token)
	req.Header.Set("Cookie", cookie)
	setProfileIDHeader(req, profileID)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return httpResponse{StatusCode: resp.StatusCode, Body: string(data)}
}

func sessionAt(t *testing.T, baseURL string) (cookie string, token string) {
	t.Helper()
	resp, err := http.Get(baseURL + "/api/v1/session")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var env envelope
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatal(err)
	}
	m, _ := env.Data.(map[string]any)
	token, _ = m["csrfToken"].(string)
	for _, c := range resp.Cookies() {
		if c.Name == sessionCookie {
			cookie = c.Name + "=" + c.Value
		}
	}
	if token == "" || cookie == "" {
		t.Fatal("missing session")
	}
	return cookie, token
}

func seedInvalidAPIWaiver(t *testing.T, apiApp *app.API, profileID int64) {
	t.Helper()
	if err := apiApp.Service.Store.WaiveGraphSkill(context.Background(), profileID, 221); err != nil {
		t.Fatal(err)
	}
}
