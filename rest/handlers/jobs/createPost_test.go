package jobs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/khairozzaman91/JobPortal-Backend/service"
)

func TestCreatePost_Unauthorized(t *testing.T) {
	handler := &JobHandler{}

	req := httptest.NewRequest(
		http.MethodPost,
		"/jobs",
		strings.NewReader(`{"title":"Backend Engineer"}`),
	)

	recorder := httptest.NewRecorder()

	handler.CreatePost(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestCreatePost_InvalidJSON(t *testing.T) {
	handler := &JobHandler{
		service:             nil,
		subscriptionService: nil,
	}

	_ = service.JobService(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/jobs",
		strings.NewReader("{invalid json"),
	)

	recorder := httptest.NewRecorder()

	handler.CreatePost(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}
