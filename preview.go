package main

import (
	"io"
	"net/http"

	"github.com/davidbyttow/govips/v2/vips"
)

// previewWidth and previewHeight are the size of a link's preview image.
const (
	previewWidth  = 320
	previewHeight = 168
)

// Preview crops and scales an image to the size of a link preview, as WebP.
func Preview(image []byte) ([]byte, error) {
	img, err := vips.NewThumbnailFromBuffer(image, previewWidth, previewHeight, vips.InterestingCentre)
	if err != nil {
		return nil, err
	}
	defer img.Close()
	out, _, err := img.ExportWebp(vips.NewWebpExportParams())
	return out, err
}

func servePreview(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if err != nil {
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
		return
	}
	out, err := Preview(body)
	if err != nil {
		http.Error(w, "not an image we can read (3.1798855338)", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	_, _ = w.Write(out)
}
