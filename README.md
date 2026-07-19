# vstore-cli

A file-backed vector store for small float vectors. Records are stored as JSON lines and ranked with cosine similarity.

```sh
go run . put doc1 vec.json
```

The default store is vectors.jsonl. All vectors in a store must share the same dimension.

Search with `go run . search query.json --limit 3`.
