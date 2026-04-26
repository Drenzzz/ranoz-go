# ranoz-go

CLI tool for uploading files to Ranoz.gg

## Install

### Package managers (coming soon)

```bash
sudo apt install ranoz-go
sudo dnf install ranoz-go
yay -S ranoz-go
```

### Via Go install

```bash
go install github.com/Drenzzz/ranoz-go@latest
```

### Pre-built binaries

Download from [GitHub Releases](https://github.com/Drenzzz/ranoz-go/releases):

```bash
# Example for Linux amd64
curl -LO https://github.com/Drenzzz/ranoz-go/releases/latest/download/ranoz-go-v1.0.0-linux-amd64.tar.gz
tar xzf ranoz-go-v1.0.0-linux-amd64.tar.gz
sudo mv ranoz-go /usr/local/bin/
```

### From source

```bash
git clone https://github.com/Drenzzz/ranoz-go.git
cd ranoz-go
go build -ldflags="-s -w" -o ranoz-go .
sudo mv ranoz-go /usr/local/bin/
```

Show built-in help and version:

```bash
ranoz-go --help
ranoz-go --version
```

## Build (smaller binary)

For release builds, you can strip debug symbols to reduce binary size:

```bash
go build -ldflags="-s -w" -o ranoz-go .
```

For release builds with version metadata:

```bash
go build -ldflags="-s -w \
  -X main.version=1.0.0 \
  -X main.commit=$(git rev-parse --short HEAD) \
  -X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o ranoz-go .
```

Optional (more compression):

```bash
upx --best --lzma ranoz-go
```

Notes:
- `-s -w` usually gives a noticeable size reduction with no behavior change.
- UPX can reduce size further, but may increase startup time on some systems.
- Keep normal `go build` for local debugging.

## Usage

**Upload file:**
```bash
ranoz-go <filename>
```

**Upload with custom concurrency:**
```bash
ranoz-go --workers <1-32> <filename> [filename2...]
```

**Get file info:**
```bash
ranoz-go --info <file-id>
```

**Help and version:**
```bash
ranoz-go --help
ranoz-go --version
```

## Examples

```bash
# Upload an image
ranoz-go image.png
# Output: https://ranoz.gg/file/ABC123

# Upload with 4 workers
ranoz-go --workers 4 image.png document.pdf archive.zip

# Get file info by ID
ranoz-go --info ABC123

# Show help
ranoz-go --help

# Show version
ranoz-go --version
```

## Tips

- **Batch upload:** Loop through multiple files
  ```bash
  for f in *.png; do ranoz-go "$f"; done
  ```

- **Tune upload concurrency:**
  ```bash
  ranoz-go --workers 1 bigfile.zip
  ranoz-go --workers 6 *.png
  ```
  Use lower workers for very large files, and higher workers for many small files.

- **Auto copy URL to clipboard:**
  ```bash
  ranoz-go file.png | grep URL | cut -d' ' -f2 | xclip -selection clipboard
  ```

- **Upload from another directory:**
  ```bash
  ranoz-go /path/to/file.pdf
  ```

## Notes

- Uploads are streamed directly from disk (no full file read into memory), so RAM usage stays more stable on large files.
