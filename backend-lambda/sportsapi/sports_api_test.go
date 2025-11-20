package sportsapi

import (
	"reflect"
	"testing"
)

func TestGetLeagues(t *testing.T) {
	tests := []struct {
		name     string
		country  int
		expected struct {
			numLeagues int
		}
	}{
		{
			name:    "Get all leagues",
			country: 5,
			expected: struct {
				numLeagues int
			}{
				numLeagues: 19,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GetLeagues(tt.country)
			if err != nil {
				t.Errorf("GetLeagues() error = %v", err)
			} else if !reflect.DeepEqual(len(*result), tt.expected.numLeagues) {
				t.Errorf("GetLeagues() = %v, expected %v", len(*result), tt.expected.numLeagues)
			}
		})
	}
}

func TestGetTeams(t *testing.T) {
	tests := []struct {
		name     string
		leagueId int
		season   string
		expected struct {
			numTeams int
		}
	}{
		{
			name:     "Get all leagues",
			leagueId: 12,
			season:   "2023-2024",
			expected: struct {
				numTeams int
			}{
				numTeams: 32,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GetLeagueSeasonTeams(tt.leagueId, tt.season)
			if err != nil {
				t.Errorf("GetTeams() error = %v", err)
			} else if !reflect.DeepEqual(len(*result), tt.expected.numTeams) {
				t.Errorf("GetTeams() = %v, expected %v", len(*result), tt.expected.numTeams)
			}
		})
	}
}

func TestGetGames(t *testing.T) {
	tests := []struct {
		name     string
		leagueId int
		season   string
		expected struct {
			numGames int
		}
	}{
		{
			name:     "Get games by time interval",
			leagueId: 12,
			season:   "2023-2024",
			expected: struct {
				numGames int
			}{
				numGames: 1377,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GetGamesByLeagueAndSeason(tt.leagueId, tt.season)
			if err != nil {
				t.Errorf("GetGames() error = %v", err)
			} else if !reflect.DeepEqual(len(*result), tt.expected.numGames) {
				t.Errorf("GetGames() = %v, expected %v", len(*result), tt.expected.numGames)
			}
		})
	}
}
