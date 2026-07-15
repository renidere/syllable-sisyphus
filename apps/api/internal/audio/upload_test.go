package audio

import (
	"errors"
	"mime/multipart"
	"net/textproto"
	"testing"
)

func header(contentType string, size int64) *multipart.FileHeader {
	h := textproto.MIMEHeader{}
	h.Set("Content-Type", contentType)
	return &multipart.FileHeader{Filename: "take.webm", Header: h, Size: size}
}

func TestValidateAcceptsAllowListedTypes(t *testing.T) {
	cases := []struct {
		contentType string
		wantExt     string
	}{
		{"audio/webm", "webm"},
		{"audio/webm;codecs=opus", "webm"},
		{"audio/ogg", "ogg"},
		{"audio/ogg;codecs=opus", "ogg"},
	}
	for _, tc := range cases {
		t.Run(tc.contentType, func(t *testing.T) {
			ext, err := Validate(header(tc.contentType, MinUploadBytes))
			if err != nil {
				t.Fatalf("Validate(%q) err = %v, want nil", tc.contentType, err)
			}
			if ext != tc.wantExt {
				t.Fatalf("Validate(%q) ext = %q, want %q", tc.contentType, ext, tc.wantExt)
			}
		})
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		header  *multipart.FileHeader
		wantErr error
	}{
		{"unknown type", header("audio/mp4", MinUploadBytes), ErrUnsupportedContentType},
		{"too large", header("audio/webm", MaxUploadBytes+1), ErrFileTooLarge},
		{"empty", header("audio/webm", MinUploadBytes-1), ErrFileTooSmall},
		{"nil header", nil, ErrMissingFile},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Validate(tc.header)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Validate err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
