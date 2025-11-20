//go:generate go tool oapi-codegen -config api/oapi-codegen.yaml openapi.yaml
//go:generate go tool gqlgen generate

package main

// This file is used to run the code generation process.
// Run `go generate ./...` to generate the code from the GraphQL schema.
