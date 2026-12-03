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

`SRC_FOLDER` and `DEST_FOLDER` are mandatory. `PORT` is optional (default `3000`). `COPY_THROTTLE_MS` is optional (default `0`) and delays each ~64KiB chunk — useful for seeing queue progress on fast disks.

## Behavior
- Three panels side by side: destination (1) / source (2) / queue (1).
- Pick source folders with the checkboxes and `Add to queue`; single copies go through the queue as well, to keep processing consistent.
- One copy runs at a time. The queue shows an hourglass for queued/running items and a progress bar (total bytes) for the current copy.
- The same folder cannot be queued twice while queued/running; it can be re-queued after it finishes.
- `Cancel` removes queued items and best-effort aborts the running copy between chunks; `Clear` removes finished items.
- Source and destination panels have a `Refresh` button; queue, source and destination all live-update over websockets.
- Websockets are for information only — every command is a plain REST post.
- Copies merge into existing destination folders, overwriting files with the same path; other destination files are left untouched. Symlinks and non-regular files are skipped.
- Source and destination folders come from env vars (`SRC_FOLDER`, `DEST_FOLDER`) and can live on different drives, NFS mounts, etc.

## Test fixture
`./reset-fsexample.sh` wipes and recreates the `fsexample` fixture with mock data (nested folders and multi-MB files). The folder is git-ignored and excluded from air — it is never committed.

## Roadmap

### Done
- Go
- HTMx + WebSockets
- Tailwind
- Templ
- Folder copy queue
