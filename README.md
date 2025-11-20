# MyArena Backend

This repository contains the backend components for the MyArena application, including:

1. A Go-based AWS Lambda function that serves as a REST API proxy
2. A static website infrastructure using AWS S3 and CloudFront

## REST API Proxy Lambda (Go)

This is a Go-based AWS Lambda function that serves as a REST API proxy. It uses the AWS Lambda Go API Proxy library to handle API Gateway requests and route them to appropriate handlers, following an API-first approach with OpenAPI specification.

## Structure

- `main.go` - The main entry point for the Lambda function
- `go.mod` - Go module definition and dependencies
- `bootstrap` - Shell script required for the PROVIDED_AL2023 runtime
- `openapi.yaml` - OpenAPI specification that defines the API endpoints and schemas

## API-First Approach

This project follows an API-first approach, which means the API is designed and documented before implementation. The benefits of this approach include:

- Clear contract between frontend and backend
- Better documentation and discoverability
- Consistent API design
- Automatic request validation
- Easier testing and mocking

The API is defined in the `openapi.yaml` file using the OpenAPI 3.0 specification format. This file serves as the single source of truth for the API and is used to:

1. Generate documentation
2. Validate requests at runtime
3. Define the routing logic
4. Specify the request/response schemas

## Dependencies

- [github.com/aws/aws-lambda-go](https://github.com/aws/aws-lambda-go) - AWS Lambda Go runtime
- [github.com/awslabs/aws-lambda-go-api-proxy](https://github.com/awslabs/aws-lambda-go-api-proxy) - API Gateway proxy for Go
- [github.com/getkin/kin-openapi](https://github.com/getkin/kin-openapi) - OpenAPI 3.0 implementation for Go

## Local Development

To run the function locally, you'll need Go 1.21 or later installed.

```bash
# Download dependencies
go mod download

# Build the function
go build -o main main.go

# Test the function (requires AWS SAM CLI)
sam local start-api
```

## Deployment

The function is deployed using AWS CDK with the PROVIDED_AL2023 runtime. This custom runtime is used instead of the deprecated GO_1_X runtime. The build process is defined in the CDK stack.

### Runtime Information

This Lambda function uses the PROVIDED_AL2023 runtime, which is a custom runtime based on Amazon Linux 2023. This approach has several advantages:
- It allows using the latest Go version
- It provides better performance and security
- It replaces the deprecated GO_1_X runtime

The PROVIDED_AL2023 runtime requires a bootstrap file, which is a shell script that the Lambda service executes to start the function. The bootstrap file:
- Is responsible for initializing the runtime environment
- Reads the handler name from the _HANDLER environment variable
- Executes the compiled Go binary

The CDK configuration handles all the necessary setup for building and deploying the Go code with this runtime. It sets the following environment variables:
- GOPATH to '/tmp/go' to store downloaded modules and compiled packages
- GOROOT to '/usr/local/go' to use the system-installed Go standard library
- GOSUMDB=off to disable Go module verification, which prevents "missing GOSUMDB" errors in containerized environments
- GOPROXY=direct to download modules directly from their source repositories
- GOCACHE to '/tmp/go-cache' to redirect the Go build cache to a writable location, preventing "permission denied" errors when initializing the build cache

## Adding New Endpoints

To add a new endpoint to the API, follow these steps:

1. **Update the OpenAPI specification** in `openapi.yaml`:

```yaml
paths:
  /your-new-endpoint:
    get:
      summary: Your new endpoint
      description: Description of your new endpoint
      operationId: getYourNewEndpoint
      responses:
        '200':
          description: Successful operation
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/YourResponseSchema'
```

2. **Add the response schema** to the `components.schemas` section in `openapi.yaml`:

```yaml
components:
  schemas:
    YourResponseSchema:
      type: object
      properties:
        property1:
          type: string
          example: example value
      required:
        - property1
```

3. **Define the response struct** in `main.go`:

```go
// Define the response struct
type YourResponseSchema struct {
    Property1 string `json:"property1"`
}
```

4. **Register a handler** for the new endpoint in the `registerHandlers` function:

```go
// Register handler for your new endpoint
RegisterHandler("getYourNewEndpoint", http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
    response := YourResponseSchema{
        Property1: "example value",
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
})
```

The Lambda function will automatically route requests to the appropriate handler based on the `operationId` in the OpenAPI specification and the HTTP method of the request. When you add a new endpoint to the OpenAPI specification, you need to register a handler for its `operationId` and HTTP method, and the routing will be handled automatically.

The HTTP method is specified using the constants from the `http` package, such as `http.MethodGet`, `http.MethodPost`, `http.MethodPut`, `http.MethodDelete`, etc. This allows you to register different handlers for the same endpoint with different HTTP methods, enabling RESTful API design.

The OpenAPI specification will be automatically loaded and validated when the Lambda function starts, and all requests will be validated against the specification before being processed.

## Static Website Infrastructure

The project includes a CDK construct for hosting a static website on AWS using S3 and CloudFront, with the ability to bind it to an existing domain.

### Features

- S3 bucket for hosting static website content
- CloudFront distribution for content delivery
- Custom domain support with Route53 integration
- SSL/TLS certificate management with ACM
- Secure bucket policies and origin access identity

### Integration with CDK Stack

The static website infrastructure is designed to be easily integrated with the existing CDK stack. See the CDK Integration Guide in the `static-website-infra` directory for detailed instructions on how to:

1. Import the StaticWebsiteConstruct in your CDK stack
2. Add and configure the StaticWebsiteConstruct
3. Deploy the updated stack
4. Upload your static website content

### Deployment

The static website infrastructure is deployed as part of the CDK stack. After deployment, you can upload your static website content to the S3 bucket created by the construct.
