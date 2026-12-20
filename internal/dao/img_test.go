package dao

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/msvens/mphotos/internal/config"
)

// setupImgRoot points the service root at a fresh temp dir and creates the
// version folders. These tests only touch files, so they need no database.
func setupImgRoot(t *testing.T) {
	t.Helper()
	t.Setenv("MPHOTOS_SERVICE_ROOT", t.TempDir())
	if err := config.NewConfig("config_test"); err != nil {
		t.Fatal(err)
	}
	if err := CreateImageDirs(); err != nil {
		t.Fatal(err)
	}
}

// writeTestJpeg writes a w×h gradient jpeg (a flat image would compress to
// nothing and hide encoding problems).
func writeTestJpeg(t *testing.T, path string, w, h int) {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: uint8(x + y), A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := jpeg.Encode(f, m, nil); err != nil {
		t.Fatal(err)
	}
}

func jpegSize(t *testing.T, path string) (int, int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Width, cfg.Height
}

func TestGenerateImagesFromSourceSizes(t *testing.T) {
	setupImgRoot(t)
	src := filepath.Join(t.TempDir(), "src.jpg")
	writeTestJpeg(t, src, 1600, 1200)

	if err := GenerateImagesFromSource(src, "p1"); err != nil {
		t.Fatal(err)
	}
	want := map[config.PhotoType][2]int{
		config.Thumb:          {400, 400},
		config.Square:         {1200, 1200},
		config.Portrait:       {1080, 1350},
		config.Landscape:      {1200, 628},
		config.Resize:         {1200, 900},
		config.PortraitSmall:  {480, 600},
		config.LandscapeSmall: {640, 335},
		config.ResizeSmall:    {640, 480},
	}
	if len(want) != len(photoTypes) {
		t.Fatalf("test covers %d versions, photoTypes has %d", len(want), len(photoTypes))
	}
	for pt, wh := range want {
		w, h := jpegSize(t, config.PhotoFilePath(pt, "p1.jpg"))
		if w != wh[0] || h != wh[1] {
			t.Errorf("%v: got %dx%d, want %dx%d", pt, w, h, wh[0], wh[1])
		}
	}
}

// A video keeps only its versions (the poster is discarded), so its small
// versions must be made from the large ones without touching what exists.
func TestGenerateMissingSmall(t *testing.T) {
	setupImgRoot(t)
	for small, large := range smallFrom {
		w, h := 1200, 900
		switch large {
		case config.Portrait:
			w, h = 1080, 1350
		case config.Landscape:
			w, h = 1200, 628
		}
		writeTestJpeg(t, config.PhotoFilePath(large, "v1.jpg"), w, h)
		if _, err := os.Stat(config.PhotoFilePath(small, "v1.jpg")); !os.IsNotExist(err) {
			t.Fatalf("%v should not exist yet", small)
		}
	}

	made, err := GenerateMissingSmall("v1")
	if err != nil {
		t.Fatal(err)
	}
	if made != len(smallFrom) {
		t.Errorf("made %d, want %d", made, len(smallFrom))
	}
	want := map[config.PhotoType][2]int{
		config.PortraitSmall:  {480, 600},
		config.LandscapeSmall: {640, 335},
		config.ResizeSmall:    {640, 480},
	}
	mtimes := map[config.PhotoType]time.Time{}
	for pt, wh := range want {
		p := config.PhotoFilePath(pt, "v1.jpg")
		w, h := jpegSize(t, p)
		if w != wh[0] || h != wh[1] {
			t.Errorf("%v: got %dx%d, want %dx%d", pt, w, h, wh[0], wh[1])
		}
		fi, _ := os.Stat(p)
		mtimes[pt] = fi.ModTime()
	}

	// A second run finds nothing missing and leaves the files alone.
	made, err = GenerateMissingSmall("v1")
	if err != nil {
		t.Fatal(err)
	}
	if made != 0 {
		t.Errorf("second run made %d, want 0", made)
	}
	for pt, mt := range mtimes {
		fi, _ := os.Stat(config.PhotoFilePath(pt, "v1.jpg"))
		if !fi.ModTime().Equal(mt) {
			t.Errorf("%v was rewritten", pt)
		}
	}
}

func TestGenerateMissingSmallWithoutLarge(t *testing.T) {
	setupImgRoot(t)
	made, err := GenerateMissingSmall("gone")
	if err != nil {
		t.Fatal(err)
	}
	if made != 0 {
		t.Errorf("made %d with no large versions, want 0", made)
	}
}

func TestDeleteImgRemovesSmall(t *testing.T) {
	setupImgRoot(t)
	src := config.PhotoFilePath(config.Original, "d1.jpg")
	writeTestJpeg(t, src, 800, 600)
	if err := GenerateImages("d1.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteImg("d1.jpg"); err != nil {
		t.Fatal(err)
	}
	for pt := range config.PhotoPaths() {
		if _, err := os.Stat(config.PhotoFilePath(pt, "d1.jpg")); !os.IsNotExist(err) {
			t.Errorf("%v: d1.jpg still exists", pt)
		}
	}
}
