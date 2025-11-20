# GraphQL Server

This directory contains the GraphQL server implementation for the MyArena backend.

## Code Generation

The GraphQL server code is generated from the GraphQL schema defined in `schema.graphql` using [gqlgen](https://github.com/99designs/gqlgen).

### How to Generate Code

To generate the GraphQL server code, run the following command from the `backend-lambda` directory:

```bash
make generate
```

This will run the `go generate ./...` command, which will execute the code generation process defined in `generate.go`.

### Generated Code

The generated code is placed in the following directories:

- `handlers/graphql/generated`: Contains the generated server code
- `handlers/graphql/model`: Contains the generated model code

### Resolver Implementation

The resolver implementation is in `resolver.go`. This file is not regenerated when you run the code generation process, so you can safely modify it to implement your resolvers.

### Scalar Types

The `scalar` package contains custom scalar implementations for the GraphQL schema. Currently, it includes:

- `Epoch`: A scalar type for Unix timestamps

## GraphQL Playground

The GraphQL playground is available at `/playground` when running the server locally. You can use it to explore the GraphQL API and test queries.

## Schema

The GraphQL schema is defined in `schema.graphql` at the root of the `backend-lambda` directory. This is the source of truth for the GraphQL API.

## How to Modify the API

To modify the GraphQL API:

1. Edit the `schema.graphql` file to add, remove, or modify types, queries, or mutations
2. Run `make generate` to regenerate the server code
3. Implement the new resolvers in `resolver.go`
4. Test your changes using the GraphQL playground

## Backup Files

During the migration to the code generation approach, the following backup files were created:

- `handler.go.bak`: The original handler implementation
- `resolver.go.bak`: The original resolver implementation
- `schema.go.bak`: The original schema implementation

These files are kept for reference and can be removed once the migration is complete and tested.