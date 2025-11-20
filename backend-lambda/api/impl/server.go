package impl

import (
	"encoding/json"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"net/http"
)

type Server struct {
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) GetRoot(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		response := api.WelcomeMessage{
			Message: "Hello from the REST API proxy lambda!",
		}
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(response)
	})
}

func (s *Server) GetFollowed(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleGetFollowed(w, r)
	})

}

func (s *Server) SetFollowStatus(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleSetFollowStatus(w, r)
	})
}

func (s *Server) GetFollowers(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleGetFollowers(w, r)
	})
}

func (s *Server) LookupContacts(w http.ResponseWriter, r *http.Request, params api.LookupContactsParams) {
	wrap(w, func() error {
		return handleLookupContacts(w, r, params)
	})
}

func (s *Server) LookupContactsPost(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleLookupContactsPost(w, r)
	})
}

func (s *Server) GetFavoriteGames(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleGetFavoriteGames(w, r)
	})
}

func (s *Server) UpdateFavoriteGame(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleUpdateFavoriteGame(w, r)
	})
}

func (s *Server) GetUserFavouriteTeams(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleGetUserFavouriteTeams(w, r)
	})
}

func (s *Server) SetFavouriteTeamIds(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleSetFavouriteTeamIds(w, r)
	})
}

func (s *Server) GetGames(w http.ResponseWriter, r *http.Request, params api.GetGamesParams) {
	wrap(w, func() error {
		return handleGetGames(w, r, params)
	})
}

func (s *Server) GetGame(w http.ResponseWriter, r *http.Request, gameId string) {
	//TODO implement me
	panic("implement me")
}

func (s *Server) GetGamePost(w http.ResponseWriter, r *http.Request, gameId string) {
	wrap(w, func() error {
		return handleGetGamePost(w, r, gameId)
	})
}

func (s *Server) UpdateGamePost(w http.ResponseWriter, r *http.Request, gameId string) {
	wrap(w, func() error {
		return handleUpdateGamePost(w, r, gameId)
	})
}

func (s *Server) CreateGamePost(w http.ResponseWriter, r *http.Request, gameId string) {
	wrap(w, func() error {
		return handleCreateGamePost(w, r, gameId)
	})
}

func (s *Server) GetHealth(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		response := api.HealthStatus{
			Status:  "healthy",
			Version: "2.0.0",
		}
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(response)
	})
}

func (s *Server) GetLeagues(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleGetLeagues(w, r)
	})
}

func (s *Server) GetLeagueTeams(w http.ResponseWriter, r *http.Request, leagueId string) {
	wrap(w, func() error {
		return handleGetLeagueTeams(w, r, leagueId)
	})
}

func (s *Server) GetLeagueTeam(w http.ResponseWriter, r *http.Request, leagueId string, teamId string) {
	wrap(w, func() error {
		return handleGetLeagueTeam(w, r, leagueId, teamId)
	})
}

func (s *Server) GetOpenAPI(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleOpenAPI(w, r)
	})
}

func (s *Server) SearchPlaces(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleSearchPlaces(w, r)
	})
}

func (s *Server) CreatePresignedUrls(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleCreatePresignedUrls(w, r)
	})
}

func (s *Server) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleUser(w, r)
	})
}

func (s *Server) UpdateCurrentUserInfo(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleUpdateUser(w, r)
	})
}

func (s *Server) GetUserPicturePresignedUrl(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleGetUserPicturePresignedUrl(w, r)
	})
}

func (s *Server) ListUserPlaces(w http.ResponseWriter, r *http.Request) {
	wrap(w, func() error {
		return handleListUserPlaces(w, r)
	})
}

func (s *Server) UpsertPlace(w http.ResponseWriter, r *http.Request, placeId string) {
	wrap(w, func() error {
		return handleUpsertPlace(w, r, placeId)
	})
}
