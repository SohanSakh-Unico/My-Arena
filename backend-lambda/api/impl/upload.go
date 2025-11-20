package impl

import (
	"encoding/json"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"net/http"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
)

// handleCreatePresignedUrls handles the create presigned URLs endpoint
func handleCreatePresignedUrls(w http.ResponseWriter, r *http.Request) error {
	// Parse the request body
	var requests []api.PresignedUrlRequest
	if err := json.NewDecoder(r.Body).Decode(&requests); err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	// Create the response
	var responses []api.PresignedUrlResponse

	// Process each request
	for _, req := range requests {
		// Store metadata and get upload URL
		id, presignedUrl, err := util.StoreMetadataAndGetUploadURL(r.Context(), req)
		if err != nil {
			return fmt.Errorf("failed to create presigned URL: %v", err)
		}

		// Add the response
		responses = append(responses, api.PresignedUrlResponse{
			Id:  id,
			Url: &presignedUrl,
		})
	}

	// Return the response
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(responses)
}
