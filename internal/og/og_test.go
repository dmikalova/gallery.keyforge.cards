package og

import (
	"bytes"
	"context"
	"image/jpeg"
	"testing"
)

func TestCollageIsALinkPreview(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	// No card images: the collage still has the background and the name.
	b, err := r.Collage(context.Background(), "test", "KeyForge card gallery", nil)
	if err != nil {
		t.Fatal(err)
	}

	img, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}

	if s := img.Bounds().Size(); s.X != Width || s.Y != Height {
		t.Errorf("size = %v, want %dx%d", s, Width, Height)
	}

	if again, _ := r.Collage(
		context.Background(),
		"test",
		"KeyForge card gallery",
		nil,
	); !bytes.Equal(
		again,
		b,
	) {
		t.Error("the same key gives another image")
	}
}

func TestWrap(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}

	lines := wrap(r.faces.body, "Before Fight: Deal 1 damage to each enemy creature.", 300)
	if len(lines) < 2 {
		t.Errorf("lines = %q, want the text in more than one line", lines)
	}
}
