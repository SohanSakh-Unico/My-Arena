# API Package

This package contains the generated Go code from the OpenAPI specification.

## Code Generation

The Go code is generated from the OpenAPI specification using the [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen/v2) tool.

To generate the code, run the following command from the `backend-lambda` directory:

```bash
go generate ./api
```

This will:
1. Install the oapi-codegen tool if it's not already installed
2. Run the preprocessing script that:
   - Creates a temporary copy of the OpenAPI specification with standard format types
   - Generates the Go code using the configuration in `oapi-codegen.yaml`
   - Cleans up the temporary file
3. Output the generated code to `models.gen.go`

## Usage

The generated code provides:

- Go structs for all the schemas defined in the OpenAPI specification
- Client code for making API requests
- Server code for implementing the API endpoints
- The OpenAPI specification as a Go constant

Import this package to use the generated types and functions:

```go
import "github.com/HowlandMobile/myarena-backend/backend-lambda/api"
```
