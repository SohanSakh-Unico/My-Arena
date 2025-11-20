package impl

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/user_store"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

func handleUser(w http.ResponseWriter, r *http.Request) error {
	if userInfo, err := getUserOrDie(r); err == nil {
		err = user_store.GetFullUserInfo(r.Context(), userInfo)
		if err != nil {
			return err
		}

		w.Header().Set("Content-Type", "application/json")

		return json.NewEncoder(w).Encode(userInfo)
	} else {
		return err
	}
}

func handleUpdateUser(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}
	settings, err := db.GetOrCreateUserSettings(r.Context(), *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("unable to get or create user settings: %v", err)
	}

	err = user_store.EnrichUserInfoWithPicture(r.Context(), userInfo, settings)
	if err != nil {
		log.Ctx(r.Context()).Warn().Err(err).Msg("Failed to enrich user details")
	}

	// Parse request body
	var updateRequest auth.UserInfo
	if err := json.NewDecoder(r.Body).Decode(&updateRequest); err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	// Only update onboarding status if it's provided in the request
	if updateRequest.OnBoardingStatus != nil {
		// Update user settings in the database
		settings.OnboardingStatus = persistence.OnboardingStatus(*updateRequest.OnBoardingStatus)

		if err := db.UpdateUserSettings(r.Context(), settings); err != nil {
			return fmt.Errorf("unable to update user settings: %v", err)
		}

		// Update the user info with the new onboarding status
		userInfo.OnBoardingStatus = updateRequest.OnBoardingStatus
	} else {
		// Set the current onboarding status in the response
		onboardingStatus := string(settings.OnboardingStatus)
		userInfo.OnBoardingStatus = &onboardingStatus
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the updated user info
	return json.NewEncoder(w).Encode(userInfo)
}

// handleGetUserPicturePresignedUrl generates a presigned URL for uploading a user's profile picture
func handleGetUserPicturePresignedUrl(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Get the bucket name from environment variable
	bucketName := util.GetAssetBucketName()
	if bucketName == "" {
		return fmt.Errorf("ASSETS_BUCKET environment variable not set")
	}

	// Create DynamoDB client
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to load SDK config: %v", err)
	}

	// Get current user settings

	settings, err := db.GetOrCreateUserSettings(r.Context(), *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("unable to get or create user settings: %v", err)
	}
	id := uuid.New().String()
	settings.ProfileImageId = id
	err = db.UpdateUserSettings(r.Context(), settings)
	if err != nil {
		return fmt.Errorf("unable to update user settings: %v", err)
	}

	// Derive the key from the user ID
	key := util.GetUserProfileKey(id)

	// Generate presigned URL
	url, err := util.GetPresignedURL(r.Context(), bucketName, key)
	if err != nil {
		return fmt.Errorf("failed to generate presigned URL: %v", err)
	}

	// Create response
	response := struct {
		URL       string `json:"url"`
		ExpiresAt int64  `json:"expires_at"`
	}{
		URL:       url,
		ExpiresAt: time.Now().Add(time.Hour).Unix(), // Expires in 1 hour
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the presigned URL
	return json.NewEncoder(w).Encode(response)
}
