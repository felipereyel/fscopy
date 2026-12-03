# fscopy

## Components
- Go + Fiber
- Tailwind
- HTMX + WebSockets
- In-memory copy queue
- Plain filesystem operations (local drives, NFS, etc.)

## Tools

Go 1.26 and up required. `templ` (template generation) and `air` (optional, hot reload) are tracked as Go tool dependencies in `go.mod`, so no global install is needed:

```bash
go tool templ generate
go tool air serve
```

### Tailwind, Htmx and WebSockets
This project downloads the statics to embed in the bundle, including the htmx ws extension.

## How to run
Before running be sure to add all required environment variables (see [env example](.env.example)) 

```bash
# Generate templates and download statics
make

# Run direct
go run main.go serve

# or run with air for hot reload
go tool air serve
```

`SRC_FOLDER` and `DEST_FOLDER` are mandatory. `COPY_THROTTLE_MS` is optional (default `0`) and delays each ~64KiB chunk — useful for seeing queue progress during tests.

## Roadmap

### Done
- Go
- HTMx + WebSockets
- Tailwind
- Templ
- Folder copy queue
