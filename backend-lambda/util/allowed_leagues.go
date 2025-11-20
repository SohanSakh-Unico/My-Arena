package util

func allowedLeagues() map[string]bool {
	toReturnId := []string{
		"SA-NBA-standard", "SA-NFL-1", "SA-NFL-2", "sportsapi-116", "sportsapi-13", "sportsapi-423", "BASEBALL-SA-1",
		//"sportsapi-274",
		// "sportsapi-12",
	}

	// Create a map for O(1) lookup
	allowedLeagues := make(map[string]bool)
	for _, league := range toReturnId {
		allowedLeagues[league] = true
	}

	return allowedLeagues
}

var AllowedLeagues = allowedLeagues()
