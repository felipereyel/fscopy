# fscopy

## Components
- Go + Fiber
- Tailwind
- HTMX
- In-memory store

## Tools

Go 1.26 and up required. `templ` (template generation) and `air` (optional, hot reload) are tracked as Go tool dependencies in `go.mod`, so no global install is needed:

```bash
go tool templ generate
go tool air serve
```

### Tailwind and Htmx
This project download the statics to embed in the bundle

## How to run
Optionally set the port (see [env example](.env.example)) 

```bash
# Generate templates and download statics
make

# Run direct
go run main.go serve

# or run with air for hot reload
go tool air serve
```

## Roadmap

### Done
- Go
- HTMx
- Tailwind
- Templ
