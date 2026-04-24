# Ranoz Uploader

CLI tool for uploading files to Ranoz.gg

## Install

```bash
go build -o ranoz-uploader .
```

Show built-in help and version:

```bash
./ranoz-uploader --help
./ranoz-uploader --version
```

## Build (smaller binary)

For release builds, you can strip debug symbols to reduce binary size:

```bash
go build -ldflags="-s -w" -o ranoz-uploader .
```

For release builds with version metadata:

```bash
go build -ldflags="-s -w \
  -X main.version=1.0.0 \
  -X main.commit=$(git rev-parse --short HEAD) \
  -X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o ranoz-uploader .
```

Optional (more compression):

```bash
upx --best --lzma ranoz-uploader
```

Notes:
- `-s -w` usually gives a noticeable size reduction with no behavior change.
- UPX can reduce size further, but may increase startup time on some systems.
- Keep normal `go build` for local debugging.

## Usage

**Upload file:**
```bash
./ranoz-uploader <filename>
```

**Upload with custom concurrency:**
```bash
./ranoz-uploader --workers <1-32> <filename> [filename2...]
```

**Get file info:**
```bash
./ranoz-uploader --info <file-id>
```

**Help and version:**
```bash
./ranoz-uploader --help
./ranoz-uploader --version
```

## Examples

```bash
# Upload an image
./ranoz-uploader image.png
# Output: https://ranoz.gg/file/ABC123

# Upload a video
./ranoz-uploader video.mp4

# Upload with 4 workers
./ranoz-uploader --workers 4 image.png document.pdf archive.zip

# Get file info by ID
./ranoz-uploader --info ABC123

# Show help
./ranoz-uploader --help

# Show version
./ranoz-uploader --version
```

## Tips

- **Batch upload:** Loop through multiple files
  ```bash
  for f in *.png; do ./ranoz-uploader "$f"; done
  ```

- **Tune upload concurrency:**
  ```bash
  ./ranoz-uploader --workers 1 bigfile.zip
  ./ranoz-uploader --workers 6 *.png
  ```
  Use lower workers for very large files, and higher workers for many small files.

- **Auto copy URL to clipboard:**
  ```bash
  ./ranoz-uploader file.png | grep URL | cut -d' ' -f2 | xclip -selection clipboard
  ```

- **Upload from another directory:**
  ```bash
  ./ranoz-uploader /path/to/file.pdf
  ```

## Notes

- Uploads are streamed directly from disk (no full file read into memory), so RAM usage stays more stable on large files.
