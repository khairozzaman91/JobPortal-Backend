package jobs

import (
	"encoding/json"
	"net/http"

	"github.com/khairozzaman91/JobPortal-Backend/domain"
	middlewares "github.com/khairozzaman91/JobPortal-Backend/rest/middleware"
	"github.com/khairozzaman91/JobPortal-Backend/utils"
)

func (h *JobHandler) CreatePost(w http.ResponseWriter, r *http.Request) {

	claims, ok := r.Context().Value("user").(middlewares.Claims)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	userID := uint(claims.Sub)

	// Check active subscription
	subscription, err := h.subscriptionService.GetActiveByUserID(int(userID))

	// Free user → monthly limit
	if err != nil || subscription == nil {

		jobCount, err := h.service.CountByUserThisMonth(userID)
		if err != nil {
			utils.SendError(
				w,
				http.StatusInternalServerError,
				"Failed to check job limit",
			)
			return
		}

		const freeLimit int64 = 3

		if jobCount >= freeLimit {
			utils.SendError(
				w,
				http.StatusForbidden,
				"Monthly job posting limit reached",
			)
			return
		}
	}

	var newJob domain.Job

	if err := json.NewDecoder(r.Body).Decode(&newJob); err != nil {
		utils.SendError(
			w,
			http.StatusBadRequest,
			"Give me valid json",
		)
		return
	}

	newJob.PostedBy = userID

	job, err := h.service.Store(newJob)
	if err != nil {
		utils.SendError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	utils.SendData(
		w,
		job,
		http.StatusCreated,
	)
}
