<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/banner.svg">
  <source media="(prefers-color-scheme: light)" srcset=".github/banner-light.svg">
  <img alt="gifch - a bouncing-ball flipbook sliding into a folder bearing the project name" src=".github/banner-light.svg">
</picture>

A small CLI tool for downloading GIF and WebP images from direct links, Tenor, Giphy, Imgur, Klipy and HTML image pages.

## Features

- Resolves share links from Tenor, Giphy, Imgur and Klipy automatically.
- Extracts GIF and WebP URLs from HTML image pages (`og:image`, `twitter:image`, `link[rel="image_src"]` and `<img>` elements).
- Detects the actual image format (`GIF` or `WebP`) from file headers and applies the matching `.gif` or `.webp` extension.
- Uses a browser TLS fingerprint and headers to avoid common CDN and hotlink blocks.
- Streams downloads to a temporary file and renames atomically on completion so existing files are not clobbered by failed transfers.
- Retries transient HTTP and network failures with `Retry-After` support and enforces configurable size and time limits.

## Installation

### Prebuilt Binaries

Download the latest release for your platform from [GitHub Releases](https://github.com/coalaura/gifch/releases).

Signed binaries are provided for Linux, macOS and Windows (`amd64` and `arm64`), alongside `SHA256SUMS` and build attestations.

### From Source

```sh
go install github.com/coalaura/gifch@latest
```

## Usage

```sh
gifch [options] <url>
```

Examples:

```sh
# Download from a share link into the current directory
gifch https://tenor.com/view/some-gif-123456

# Save with a custom base name (extension is set automatically from the image format)
gifch -o reaction https://giphy.com/gifs/example-abc123

# Save into an existing directory
gifch -o ./gifs https://imgur.com/abc123

# Adjust timeout, retries and maximum size (50 MiB)
gifch --timeout 30s --retries 3 --max-size 52428800 https://example.com/animation.webp
```

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `-o`, `--out`, `--output <path>` | Derived from URL | Output filename or directory (extension always matches the downloaded format). |
| `--timeout <duration>` | `2m` | Total time allowed for resolving and downloading. |
| `--retries <int>` | `2` | Retry count for temporary request failures (`0`-`10`). |
| `--max-size <bytes>` | `104857600` (100 MiB) | Maximum allowed download size in bytes. |
| `-v`, `--version` | - | Print the version and exit. |
| `-h`, `--help` | - | Show help and exit. |

## Supported Sources

- **Direct URLs**: Any `http://` or `https://` URL serving a GIF (`GIF87a`/`GIF89a`) or WebP image.
- **Tenor**: Share links under `tenor.com/view/...`.
- **Giphy**: Links under `giphy.com/gifs/...`, `/stickers/...` and `/embed/...`.
- **Imgur**: Page and media links on `imgur.com` and `i.imgur.com` (including `.gifv` and `.mp4`).
- **Klipy**: Share pages on `klipy.com`.
- **HTML Pages**: Generic image pages exposing a GIF or WebP via Open Graph, Twitter Card, `image_src` or `<img>` tags.

## License

Licensed under the [GNU General Public License v3.0](LICENSE).
