package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/dustin/go-humanize"
	"github.com/schollz/progressbar/v3"
)

var mimeToExt = map[string]string{
	"image/jpeg":                        ".jpg",
	"image/jpg":                         ".jpg",
	"image/png":                         ".png",
	"image/gif":                         ".gif",
	"image/webp":                        ".webp",
	"image/avif":                        ".avif",
	"application/pdf":                   ".pdf",
	"text/plain":                        ".txt",
	"text/csv":                          ".csv",
	"application/json":                  ".json",
	"application/xml":                   ".xml",
	"application/zip":                   ".zip",
	"application/octet-stream":          ".bin", // generic fallback
	"application/x-www-form-urlencoded": ".bin", // rare
}

func PrepareOutputDir(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create output directory %q: %w", dir, err)
	}
	return nil
}

func DownloadOne(ctx context.Context, url, outputDir, userAgent string, noReferer bool) error {
	client := http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if noReferer {
		req.Header.Del("Referer")
	}

	resp, err := client.Do(req)

	if err != nil {
		if errors.Is(err, context.Canceled) {
			return fmt.Errorf("download cancelled")
		}
		return err
	}

	defer resp.Body.Close()

	fileName := getFilenameFromURL(url, resp)
	filePath := filepath.Join(outputDir, fileName)

	if exist, err := os.Stat(filePath); exist == nil && !os.IsNotExist(err) {
		fmt.Printf("file exists:%s", filePath)
	}
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}

	defer file.Close()

	totalBytes := resp.ContentLength

	bar := progressbar.NewOptions64(
		totalBytes,
		progressbar.OptionSetDescription(fileName),
		progressbar.OptionSetWidth(50), // ← correct place
		progressbar.OptionShowBytes(true),
		progressbar.OptionShowCount(),            // optional: shows current/total bytes
		progressbar.OptionEnableColorCodes(true), // optional
		progressbar.OptionThrottle(100*time.Millisecond),
	)

	// Copy once — updates file + bar
	written, err := io.Copy(io.MultiWriter(file, bar), resp.Body)

	// closing the file before checking the error - should be followed always
	file.Close()

	if err != nil {
		if errors.Is(err, context.Canceled) {
			if removeErr := os.Remove(filePath); removeErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to remove partial file %s: %v\n", filePath, removeErr)
			} else {
				fmt.Fprintf(os.Stderr, "Cancelled and removed partial file: %s\n", fileName)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Download error (file kept): %s - %v\n", fileName, err)
		}
		bar.Finish()
		return fmt.Errorf("copy failed: %w", err)
	}

	bar.Finish()

	fmt.Printf("Downloaded: %s %s\n", fileName, humanize.Bytes(uint64(float64(written)))) // note: /1024/1024 → MB
	return nil
}

func getFilenameFromURL(urlStr string, resp *http.Response) string {
	// Priority 1: Content-Disposition
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		_, params, err := mime.ParseMediaType(cd)
		if err == nil {
			if fn, ok := params["filename*"]; ok {
				// RFC 5987 encoded → decode
				if decoded, derr := decodeRFC5987(fn); derr == nil {
					return sanitizeFilename(decoded)
				}
			}
			if fn := params["filename"]; fn != "" {
				return sanitizeFilename(fn)
			}
		}
	}

	// Priority 2: from URL path
	u, err := url.Parse(urlStr)
	if err == nil && u.Path != "" {
		base := path.Base(u.Path)
		if base != "." && base != "/" {
			return sanitizeFilename(base)
		}
	}

	// Priority 3: fallback with extension guess
	ct := resp.Header.Get("Content-Type")
	if ct != "" {
		mtype, _, _ := mime.ParseMediaType(ct) // ignore params like charset
		if ext, ok := mimeToExt[mtype]; ok {
			return "downloaded_file" + ext
		}
	}
	return "downloaded_file"
}

// decodeRFC5987 decodes a RFC 5987 encoded filename* value
// Example inputs:
//
//	UTF-8''R%C3%A9sum%C3%A9.pdf
//	ISO-8859-1''r%C3%A9sum%C3%A9.pdf
//
// Returns the decoded string or an error if the format is invalid
func decodeRFC5987(value string) (string, error) {
	// Split into charset''value
	parts := strings.SplitN(value, "''", 2)
	if len(parts) != 2 {
		return "", errors.New("invalid RFC 5987 format: missing '' separator")
	}

	charset := strings.ToLower(parts[0])
	encoded := parts[1]

	if charset != "utf-8" && charset != "utf8" {
		// In practice most servers use UTF-8
		// You could add support for iso-8859-1 etc. if needed
		return "", errors.New("unsupported charset in filename*: " + charset)
	}

	// Percent-decode (url.QueryUnescape handles %XX sequences)
	decoded, err := url.QueryUnescape(encoded)
	if err != nil {
		return "", err
	}

	return decoded, nil
}

// sanitizeFilename cleans a filename so it can be safely used on disk
// Removes/replaces invalid characters, prevents path traversal, etc.
func sanitizeFilename(name string) string {
	if name == "" {
		return "unnamed_file"
	}

	// Replace common problematic characters with underscore
	// Keep letters, digits, many common symbols, but remove control chars
	var sb strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			sb.WriteRune(r)
		case strings.ContainsRune(" -_.,()[]{}'", r):
			sb.WriteRune(r)
		default:
			sb.WriteRune('_')
		}
	}

	clean := sb.String()

	// Collapse multiple underscores / spaces
	clean = regexp.MustCompile(`_+`).ReplaceAllString(clean, "_")
	clean = regexp.MustCompile(`\s+`).ReplaceAllString(clean, "_")
	clean = strings.Trim(clean, "_- ")

	// Prevent path traversal
	clean = strings.TrimPrefix(clean, ".")
	clean = strings.TrimPrefix(clean, "/")
	clean = filepath.Base(clean) // removes any sneaky directory components

	// Limit length (most filesystems are happy with ~255 bytes)
	const maxLen = 200
	if len(clean) > maxLen {
		clean = clean[:maxLen]
	}

	if clean == "" {
		return "unnamed_file"
	}

	return clean
}
