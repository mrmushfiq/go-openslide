package openslide

import (
	"testing"
)

func TestGetMPP(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	props, err := s.Properties()
	if err != nil {
		t.Fatalf("Properties() failed: %v", err)
	}

	mppX, mppY, ok := props.GetMPP()
	if !ok {
		t.Log("slide has no MPP properties (ok for generic TIFF)")
		return
	}
	if mppX <= 0 || mppY <= 0 {
		t.Fatalf("expected positive MPP values, got x=%f y=%f", mppX, mppY)
	}
	t.Logf("MPP: x=%f y=%f", mppX, mppY)
}

func TestGetObjectivePower(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	props, err := s.Properties()
	if err != nil {
		t.Fatalf("Properties() failed: %v", err)
	}

	power, ok := props.GetObjectivePower()
	if !ok {
		t.Log("slide has no objective power property (ok for generic TIFF)")
		return
	}
	t.Logf("objective power: %f", power)
}

func TestGetVendor(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	props, err := s.Properties()
	if err != nil {
		t.Fatalf("Properties() failed: %v", err)
	}

	vendor := props.GetVendor()
	if vendor == "" {
		t.Fatal("expected non-empty vendor")
	}
	t.Logf("vendor: %s", vendor)
}

func TestGetBounds(t *testing.T) {
	s, err := Open(testSlide)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer s.Close()

	props, err := s.Properties()
	if err != nil {
		t.Fatalf("Properties() failed: %v", err)
	}

	x, y, w, h, ok := props.GetBounds()
	if !ok {
		t.Log("slide has no bounds properties (ok for generic TIFF)")
		return
	}
	t.Logf("bounds: x=%d y=%d w=%d h=%d", x, y, w, h)
}
