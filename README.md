# Ranoz Uploader

CLI tool for uploading files to Ranoz.gg

## Install

```bash
go build -o ranoz-uploader .
```

## Usage

**Upload file:**
```bash
./ranoz-uploader <filename>
```

**Get file info:**
```bash
./ranoz-uploader --info <file-id>
```

## Examples

```bash
# Upload an image
./ranoz-uploader image.png
# Output: https://ranoz.gg/file/ABC123

# Upload a video
./ranoz-uploader video.mp4

# Get file info by ID
./ranoz-uploader --info ABC123
```

## Tips

- **Batch upload:** Loop through multiple files
  ```bash
  for f in *.png; do ./ranoz-uploader "$f"; done
  ```

- **Auto copy URL to clipboard:**
  ```bash
  ./ranoz-uploader file.png | grep URL | cut -d' ' -f2 | xclip -selection clipboard
  ```

- **Upload from another directory:**
  ```bash
  ./ranoz-uploader /path/to/file.pdf
  ```
