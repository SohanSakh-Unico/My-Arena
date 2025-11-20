package impl

import (
	"net/http"
	"os"
)

// handleOpenAPI handles the OpenAPI endpoint
func handleOpenAPI(w http.ResponseWriter, r *http.Request) error {
	// Read the OpenAPI specification file
	openapiSpec, err := os.ReadFile("openapi.yaml")
	if err != nil {
		return err
	}

	// Set the content type to YAML
	w.Header().Set("Content-Type", "application/yaml")

	// Write the OpenAPI specification to the response
	_, err = w.Write(openapiSpec)
	return err
}
