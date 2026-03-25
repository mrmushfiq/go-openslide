# go-openslide

Go bindings for the [OpenSlide](https://openslide.org) C library, which reads whole slide images (WSI) used in digital pathology.

Built with CGO. Requires OpenSlide 4.0+ installed on the host.

---

## Platform support

| Platform | Status | Notes |
|---|---|---|
| macOS Apple Silicon - ARM64 | Supported | |
| macOS x86_64 | Supported | Minor path difference, see below |
| Linux (x86_64 / ARM64) | Supported | |
| Windows | Not recommended | See note below |

**Windows:** CGO on Windows requires a GCC toolchain (MinGW-w64) and manual wiring of OpenSlide's pre-built DLLs into the include/lib paths. This is error-prone and not actively tested. If you are on Windows, use WSL2 (treated as Linux) or the Docker option below instead.

---

## Prerequisites

This library uses CGO and calls into the OpenSlide C library at build time. You need:

- Go 1.25+
- A C compiler (`gcc` or `clang`)
- OpenSlide 4.0+ and `pkg-config`

### macOS (ARM64)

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

### macOS (x86_64)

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

## Test data

Tests require a real whole slide image that is not included in this repo. Download the CMU-1 sample slide from the OpenSlide test data set:

```sh
mkdir -p testdata
curl -L -o testdata/CMU-1.tiff \
  https://openslide.cs.cmu.edu/download/openslide-testdata/Generic-TIFF/CMU-1.tiff
```

The file is ~195 MB. It is listed in `.gitignore` and should not be committed.

---

## Build

```sh
# Verify pkg-config can find OpenSlide
pkg-config --cflags --libs openslide

# Build the package
go build ./...

# Run tests (requires testdata/CMU-1.tiff — see Test data section above)
go test -v -race ./...
```

## Makefile

A `Makefile` is included for common tasks:

| Target | Description |
|---|---|
| `make build` | Compile the package |
| `make test` | Run tests with the race detector |
| `make lint` | Run `golangci-lint` |
| `make clean` | Remove build artifacts |
| `make check-openslide` | Verify OpenSlide is installed and visible to `pkg-config` |

Run `make check-openslide` first if you're unsure whether your environment is set up correctly — it will print the installed OpenSlide version or a warning if it can't be found.

---

## A note on the OpenSlide 4.x include path

OpenSlide 4.0.0 changed how it exposes headers via `pkg-config`. The `Cflags` entry now points directly into the `openslide/` subdirectory (`-I<prefix>/include/openslide`), so headers are included as:

```c
#include <openslide.h>
```

Older guides and bindings used `#include <openslide/openslide.h>` — that form no longer works with OpenSlide 4.x and the current `pkg-config` setup. This repo uses the correct 4.x form.
