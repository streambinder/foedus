package handlers

import (
	"os"
	"testing"
)

func TestCartoEnabled(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		t.Setenv("CARTO_API_KEY", "key123")
		if !CartoEnabled() {
			t.Error("CartoEnabled with the key set = false, want true")
		}
	})
	t.Run("unset", func(t *testing.T) {
		if err := os.Unsetenv("CARTO_API_KEY"); err != nil {
			t.Fatal(err)
		}
		if CartoEnabled() {
			t.Error("CartoEnabled with the key unset = true, want false")
		}
	})
	t.Run("blank", func(t *testing.T) {
		t.Setenv("CARTO_API_KEY", "   ")
		if CartoEnabled() {
			t.Error("CartoEnabled with a blank key = true, want false")
		}
	})
}
