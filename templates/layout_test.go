package templates

import (
	"os"
	"strings"
	"testing"
)

func TestCartoAPIKey(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T)
		want  string
	}{
		{
			name: "unset",
			setup: func(t *testing.T) {
				t.Helper()
				if err := os.Unsetenv("CARTO_API_KEY"); err != nil {
					t.Fatal(err)
				}
			},
			want: "",
		},
		{
			name: "empty",
			setup: func(t *testing.T) {
				t.Helper()
				t.Setenv("CARTO_API_KEY", "")
			},
			want: "",
		},
		{
			name: "trims surrounding whitespace",
			setup: func(t *testing.T) {
				t.Helper()
				t.Setenv("CARTO_API_KEY", "  abc123  ")
			},
			want: "abc123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)
			if got := cartoAPIKey(); got != tt.want {
				t.Fatalf("cartoAPIKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoogleFontsURL(t *testing.T) {
	for _, tc := range []struct {
		body    string
		heading string
		want    string
	}{
		{"inter", "playfair", "https://fonts.googleapis.com/css2?family=Playfair+Display:wght@400;700&family=Inter:wght@300;400;500;600&display=swap"},
		{"montserrat", "lora", "https://fonts.googleapis.com/css2?family=Lora:wght@400;700&family=Montserrat:wght@300;400;500;600&display=swap"},
		{"cormorant", "cormorant", "https://fonts.googleapis.com/css2?family=Cormorant+Garamond:wght@300;400;500;600;700&display=swap"},
		{"", "", "https://fonts.googleapis.com/css2?family=Playfair+Display:wght@400;700&family=Inter:wght@300;400;500;600&display=swap"},
		{"roboto", "roboto", "https://fonts.googleapis.com/css2?family=Playfair+Display:wght@400;700&family=Inter:wght@300;400;500;600&display=swap"},
	} {
		if got := googleFontsURL(tc.body, tc.heading); got != tc.want {
			t.Errorf("googleFontsURL(%q, %q) = %q, want %q", tc.body, tc.heading, got, tc.want)
		}
	}
}

func TestDefaultFontStyle(t *testing.T) {
	for _, tc := range []struct {
		font string
		want string
	}{
		{"inter", "--font-default:Inter, sans-serif;"},
		{"source-sans", `--font-default:"Source Sans 3", sans-serif;`},
		{"", "--font-default:Inter, sans-serif;"},
		{"roboto", "--font-default:Inter, sans-serif;"},
	} {
		if got := defaultFontStyle(tc.font); got != tc.want {
			t.Errorf("defaultFontStyle(%q) = %q, want %q", tc.font, got, tc.want)
		}
	}
}

func TestHeadingFontStyle(t *testing.T) {
	for _, tc := range []struct {
		font string
		want string
	}{
		{"playfair", `--font-heading:"Playfair Display", serif;`},
		{"lora", "--font-heading:Lora, serif;"},
		{"", `--font-heading:"Playfair Display", serif;`},
		{"roboto", `--font-heading:"Playfair Display", serif;`},
	} {
		if got := headingFontStyle(tc.font); got != tc.want {
			t.Errorf("headingFontStyle(%q) = %q, want %q", tc.font, got, tc.want)
		}
	}
}

func TestDashboardFontsURL(t *testing.T) {
	got := dashboardFontsURL()
	if !strings.HasPrefix(got, "https://fonts.googleapis.com/css2?") {
		t.Errorf("dashboardFontsURL() = %q, want the css2 base", got)
	}
	for _, family := range []string{
		"Playfair+Display:wght@400;700",
		"Cormorant+Garamond:wght@300;400;500;600;700",
		"Lora:wght@400;700",
		"EB+Garamond:wght@400;700",
		"Libre+Baskerville:wght@400;700",
		"Inter:wght@300;400;500;600",
		"Source+Sans+3:wght@300;400;500;600",
		"Montserrat:wght@300;400;500;600",
		"Jost:wght@300;400;500;600",
		"Work+Sans:wght@300;400;500;600",
	} {
		if !strings.Contains(got, "family="+family) {
			t.Errorf("dashboardFontsURL() = %q, misses family %q", got, family)
		}
	}
	if got := strings.Count(got, "Cormorant+Garamond"); got != 1 {
		t.Errorf("dashboardFontsURL() mentions Cormorant %d times, want 1", got)
	}
}
