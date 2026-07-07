# qrcli

A Go CLI application for generating and decoding QR codes.

## Project structure

```
qrcli/
├── go.mod          # module definition and dependencies
├── main.go         # entry point, CLI flag parsing, subcommands
└── qr/
    ├── generate.go # PNG and ASCII-art QR code generation logic
    └── decode.go   # QR code recognition logic
```

## Libraries used

- [`github.com/skip2/go-qrcode`](https://github.com/skip2/go-qrcode) — QR code generation (PNG and ASCII art).
- [`github.com/makiuchi-d/gozxing`](https://github.com/makiuchi-d/gozxing) — QR code decoding (a Go port of ZXing).
  The package `github.com/makiuchi-d/go-qrcode` mentioned in the original task doesn't exist for decoding —
  the current, actively maintained library for this purpose is `gozxing`, which this project uses
  (specifically its `gozxing/qrcode` subpackage).

## Installation and running

```bash
# 1. Initialize (dependencies are already listed in go.mod, but you can refresh the checksums)
go mod tidy

# 2. Build the binary
go build -o qrcli .

# 3. Run
./qrcli generate -text "https://example.com" -out qrcode.png -size 256
./qrcli decode -file qrcode.png
```

Or without building first:

```bash
go run . generate -text "https://example.com"
go run . decode -file qrcode.png
```

## Commands

### `generate`

```
qrcli generate -text "<text>" [-out qrcode.png] [-size 256]
```

| Flag    | Required | Default       | Description                                  |
|---------|:--------:|---------------|-----------------------------------------------|
| `-text` | yes      | —             | Text or URL to encode                         |
| `-out`  | no       | `qrcode.png`  | Path to the output PNG file                    |
| `-size` | no       | `256`         | Image size in pixels (side of the square)      |

On successful generation:
1. The QR code is saved to the specified PNG file.
2. The same QR code is also printed to the terminal as ASCII art.

### `decode`

```
qrcli decode -file <path_to_image>
```

| Flag    | Required | Description                              |
|---------|:--------:|--------------------------------------------|
| `-file` | yes      | Path to a PNG/JPEG image containing a QR code |

The recognized text is printed to stdout on a single line.

## Preparing for publishing on GitHub

The project already includes a `.gitignore` that excludes from the repository:

- the compiled binary (`qrcli`, `qrcli.exe`, `*.exe`, `*.dll`, `*.so`, `*.dylib`);
- test artifacts (`*.test`, `*.out`, coverage reports);
- local build/vendoring cache (`/vendor/`, `go.work`, `go.work.sum`);
- QR codes generated locally while running/testing the app (`qrcode.png`, `*.qr.png`);
- OS and IDE clutter (`.DS_Store`, `Thumbs.db`, `.idea/`, `.vscode/`, `.swp` files);
- environment files (`.env*`), in case any are ever added to the project.

`go.sum` is **not** added to `.gitignore` — it should be committed alongside `go.mod` for reproducible builds
(it will be generated automatically by `go mod tidy`).

A typical sequence before the first push:

```bash
git init
go mod tidy          # generates go.sum
git add .
git commit -m "Initial commit: qrcli"
git branch -M main
git remote add origin <your_repository_URL>
git push -u origin main
```

## Error handling

- If a required flag (`-text` or `-file`) is missing, a clear message and usage hint are printed,
  and the app exits with code `1`.
- If the file to decode doesn't exist or can't be read, a human-readable error is printed, exit code `1`.
- If the image can't be recognized as a QR code, the same applies — a clear error and exit code `1`.
- PNG write errors (e.g. missing write permissions or a non-existent directory) are also
  caught and reported in a readable way.
