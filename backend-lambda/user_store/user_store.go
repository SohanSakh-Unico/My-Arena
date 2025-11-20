package user_store

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog/log"
	"os"
	"strings"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
)

type UserDetails struct {
	UserID      string  `json:"user_id"`
	Username    string  `json:"username"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	Email       string  `json:"email"`
	PhoneNumber string  `json:"phone_number"`
	Picture     *string `json:"picture,omitempty"`
}

func FindUsersByPhoneNumbers(ctx context.Context, phoneNumbers []string) ([]UserDetails, error) {
	if len(phoneNumbers) == 0 {
		return nil, fmt.Errorf("phone numbers list cannot be empty")
	}

	var users = make([]UserDetails, 0)

	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to create database client: %v", err)
	}

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}

	cognitoClient := cognitoidentityprovider.NewFromConfig(cfg)
	userPoolID := os.Getenv("USER_POOL_ID")

	input := &cognitoidentityprovider.ListUsersInput{
		UserPoolId: aws.String(userPoolID),
	}

	pager := cognitoidentityprovider.NewListUsersPaginator(cognitoClient, input)
	for pager.HasMorePages() {
		output, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list users: %w", err)
		}

		for _, user := range output.Users {
			var userPhone string
			details := UserDetails{
				UserID:   *user.Username,
				Username: *user.Username,
			}

			for _, attr := range user.Attributes {
				switch *attr.Name {
				case "phone_number":
					userPhone = *attr.Value
				case "given_name":
					details.FirstName = *attr.Value
				case "family_name":
					details.LastName = *attr.Value
				case "email":
					details.Email = *attr.Value
				}
			}

			for _, searchPhone := range phoneNumbers {
				if len(searchPhone) > 4 && len(userPhone) > 0 && strings.HasSuffix(userPhone, searchPhone) {

					details.PhoneNumber = userPhone

					settings, err := db.GetOrCreateUserSettings(ctx, *user.Username)
					if err != nil {
						log.Ctx(ctx).Warn().Err(err).Msg("Failed to get user settings")
					}

					err = enrichUserDetailsWithPicture(ctx, &details, settings)
					if err != nil {
						log.Ctx(ctx).Warn().Err(err).Msg("Failed to enrich user details")
					}

					users = append(users, details)
					break
				}
			}

		}
	}

	return users, nil
}

func enrichUserDetailsWithPicture(ctx context.Context, user *UserDetails, settings *persistence.UserSettings) error {
	id := user.UserID
	if settings != nil && settings.ProfileImageId != "" {
		id = settings.ProfileImageId
	}

	url, err := util.GetUserPicture(ctx, id)
	if err != nil {
		return err
	}
	user.Picture = &url
	return nil
}

func FindUsersByUserId(ctx context.Context, userId string) (*UserDetails, error) {
	users, err := FindUsersByUserIds(ctx, []string{userId})
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, fmt.Errorf("user not found")
	}
	return &users[0], nil
}

func FindUsersByUserIds(ctx context.Context, userIds []string) ([]UserDetails, error) {
	if len(userIds) == 0 {
		return nil, fmt.Errorf("userId numbers list cannot be empty")
	}

	var users []UserDetails

	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to create database client: %v", err)
	}

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}

	cognitoClient := cognitoidentityprovider.NewFromConfig(cfg)

	userPoolID := os.Getenv("USER_POOL_ID")

	for _, userId := range userIds {
		input := &cognitoidentityprovider.ListUsersInput{
			UserPoolId: aws.String(userPoolID),
			Filter:     aws.String(fmt.Sprintf("sub = \"%s\"", userId)),
		}

		output, err := cognitoClient.ListUsers(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to list users: %w", err)
		}

		for _, user := range output.Users {
			details := UserDetails{
				UserID:   *user.Username,
				Username: *user.Username,
			}

			for _, attr := range user.Attributes {
				switch *attr.Name {
				case "given_name":
					details.FirstName = *attr.Value
				case "family_name":
					details.LastName = *attr.Value
				case "email":
					details.Email = *attr.Value
				case "phone_number":
					details.PhoneNumber = *attr.Value
				}
			}

			settings, err := db.GetOrCreateUserSettings(ctx, *user.Username)
			if err != nil {
				log.Ctx(ctx).Warn().Err(err).Msg("Failed to get user settings")
			} else {

				err := enrichUserDetailsWithPicture(ctx, &details, settings)
				if err != nil {
					log.Ctx(ctx).Warn().Err(err).Msg("Failed to enrich user details")
				}
			}

			users = append(users, details)
		}
	}

	return users, nil
}

func GetFullUserInfo(ctx context.Context, userInfo *auth.UserInfo) error {
	// Create DynamoDB client
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}
	settings, err := db.GetOrCreateUserSettings(ctx, *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("unable to get or create user settings: %v", err)
	}

	onboardingStatus := string(settings.OnboardingStatus)
	userInfo.OnBoardingStatus = &onboardingStatus

	err = EnrichUserInfoWithPicture(ctx, userInfo, settings)
	if err != nil {
		log.Ctx(ctx).Warn().Err(err).Msg("Failed to enrich user details")
	}
	return nil
}

func EnrichUserInfoWithPicture(ctx context.Context, user *auth.UserInfo, settings *persistence.UserSettings) error {
	id := settings.ProfileImageId
	if id == "" {
		id = *user.UserID
	}
	url, err := util.GetUserPicture(ctx, id)
	if err != nil {
		return err
	}
	user.Picture = &url
	return nil
}

// PaginatedUserResult represents a paginated result of user details
type PaginatedUserResult struct {
	Items     []UserDetails `json:"items"`
	NextToken string        `json:"next_token,omitempty"`
}

// PaginationToken represents the internal structure of the pagination token
type PaginationToken struct {
	CognitoToken *string `json:"cognito_token"`
	LastIndex    int     `json:"last_index"`
}

func FindUsers(ctx context.Context, searchString string, pageSize int, nextToken string) (PaginatedUserResult, error) {
	// Validate inputs
	if searchString == "" {
		return PaginatedUserResult{}, fmt.Errorf("search string cannot be empty")
	}
	if pageSize <= 0 {
		pageSize = 20 // Default page size
	}

	// Split and lowercase search terms
	terms := strings.Fields(searchString)
	for i, term := range terms {
		terms[i] = strings.ToLower(term)
	}

	// Get database client
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return PaginatedUserResult{}, fmt.Errorf("unable to create database client: %v", err)
	}

	// Get Cognito client
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return PaginatedUserResult{}, fmt.Errorf("unable to load SDK config: %v", err)
	}
	cognitoClient := cognitoidentityprovider.NewFromConfig(cfg)
	userPoolID := os.Getenv("USER_POOL_ID")

	// Prepare result
	result := PaginatedUserResult{
		Items: []UserDetails{},
	}

	// Parse pagination token
	var paginationToken string
	var skipCount int
	if nextToken != "" {
		tokenBytes, err := base64.StdEncoding.DecodeString(nextToken)
		if err != nil {
			return PaginatedUserResult{}, fmt.Errorf("invalid pagination token format: %w", err)
		}

		var token PaginationToken
		if err := json.Unmarshal(tokenBytes, &token); err != nil {
			return PaginatedUserResult{}, fmt.Errorf("invalid pagination token data: %w", err)
		}

		if token.CognitoToken != nil {
			paginationToken = *token.CognitoToken
		}
		skipCount = token.LastIndex
	}

	// Prepare Cognito request
	input := &cognitoidentityprovider.ListUsersInput{
		UserPoolId: aws.String(userPoolID),
	}
	if paginationToken != "" {
		input.PaginationToken = aws.String(paginationToken)
	}

	// Get users from Cognito
	resp, err := cognitoClient.ListUsers(ctx, input)
	if err != nil {
		return PaginatedUserResult{}, fmt.Errorf("failed to list users: %w", err)
	}

	// Process users
	var nextCognitoToken string
	var lastProcessedIndex int

	if resp.PaginationToken != nil {
		nextCognitoToken = *resp.PaginationToken
	}

	// Find matching users
	for i := skipCount; i < len(resp.Users) && len(result.Items) < pageSize; i++ {
		user := resp.Users[i]

		// Extract user details
		details := UserDetails{
			UserID:   *user.Username,
			Username: *user.Username,
		}

		// Extract attributes
		for _, attr := range user.Attributes {
			switch *attr.Name {
			case "given_name":
				details.FirstName = *attr.Value
			case "family_name":
				details.LastName = *attr.Value
				/*case "email":
					details.Email = *attr.Value
				case "phone_number":
				 	 details.PhoneNumber = *attr.Value*/
			}
		}

		// Check if user matches search terms
		if matchesAllTerms(details, terms) {
			// Enrich with profile picture
			settings, err := db.GetOrCreateUserSettings(ctx, details.UserID)
			if err != nil {
				log.Ctx(ctx).Warn().Err(err).Msg("Failed to get user settings")
			} else {
				err = enrichUserDetailsWithPicture(ctx, &details, settings)
				if err != nil {
					log.Ctx(ctx).Warn().Err(err).Msg("Failed to enrich user details")
				}
			}

			// Add to results
			result.Items = append(result.Items, details)
		}

		// Update last processed index
		lastProcessedIndex = i + 1
	}

	// Generate next token if we have a full page and more results available
	if len(result.Items) == pageSize && (lastProcessedIndex < len(resp.Users) || nextCognitoToken != "") {
		var token PaginationToken

		if lastProcessedIndex < len(resp.Users) {
			// We have more users in the current page
			token.LastIndex = lastProcessedIndex
			if paginationToken != "" {
				token.CognitoToken = aws.String(paginationToken)
			}
		} else {
			// We need to move to the next page
			token.LastIndex = 0
			token.CognitoToken = aws.String(nextCognitoToken)
		}

		tokenBytes, err := json.Marshal(token)
		if err != nil {
			return result, fmt.Errorf("failed to create pagination token: %w", err)
		}

		result.NextToken = base64.StdEncoding.EncodeToString(tokenBytes)
	}

	return result, nil
}

// matchesAllTerms checks if all search terms match at least one field of the user details
func matchesAllTerms(user UserDetails, terms []string) bool {
	for _, term := range terms {
		if !matchesTerm(user, term) {
			return false
		}
	}
	return true
}

// matchesTerm checks if a single term matches any field of the user details
func matchesTerm(user UserDetails, term string) bool {
	firstName := strings.ToLower(user.FirstName)
	lastName := strings.ToLower(user.LastName)
	email := strings.ToLower(user.Email)
	phoneNumber := strings.ToLower(user.PhoneNumber)

	return strings.Contains(firstName, term) ||
		strings.Contains(lastName, term) ||
		strings.Contains(email, term) ||
		strings.Contains(phoneNumber, term)
}
