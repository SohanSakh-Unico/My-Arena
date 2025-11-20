package impl

import (
	"encoding/json"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/user_store"
	"io"
	"net/http"
)

// handleLookupContacts handles the lookup contacts endpoint
func handleLookupContacts(w http.ResponseWriter, r *http.Request, params api.LookupContactsParams) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Get phone numbers from query parameters
	phoneNumbers := params.Pn
	if len(phoneNumbers) == 0 {
		return fmt.Errorf("phone numbers are required")
	}

	// Find users by phone numbers
	users, err := user_store.FindUsersByPhoneNumbers(r.Context(), phoneNumbers)
	if err != nil {
		return fmt.Errorf("failed to find users: %v", err)
	}

	// Create database client
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Convert UserDetails to ContactInfo and check if current user is following each contact
	var contacts = make([]api.ContactInfo, 0)
	for _, user := range users {
		if user.UserID == *userInfo.UserID {
			continue
		}
		isFollowing, err := db.IsUserFollowing(r.Context(), *userInfo.UserID, user.UserID)
		if err != nil {
			return fmt.Errorf("failed to check follow status: %v", err)
		}

		contact := api.ContactInfo{
			UserId:      &user.UserID,
			Username:    &user.Username,
			FirstName:   &user.FirstName,
			LastName:    &user.LastName,
			Email:       &user.Email,
			PhoneNumber: &user.PhoneNumber,
			Following:   &isFollowing,
			Picture:     user.Picture,
		}

		contacts = append(contacts, contact)
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the contacts
	return json.NewEncoder(w).Encode(contacts)
}

// handleLookupContacts handles the lookup contacts endpoint
func handleLookupContactsPost(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %v", err)
	}

	// Parse request body
	var lookupReq api.ContactLookupRequest
	if err := json.Unmarshal(body, &lookupReq); err != nil {
		return fmt.Errorf("failed to parse request body: %v", err)
	}

	// Find users by phone numbers
	users, err := user_store.FindUsersByPhoneNumbers(r.Context(), *lookupReq.PhoneNumbers)
	if err != nil {
		return fmt.Errorf("failed to find users: %v", err)
	}

	// Create database client
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Convert UserDetails to ContactInfo and check if current user is following each contact
	var contacts = make([]api.ContactInfo, 0)
	for _, user := range users {
		if user.UserID == *userInfo.UserID {
			continue
		}
		isFollowing, err := db.IsUserFollowing(r.Context(), *userInfo.UserID, user.UserID)
		if err != nil {
			return fmt.Errorf("failed to check follow status: %v", err)
		}

		contact := api.ContactInfo{
			UserId:      &user.UserID,
			Username:    &user.Username,
			FirstName:   &user.FirstName,
			LastName:    &user.LastName,
			Email:       &user.Email,
			PhoneNumber: &user.PhoneNumber,
			Following:   &isFollowing,
			Picture:     user.Picture,
		}

		contacts = append(contacts, contact)
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the contacts
	return json.NewEncoder(w).Encode(contacts)
}

// handleGetFollowed handles the get followed users endpoint
func handleGetFollowed(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Create database client
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Get users that the current user is following
	following, err := db.GetUserFollowing(r.Context(), *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("failed to get followed users: %v", err)
	}

	// Extract user IDs from following relationships
	var followedIDs []string
	for _, follow := range following {
		followedIDs = append(followedIDs, follow.FollowedID)
	}

	// Find user details for followed users
	var contacts = make([]api.ContactInfo, 0)
	if len(followedIDs) > 0 {
		users, err := user_store.FindUsersByUserIds(r.Context(), followedIDs)
		if err != nil {
			return fmt.Errorf("failed to find users: %v", err)
		}

		TRUE := true
		// Convert UserDetails to ContactInfo
		for _, user := range users {
			contacts = append(contacts, api.ContactInfo{
				UserId:      &user.UserID,
				Username:    &user.Username,
				FirstName:   &user.FirstName,
				LastName:    &user.LastName,
				Email:       &user.Email,
				PhoneNumber: &user.PhoneNumber,
				Following:   &TRUE, // User is following these contacts
				Picture:     user.Picture,
			})
		}
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the contacts
	return json.NewEncoder(w).Encode(contacts)
}

// handleGetFollowers handles the get followers endpoint
func handleGetFollowers(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Create database client
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Get users who are following the current user
	followers, err := db.GetUserFollowers(r.Context(), *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("failed to get followers: %v", err)
	}

	// Extract user IDs from follower relationships
	var followerIDs []string
	for _, follow := range followers {
		followerIDs = append(followerIDs, follow.FollowerID)
	}

	// Find user details for followers
	var contacts = make([]api.ContactInfo, 0)
	if len(followerIDs) > 0 {
		users, err := user_store.FindUsersByUserIds(r.Context(), followerIDs)
		if err != nil {
			return fmt.Errorf("failed to find users: %v", err)
		}

		// Convert UserDetails to ContactInfo and check if current user is following each follower
		for _, user := range users {
			isFollowing, err := db.IsUserFollowing(r.Context(), *userInfo.UserID, user.UserID)
			if err != nil {
				return fmt.Errorf("failed to check follow status: %v", err)
			}

			contacts = append(contacts, api.ContactInfo{
				UserId:      &user.UserID,
				Username:    &user.Username,
				FirstName:   &user.FirstName,
				LastName:    &user.LastName,
				Email:       &user.Email,
				PhoneNumber: &user.PhoneNumber,
				Following:   &isFollowing,
				Picture:     user.Picture,
			})
		}
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the contacts
	return json.NewEncoder(w).Encode(contacts)
}

// handleSetFollowStatus handles the set follow status endpoint
func handleSetFollowStatus(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %v", err)
	}

	// Parse request body
	var followRefs []api.FollowRef
	if err := json.Unmarshal(body, &followRefs); err != nil {
		return fmt.Errorf("failed to parse request body: %v", err)
	}

	// Create database client
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Process each follow reference
	for i, ref := range followRefs {
		if ref.Follow {
			// Follow the user
			err = db.FollowUser(r.Context(), *userInfo.UserID, ref.UserId)
			if err != nil {
				return fmt.Errorf("failed to follow user %s: %v", ref.UserId, err)
			}
		} else {
			// Unfollow the user
			err = db.UnfollowUser(r.Context(), *userInfo.UserID, ref.UserId)
			if err != nil {
				return fmt.Errorf("failed to unfollow user %s: %v", ref.UserId, err)
			}
		}

		// Update the follow status in the response
		followRefs[i].Follow, err = db.IsUserFollowing(r.Context(), *userInfo.UserID, ref.UserId)
		if err != nil {
			return fmt.Errorf("failed to check follow status for user %s: %v", ref.UserId, err)
		}
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the updated follow references
	return json.NewEncoder(w).Encode(followRefs)
}
