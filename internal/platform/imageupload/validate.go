package imageupload

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"

	apperrors "github.com/samorca/gcirh/internal/platform/errors"
)

const MaxBytes = 5 << 20
const maxPixels = 20_000_000

func Validate(content []byte) (string, error) {
	invalid := apperrors.InvalidArgument("image must be a valid JPEG or PNG up to 5 MiB and 20 megapixels")
	if len(content) == 0 || len(content) > MaxBytes {
		return "", invalid
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil || (format != "jpeg" && format != "png") || config.Width < 1 || config.Height < 1 ||
		config.Width > 10_000 || config.Height > 10_000 || int64(config.Width)*int64(config.Height) > maxPixels {
		return "", invalid
	}
	if _, _, err := image.Decode(bytes.NewReader(content)); err != nil {
		return "", invalid
	}
	return "image/" + format, nil
}
