package websiteimages

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestValidateImage(t *testing.T) {
	var jpegImage, pngImage bytes.Buffer
	if err := jpeg.Encode(&jpegImage, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&pngImage, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	largeDimensions := append([]byte(nil), pngImage.Bytes()...)
	binary.BigEndian.PutUint32(largeDimensions[16:20], 10001)
	binary.BigEndian.PutUint32(largeDimensions[29:33], crc32.ChecksumIEEE(largeDimensions[12:29]))
	tooManyPixels := append([]byte(nil), pngImage.Bytes()...)
	binary.BigEndian.PutUint32(tooManyPixels[16:20], 5000)
	binary.BigEndian.PutUint32(tooManyPixels[20:24], 4001)
	binary.BigEndian.PutUint32(tooManyPixels[29:33], crc32.ChecksumIEEE(tooManyPixels[12:29]))
	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr bool
	}{
		{"jpeg", jpegImage.Bytes(), "image/jpeg", false},
		{"png", pngImage.Bytes(), "image/png", false},
		{"empty", nil, "", true},
		{"unsupported", []byte("GIF89a"), "", true},
		{"truncated png", pngImage.Bytes()[:30], "", true},
		{"oversized file", make([]byte, maxImageBytes+1), "", true},
		{"excessive dimensions", largeDimensions, "", true},
		{"excessive pixel count", tooManyPixels, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateImage(tt.data)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("validateImage() = %q, %v; want %q, error=%t", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
