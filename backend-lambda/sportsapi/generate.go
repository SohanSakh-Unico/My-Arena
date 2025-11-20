//go:generate go tool oapi-codegen -config ./oapi-codegen.yaml sportsapi-nfl.yaml
//go:generate go tool oapi-codegen -config ./nba-api-codegen.yaml sportsapi-nba.yaml
//go:generate go tool oapi-codegen -config ./baseball-api-codegen.yaml sportsapi-baseball.yaml

package sportsapi

// This file is used to run the code generation process.
// Run `go generate ./...` to generate the code from the GraphQL schema.
