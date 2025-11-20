package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/executor"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/generated"
	"github.com/rs/zerolog/log"
)

// GraphQLHandler handles GraphQL requests
func GraphQLHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests for GraphQL queries
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	resolver, err := NewResolver(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Create a new GraphQL server
	schema := generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
	})
	srv := handler.New(schema)
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.Options{})
	srv.Use(extension.Introspection{})
	// Create a context with the HTTP request
	ctx := context.WithValue(r.Context(), "request", r)

	r = r.WithContext(ctx)

	r = auth.Authenticated(r)
	// Execute the GraphQL query
	// Log the GraphQL query and variables using zerolog
	if r.Method == http.MethodPost {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Ctx(r.Context()).Error().Err(err).Msg("Failed to read request body")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		user := auth.GetAuthenticatedUser(r.Context())
		userId := "N/A"
		if user != nil {
			userId = *user.UserID
		}

		var params struct {
			Query         string                 `json:"query"`
			OperationName string                 `json:"operationName"`
			Variables     map[string]interface{} `json:"variables"`
		}
		if err := json.Unmarshal(body, &params); err == nil {
			log.Ctx(r.Context()).Debug().
				Str("query", params.Query).
				Interface("variables", params.Variables).
				Str("operation", params.OperationName).
				Str("user_id", userId).
				Msg("GraphQL request")
			r.Body = io.NopCloser(strings.NewReader(string(body)))
		}
	}
	srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		nextHandler := next(ctx)
		return func(ctx context.Context) *graphql.Response {
			resp := nextHandler(ctx)
			if resp.Errors != nil {
				for _, err := range resp.Errors {
					log.Ctx(ctx).Error().
						Err(err.AsError()).
						Str("path", err.Path.String()).
						Msg(err.Message)
				}
			}
			return resp
		}
	})

	srv.ServeHTTP(w, r)
}

func RunGQL(ctx context.Context, query string, variables map[string]interface{}, opName string) (*graphql.Response, error) {
	ctx = graphql.StartOperationTrace(ctx)
	resolver, err := NewResolver(ctx)
	if err != nil {
		return nil, err
	}
	schema := generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
	})
	exe := executor.New(schema)
	op, errs := exe.CreateOperationContext(ctx, &graphql.RawParams{
		Query:         query,
		OperationName: opName,
		Variables:     variables,
		Extensions:    nil,
		Headers:       nil,
		ReadTime:      graphql.TraceTiming{},
	})
	if errs != nil && len(errs) > 0 {
		return nil, fmt.Errorf("errors : %v", errs)
	}

	respHandler, ctx := exe.DispatchOperation(ctx, op)
	resp := respHandler(ctx)
	return resp, nil
}

func RunGQLWithMap(ctx context.Context, query string, variables map[string]interface{}, opName string, out any) error {
	resp, err := RunGQL(ctx, query, variables, opName)
	if err != nil {
		return err
	}
	return json.Unmarshal(resp.Data, out)
}

// PlaygroundHandler handles GraphQL playground requests
func PlaygroundHandler(w http.ResponseWriter, r *http.Request) {
	playground.Handler("GraphQL Playground", "/graphql").ServeHTTP(w, r)
}
