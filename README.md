## P.S AI was used to make this

# kindle-go

Develop GTK2 apps for Kindle e-readers in Go. Run and test on your desktop, cross-compile for Kindle.

## Supported Kindles

All Kindles that are **jailbroken** and run a supported firmware:

| Target | Firmware | Devices |
|--------|----------|---------|
| `kindlehf` (default) | FW >= 5.16.3 | Any modern Kindle (PW2+, Voyage, Oasis, Basic, Scribe, Colorsoft) |
| `kindlepw2` | FW < 5.16.3 | Kindle PW2, PW3, Voyage, Oasis 1, Basic (2014-2016 era) |

Older Kindles (Kindle 2, DX, 3, 4, Touch, PW1) use a different ARM ABI and are **not supported**.

## Quick Start

### Prerequisites

**Linux host** (Arch, Debian/Ubuntu, or WSL):

```bash
# Arch Linux
sudo pacman -S base-devel go gtk2 curl git

# Debian/Ubuntu
sudo apt-get install build-essential golang libgtk2.0-dev curl git
```

### Setup (one time)

```bash
# Downloads toolchain + Kindle SDK (needs sudo to mount firmware images)
make setup-sdk
```

### Build

```bash
# Run on your desktop (uses host GTK2 for fast iteration)
make run

# Build for desktop
make build

# Cross-compile for Kindle
make build-kindle
```

### Targeting older firmware

```bash
make setup-sdk KINDLE_TARGET=kindlepw2
make build-kindle KINDLE_TARGET=kindlepw2
```

## How It Works

- **Local dev**: Uses your host GTK2 libraries directly — `go build` just works
- **Kindle build**: Cross-compiles using [koxtoolchain](https://github.com/koreader/koxtoolchain) (pre-built ARM GCC) + [kindle-sdk](https://github.com/KindleModding/kindle-sdk) (Kindle firmware libraries extracted into the toolchain sysroot)
- **GTK2 bindings**: [mattn/go-gtk](https://github.com/mattn/go-gtk) via CGO

The app auto-detects whether it's running on Kindle (ARM) or desktop and sets the appropriate [Awesome WM window title](https://kindlemodding.org/kindle-dev/awesome-window-manager/) format required by Kindle's window manager.

## Kindle Window Title Format

Every window on Kindle needs a title following this format:

```
L:A_N:application_ID:org.kindlemodding.kindle-go_PC:T
```

| Key | Value | Meaning |
|-----|-------|---------|
| `L` | `A` | APP layer |
| `N` | `application` | Window role |
| `ID` | app identifier | Reverse domain name |
| `PC` | `T` / `TS` / `N` | Chrome: Top bar / Top+Search / None |

## Project Structure

```
kindle-go/
├── cmd/app/
│   ├── main.go              # Application entry point
│   └── kindle_stubs.go      # Weak stubs for missing Kindle GTK/GLib symbols
├── build/
│   └── setup-toolchain.sh   # Reproducible toolchain + SDK setup
├── Makefile                  # build, run, build-kindle, setup-sdk
├── go.mod / go.sum
└── README.md
```

## Troubleshooting

**`make setup-sdk` fails with permission errors**: The SDK needs sudo to mount Kindle firmware `.img` files. Make sure you run it in a terminal with sudo access.

**`make build-kindle` says toolchain not found**: Run `make setup-sdk` first.

**Host build fails with GTK2 errors**: Install GTK2 dev headers (`libgtk2.0-dev` on Debian, `gtk2` on Arch).
