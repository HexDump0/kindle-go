# kindle-go

Go application development for Kindle e-readers using GTK2.

## Commands

- **Run locally**: `make run`
- **Build locally**: `make build`
- **Build for Kindle**: `make build-kindle`
- **Install Kindle SDK**: `make setup-sdk`

## Architecture

- Uses `mattn/go-gtk` for GTK2 bindings (CGO)
- Local dev uses host GTK2 libs
- Kindle builds use koxtoolchain (`kindlehf`) + Kindle SDK for cross-compilation
- Kindle uses Awesome Window Manager — window titles must follow `L:A_N:application_ID:...` format

## Cross-compilation

Target: `GOOS=linux GOARCH=arm GOARM=7` with the kindlehf cross-compiler as `CC`.
