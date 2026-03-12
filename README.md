# ParallelPull

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**ParallelPull** is a fast, concurrent batch file downloader written in Go.

It downloads multiple files simultaneously with configurable concurrency, real-time per-file progress bars, intelligent URL handling, deduplication, automatic skipping of existing files, graceful Ctrl+C cancellation, and basic privacy controls.

## Features

- Concurrent downloads with adjustable concurrency limit (`-c`)
- Real-time **per-file progress bars** (percentage, speed, ETA, bytes transferred)
- Accept URLs via command-line arguments or from a text file (`--list`)
- Automatic filename detection (prefers `Content-Disposition` header)
- Deduplicates URLs before downloading
- Skips files that already exist in the output directory
- Graceful cancellation with Ctrl+C (stops new downloads, cleans partial files)
- Privacy options:
  - Custom User-Agent (`--user-agent`)
  - Suppress Referer header (`--no-referrer`)
  - Optional removal of tracking parameters (`--strip-tracking`)
- Clean output directory creation (`-o`)

## Demo

![ParallelPull demo – concurrent downloads with progress bars and graceful cancellation](parallelpull-demo.gif)

*(GIF showing command execution, multiple progress bars updating simultaneously, successful downloads, and Ctrl+C cancellation with clean exit)*

## Installation

### Option 1: Build from source (recommended)

```bash
git clone https://github.com/YOUR_USERNAME/parallelpull.git
cd parallelpull
go build -o parallelpull ./cmd/parallelpull
```

### Option 2: Install globally

```bash
go install github.com/YOUR_USERNAME/parallelpull@latest
```

## Usage

```bash
parallelpull [flags] [url1 url2 ...]

# Download from arguments
parallelpull https://example.com/file1.jpg https://example.com/file2.pdf -c 5 -o downloads

# Download from a file (one URL per line)
parallelpull --list urls.txt -c 8

# With privacy options
parallelpull --list urls.txt --user-agent "Mozilla/5.0 ..." --no-referrer --strip-tracking
```

## All available flags

-c, --concurrency int maximum number of concurrent downloads (default 4)
-o, --output string output directory for downloaded files (default ".")
--list string path to file containing one URL per line
--user-agent string custom User-Agent header (default "ParallelPull/0.1.0")
--no-referrer do not send the Referer header
--strip-tracking remove common tracking parameters (utm\_\*, fbclid, etc.)

## Quick start example

```bash
# Create a sample urls.txt
cat > urls.txt <<EOF
https://cdn.pixabay.com/photo/2026/02/14/17/57/veronika_andrews-short-eared-owl-10123513_1280.jpg
https://cdn.pixabay.com/photo/2026/02/17/14/46/xusenru-aral-sea-10129034_1280.jpg
https://cdn.pixabay.com/photo/2026/02/20/12/38/pen_ash-snow-10134653_1280.jpg
https://freetestdata.com/wp-content/uploads/2022/02/Free_Test_Data_15MB_MP4.mp4
EOF

# Download with 4 concurrent workers
parallelpull --list urls.txt -c 4 -o my-downloads
```

## Concurrency & Design Highlights

This project was intentionally built to deeply understand Go concurrency:

- Goroutine per URL + sync.WaitGroup
- Bounded concurrency using a buffered channel semaphore
- context.Context + signal.Notify for graceful Ctrl+C cancellation
- Thread-safe per-file progress bars (schollz/progressbar/v3)
- Atomic counters for success/failure tracking
- Avoidance of common concurrency bugs (loop variable capture, leaked goroutines)

See the commit history for the step-by-step learning journey.

## Planned / Future Work

- --overwrite flag to allow overwriting existing files
- Automatic retries for transient network errors
- --version flag & build-time version info
- Unit & integration tests
- Optional total progress summary or ETA

## Contributing

Contributions, bug reports, and feature suggestions are welcome!
Feel free to open issues or pull requests.

## License

### MIT License

### Final quick tips before pushing

### How to use this

1. Create or open `README.md` in your project root
2. Paste the entire block above
3. Replace `YOUR_USERNAME` with your actual GitHub username
4. If you have a real `demo.gif` file → keep the image line
5. If not → comment it out temporarily:

```markdown
   <!-- ![Demo](demo.gif) -->
```

6. Save, commit & push:

```bash
git add README.md
git commit -m "Add complete README.md"
git push
```
