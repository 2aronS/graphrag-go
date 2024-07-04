```markdown
# graphrag-go

![license](https://img.shields.io/badge/license-MIT-blue)
![status](https://img.shields.io/badge/status-active-brightgreen)
![go version](https://img.shields.io/badge/go-%3E%3D1.21-00ADD8)
![build](https://img.shields.io/badge/build-passing-brightgreen)
[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/graphrag-go)](https://goreportcard.com/report/github.com/yourusername/graphrag-go)
[![GoDoc](https://godoc.org/github.com/yourusername/graphrag-go?status.svg)](https://godoc.org/github.com/yourusername/graphrag-go)

> A minimal Go implementation of Microsoft's GraphRAG system

## table of contents

- [install](#install)
- [usage](#usage)
- [api](#api)
- [contributing](#contributing)
- [license](#license)

## install

```bash
go get github.com/yourusername/graphrag-go
```

## usage

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/yourusername/graphrag-go/pkg/graphrag"
)

func main() {
    // Initialize the GraphRAG instance
    config := graphrag.Config{
        LLMProvider: "openai",
        APIKey:      "your-api-key",
        GraphStore:  "neo4j",
        GraphURI:    "bolt://localhost:7687",
    }

    gr, err := graphrag.New(config)
    if err != nil {
        log.Fatal(err)
    }
    defer gr.Close()

    ctx := context.Background()

    // Index documents
    docs := []string{
        "GraphRAG combines knowledge graphs with retrieval augmented generation.",
        "Go is a statically typed, compiled programming language.",
    }

    if err := gr.Index(ctx, docs); err != nil {
        log.Fatal(err)
    }

    // Query the graph
    response, err := gr.Query(ctx, "What is GraphRAG?")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(response.Answer)
}
```

## api

### Core Types

#### `Config`

Configuration for the GraphRAG instance.

```go
type Config struct {
    LLMProvider    string // "openai", "anthropic", etc.
    APIKey         string
    GraphStore     string // "neo4j", "memgraph", "in-memory"
    GraphURI       string
    EmbeddingModel string // defaults to "text-embedding-ada-002"
    ChunkSize      int    // defaults to 1200
    ChunkOverlap   int    // defaults to 100
}
```

#### `GraphRAG`

Main interface for GraphRAG operations.

```go
type GraphRAG interface {
    Index(ctx context.Context, documents []string) error
    Query(ctx context.Context, query string, opts ...QueryOption) (*Response, error)
    Close() error
}
```

### Functions

#### `New(config Config) (*GraphRAG, error)`

Creates a new GraphRAG instance with the provided configuration.

#### `Index(ctx context.Context, documents []string) error`

Processes documents, extracts entities and relationships, and stores them in the graph database.

#### `Query(ctx context.Context, query string, opts ...QueryOption) (*Response, error)`

Performs a GraphRAG query. Returns generated answer with supporting context from the knowledge graph.

#### `QueryOption`

Functional options for customizing query behavior:

```go
WithMaxHops(n int)          // Set maximum graph traversal depth
WithTopK(k int)             // Number of relevant nodes to retrieve
WithCommunityLevel(level int) // Use specific community detection level
```

### Response Type

```go
type Response struct {
    Answer      string
    Context     []Node
    Edges       []Edge
    Confidence  float64
}
```

## contributing

prs welcome. open an issue first for big changes.

run tests with `go test ./...`

format code with `gofmt -w .`

## license

MIT
```
<!-- fix tmp -->

