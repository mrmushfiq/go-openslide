# go-openslide

Go bindings for the [OpenSlide](https://openslide.org) C library, which reads whole slide images (WSI) used in digital pathology.

Built with CGO. Requires OpenSlide 4.0+ installed on the host.

---

## Platform support

| Platform | Status | Notes |
|---|---|---|
| macOS Apple Silicon (M1–M4) | Supported | Recommended |
| macOS Intel (x86_64) | Supported | Minor path difference, see below |
| Linux (x86_64 / ARM64) | Supported | Recommended |
| Windows | Not recommended | See note below |

**Windows:** CGO on Windows requires a GCC toolchain (MinGW-w64) and manual wiring of OpenSlide's pre-built DLLs into the include/lib paths. This is error-prone and not actively tested. If you are on Windows, use WSL2 (treated as Linux) or the Docker option below instead.

---

## Prerequisites

This library uses CGO and calls into the OpenSlide C library at build time. You need:

- Go 1.25+
- A C compiler (`gcc` or `clang`)
- OpenSlide 4.0+ and `pkg-config`

### macOS (Apple Silicon — M1/M2/M3/M4)

```sh
brew install pkg-config
brew install openslide
```

Homebrew on Apple Silicon installs to `/opt/homebrew`, which is not always on the default `PKG_CONFIG_PATH`. If `go build` fails with a missing header error, add this to your `~/.zshrc`:

```sh
export PKG_CONFIG_PATH="/opt/homebrew/lib/pkgconfig"
```

Reload your shell:

```sh
source ~/.zshrc
```

### macOS (Intel)

Same `brew install` commands. The only difference is Homebrew installs to `/usr/local` on Intel, so if you need to set the path manually:

```sh
export PKG_CONFIG_PATH="/usr/local/lib/pkgconfig"
```

### Linux

Use your system package manager. The `pkg-config` path is configured correctly by default — no manual export needed.

```sh
# Debian / Ubuntu
sudo apt install pkg-config libopenslide-dev

# Fedora / RHEL
sudo dnf install pkgconfig openslide-devel
```

### Docker

If you want a consistent environment regardless of host OS, use a Debian-based image:

```dockerfile
FROM golang:1.25

RUN apt-get update && apt-get install -y \
    pkg-config \
    libopenslide-dev \
    && rm -rf /var/lib/apt/lists/*
```

---

## Build

```sh
# Verify pkg-config can find OpenSlide
pkg-config --cflags --libs openslide

# Build the package
go build ./...

# Run tests
go test -v -race ./...
```

---

## A note on the OpenSlide 4.x include path

OpenSlide 4.0.0 changed how it exposes headers via `pkg-config`. The `Cflags` entry now points directly into the `openslide/` subdirectory (`-I<prefix>/include/openslide`), so headers are included as:

```c
#include <openslide.h>
```

Older guides and bindings used `#include <openslide/openslide.h>` — that form no longer works with OpenSlide 4.x and the current `pkg-config` setup. This repo uses the correct 4.x form.
