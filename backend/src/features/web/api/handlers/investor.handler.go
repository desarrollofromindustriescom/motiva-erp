package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"motiva-erp/backend/src/features/data/modules/cashbalance"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
	"motiva-erp/backend/src/interfaces/models"
)

/**
 * Page of the active investments of the investor that makes the request (its own
 * panel). It receives no id & the status of the payload is ignored, so an investor
 * can only read its own active investments.
 */
func QueryMyInvestments(response http.ResponseWriter, request *http.Request) {
	payload, ok := readPayload[controller.InvestmentsQueryPayload](response, request)

	if !ok {
		return
	}

	ctx := request.Context()
	currentSession := ctx.Value("session").(*models.Session)

	investments, err := cashbalance.GetInvestorInvestments(ctx, currentSession.User.ID, repository.UsrAllProfiles, "active", payload.Page, payload.Size)

	if err != nil {
		if errors.Is(err, repository.UsrErrNotFound) || errors.Is(err, repository.CbErrNotFound) {
			http.Error(response, repository.HttpNotFound, http.StatusNotFound)
			return
		}

		slog.Error("Error getting the investments of the investor",
			"event", "handlers.QueryMyInvestments.GetInvestorInvestments",
			"error", err,
		)

		http.Error(response, repository.HttpInternalServerError, http.StatusInternalServerError)
		return
	}

	preview := &controller.EpPreview[controller.InvestmentsPagePreview]{
		Success: true,
		Data:    investments,
	}

	response.Header().Set(repository.HeadContentType, repository.ValMimeJson)
	response.WriteHeader(http.StatusOK)
	json.NewEncoder(response).Encode(preview)
}

/**
 * Cancellation request made by the investor for its own investments, same form &
 * rules as the one registered for it (see CreateCancellation)
 */
func CreateMyCancellation(response http.ResponseWriter, request *http.Request) {
	currentSession := request.Context().Value("session").(*models.Session)

	createCancellation(response, request, currentSession.User.ID, repository.UsrAllProfiles)
}
