package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/davidbyttow/govips/v2/vips"
)

func TestMain(m *testing.M) {
	vips.LoggingSettings(nil, vips.LogLevelError)
	if err := vips.Startup(nil); err != nil {
		panic(err)
	}
	code := m.Run()
	vips.Shutdown()
	os.Exit(code)
}

func TestPreview(t *testing.T) {
	var in bytes.Buffer
	if err := png.Encode(&in, image.NewRGBA(image.Rect(0, 0, 1200, 900))); err != nil {
		t.Fatal(err)
	}
	out, err := Preview(in.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	img, err := vips.NewImageFromBuffer(out)
	if err != nil {
		t.Fatal(err)
	}
	defer img.Close()
	if img.Width() != previewWidth || img.Height() != previewHeight {
		t.Fatalf("got %dx%d, want %dx%d", img.Width(), img.Height(), previewWidth, previewHeight)
	}
}

func TestPreviewRejectsText(t *testing.T) {
	if _, err := Preview([]byte("not an image")); err == nil {
		t.Fatal("got no error")
	}
}
