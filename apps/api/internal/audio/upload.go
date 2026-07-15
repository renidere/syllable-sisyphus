package audio

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

// Upload size bounds. MaxUploadBytes caps a single recording; MinUploadBytes
// rejects empty/degenerate blobs that carry no usable audio.
const (
	MaxUploadBytes = 15 << 20 // 15 MiB
	MinUploadBytes = 256      // bytes
)

// Upload validation sentinels. Handlers map these to 400 via errors.Is; no
// mime/driver types leak into the transport layer.
var (
	ErrMissingFile            = errors.New("audio: missing file")
	ErrFileTooLarge           = errors.New("audio: file too large")
	ErrFileTooSmall           = errors.New("audio: file too small")
	ErrUnsupportedContentType = errors.New("audio: unsupported content type")
)

// contentTypeExt is the allow-list of accepted upload content types mapped to the
// file extension we persist under RecordingsDir. Codec parameters (e.g.
// ";codecs=opus") are stripped before lookup.
var contentTypeExt = map[string]string{
	"audio/webm": "webm",
	"audio/ogg":  "ogg",
}

// Validate checks the multipart header's declared size and content type against
// the allow-list and returns the persistable file extension. It never reads the
// file body.
func Validate(header *multipart.FileHeader) (ext string, err error) {
	if header == nil {
		return "", ErrMissingFile
	}
	if header.Size > MaxUploadBytes {
		return "", ErrFileTooLarge
	}
	if header.Size < MinUploadBytes {
		return "", ErrFileTooSmall
	}
	mediaType, _, mtErr := mime.ParseMediaType(header.Header.Get("Content-Type"))
	if mtErr != nil {
		return "", ErrUnsupportedContentType
	}
	ext, ok := contentTypeExt[strings.ToLower(mediaType)]
	if !ok {
		return "", ErrUnsupportedContentType
	}
	return ext, nil
}

// Save writes r to dir/name.ext, creating dir (0o700) if needed. It opens the
// file exclusively (O_CREATE|O_EXCL) with 0o600 perms and, on any write error,
// removes the partial file before returning so no orphan is left behind.
func Save(dir, name, ext string, r io.Reader) (path string, err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("audio: create recordings dir: %w", err)
	}
	path = filepath.Join(dir, name+"."+ext)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", fmt.Errorf("audio: create recording file: %w", err)
	}
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", fmt.Errorf("audio: write recording: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("audio: close recording: %w", err)
	}
	return path, nil
}
