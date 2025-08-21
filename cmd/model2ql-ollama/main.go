package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	oa "github.com/ollama/ollama/api"
	"github.com/takanoriyanagitani/go-model2ql-ollama/graph"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	cli, e := oa.ClientFromEnvironment()
	if nil != e {
		log.Printf("%v\n", e)
		return
	}

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Client: cli}}))

	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.Use(extension.Introspection{})

	http.Handle("/query", srv)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
