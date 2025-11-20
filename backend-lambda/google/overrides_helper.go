package google

import (
	"context"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"strings"
)

const (
	OverridesGSheet          = "1NJvxvwp3_0qatTAx9BQAkHTcEsTK-M0e_vy6SXnj3sg"
	LeaguesOverrideSheetName = "Leagues - Overrides"
)

type OverridesHelper struct {
	sheetData      map[string][]SheetData
	teamsOverrides map[string]*persistence.Team
	excludedTeams  map[string]bool
}

func (H *OverridesHelper) IsExcluded(teamId string) bool {
	exclude, ok := H.excludedTeams[teamId]
	return ok && exclude
}

func NewOverridesHelper() (*OverridesHelper, error) {
	data, err := ReadGoogleSheet(context.Background(), OverridesGSheet)
	if err != nil {
		return nil, err
	}
	teamsOverrides := make(map[string]*persistence.Team)
	excludeTeams := make(map[string]bool)
	for k, v := range data {
		if strings.HasPrefix(k, "Teams overrides") {
			for _, row := range v {
				teamId := row["Team ID"]
				code := row["Code"]
				color := row["Color1"]
				logo := row["Logo"]
				exclude := row["Exclude"]

				if exclude == "TRUE" {
					excludeTeams[teamId] = true
					continue
				}

				var colors []string
				if strings.TrimSpace(color) != "" {
					colors = []string{color}
				}

				teamsOverrides[teamId] = &persistence.Team{
					ID:     teamId,
					Code:   &code,
					Logo:   logo,
					Colors: colors,
				}

			}
		}
	}

	return &OverridesHelper{sheetData: data, teamsOverrides: teamsOverrides, excludedTeams: excludeTeams}, nil
}

func (H *OverridesHelper) GetLeaguesOverride() (map[string]*persistence.League, error) {
	rawData, ok := H.sheetData[LeaguesOverrideSheetName]
	if !ok {
		return nil, fmt.Errorf("the sheet %s doesn't exist", LeaguesOverrideSheetName)
	}

	resp := make(map[string]*persistence.League)
	for _, row := range rawData {
		sheetId := row["League ID"]
		name := row["Name"]
		logo := row["Logo"]
		resp[sheetId] = &persistence.League{
			ID:          sheetId,
			Name:        name,
			Description: "",
			Colors:      nil,
			Logo:        logo,
		}
	}

	return resp, nil
}

func (H *OverridesHelper) ApplyTeamOverrides(team *persistence.Team) {
	override, ok := H.teamsOverrides[team.ID]
	if !ok {
		return
	}

	if strings.TrimSpace(override.Logo) != "" {
		team.Logo = override.Logo
	}

	if strings.TrimSpace(*override.Code) != "" {
		team.Code = override.Code
	}

	if len(override.Colors) > 0 {
		team.Colors = override.Colors
	}

}

func (H *OverridesHelper) Rows() int {
	return len(H.sheetData)

}
