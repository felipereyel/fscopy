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

`FOLDER_PAIR_<NAME>=src:dest` variables are mandatory — one per tab (e.g. `FOLDER_PAIR_MAIN=/data/src:/data/dest`). Names are route slugs: letters, digits and underscore; paths cannot contain `:`. `PORT` is optional (default `3000`). `COPY_THROTTLE_MS` is optional (default `0`), applies to the shared queue and delays each ~64KiB chunk — useful for seeing queue progress on fast disks.

## Behavior
- One tab per `FOLDER_PAIR_<NAME>`; each tab shows that pair's source and destination panels and connects to its own websocket stream. `/` redirects to the first pair.
- All pairs feed one shared copy queue: the queue position tags reflect the global processing order, and one copy runs at a time across all pairs.
- Pick source folders with the checkboxes and add them to the queue; single copies go through the queue as well, to keep processing consistent.
- One copy runs at a time. Queued folders swap their checkbox for a tag with an hourglass and the queue position — hovering turns it red and clicking removes the folder from the queue (cancels it if already running).
- The folder being transferred shows a progress bar on its row.
- Finished copies leave the queue automatically; failed copies stay flagged in red until dismissed.
- Every source folder shows a folder badge on its row: arrows for `tosave`, a check for `saved`, and a crossed-out folder when there is no status file. Status files are named exactly `tosave` or `saved`, with no extension, first level only.
- A green check circle marks source folders whose name already exists on the destination side (top-level name check only, no content comparison).
- The same folder cannot be queued twice while queued/running; it can be re-queued after it finishes.
- The tab bar has a single `Refresh` action that reloads both panels of the active pair; both also live-update over websockets.
- Websockets are for information only — every command is a plain REST post.
- Copies merge into existing destination folders, overwriting files with the same path; other destination files are left untouched. Symlinks and non-regular files are skipped.
- Source and destination folders come from env vars (`FOLDER_PAIR_*`) and can live on different drives, NFS mounts, etc.

## Test fixture
`./reset-fsexample.sh` wipes and recreates the `fsexample` fixture with small mock data for the two example pairs: `src`/`dest` (name variations: spaces, unicode, dots, brackets, apostrophes, casing, long release-style names, deep nesting, `tosave`/`saved` status files) and `mini_src`/`mini_dest` (light content, `media` pre-synced on the destination side). The folder is git-ignored and excluded from air — it is never committed.

## Roadmap

### Todo
- Toggle between folder statuses with a click on the folder badge.
- Add qBittorrent seeding check.
- Add deslugify option for folder names.
