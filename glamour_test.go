package glamour

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/x/exp/golden"
)

const markdown = "testdata/readme.markdown.in"

func TestTermRendererWriter(t *testing.T) {
	r, err := NewTermRenderer(
		WithStandardStyle(styles.DarkStyle),
	)
	if err != nil {
		t.Fatal(err)
	}

	in, err := os.ReadFile(markdown)
	if err != nil {
		t.Fatal(err)
	}

	_, err = r.Write(in)
	if err != nil {
		t.Fatal(err)
	}
	err = r.Close()
	if err != nil {
		t.Fatal(err)
	}

	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, b)
}

func TestTermRenderer(t *testing.T) {
	r, err := NewTermRenderer(
		WithStandardStyle("dark"),
	)
	if err != nil {
		t.Fatal(err)
	}

	in, err := os.ReadFile(markdown)
	if err != nil {
		t.Fatal(err)
	}

	b, err := r.Render(string(in))
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(b))
}

func TestWithEmoji(t *testing.T) {
	r, err := NewTermRenderer(
		WithEmoji(),
	)
	if err != nil {
		t.Fatal(err)
	}

	b, err := r.Render(":+1:")
	if err != nil {
		t.Fatal(err)
	}
	b = strings.TrimSpace(b)

	// Thumbs up unicode character
	td := "\U0001f44d"

	if td != b {
		t.Errorf("Rendered output doesn't match!\nExpected: `\n%s`\nGot: `\n%s`\n", td, b)
	}
}

func TestWithPreservedNewLines(t *testing.T) {
	r, err := NewTermRenderer(
		WithPreservedNewLines(),
	)
	if err != nil {
		t.Fatal(err)
	}

	in, err := os.ReadFile("testdata/preserved_newline.in")
	if err != nil {
		t.Fatal(err)
	}

	b, err := r.Render(string(in))
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(b))
}

func TestStyles(t *testing.T) {
	_, err := NewTermRenderer(
		WithAutoStyle(),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewTermRenderer(
		WithStandardStyle(styles.AutoStyle),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewTermRenderer(
		WithEnvironmentConfig(),
	)
	if err != nil {
		t.Fatal(err)
	}
}

// TestCustomStyle checks the expected errors with custom styling. We need to
// support built-in styles and custom style sheets.
func TestCustomStyle(t *testing.T) {
	md := "testdata/example.md"
	tests := []struct {
		name      string
		stylePath string
		err       error
		expected  string
	}{
		{name: "style exists", stylePath: "testdata/custom.style", err: nil, expected: "testdata/custom.style"},
		{name: "style doesn't exist", stylePath: "testdata/notfound.style", err: os.ErrNotExist, expected: styles.AutoStyle},
		{name: "style is empty", stylePath: "", err: nil, expected: styles.AutoStyle},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GLAMOUR_STYLE", tc.stylePath)
			g, err := NewTermRenderer(
				WithEnvironmentConfig(),
			)
			if !errors.Is(err, tc.err) {
				t.Fatal(err)
			}
			if !errors.Is(tc.err, os.ErrNotExist) {
				w, err := NewTermRenderer(WithStylePath(tc.expected))
				if err != nil {
					t.Fatal(err)
				}
				text, _ := os.ReadFile(md)
				want, err := w.RenderBytes(text)
				got, err := g.RenderBytes(text)
				if !bytes.Equal(want, got) {
					t.Error("Wrong style used")
				}
			}
		})
	}
}

func TestRenderHelpers(t *testing.T) {
	in, err := os.ReadFile(markdown)
	if err != nil {
		t.Fatal(err)
	}

	b, err := Render(string(in), "dark")
	if err != nil {
		t.Error(err)
	}

	golden.RequireEqual(t, []byte(b))
}

func TestCapitalization(t *testing.T) {
	p := true
	style := styles.DarkStyleConfig
	style.H1.Upper = &p
	style.H2.Title = &p
	style.H3.Lower = &p

	r, err := NewTermRenderer(
		WithStyles(style),
	)
	if err != nil {
		t.Fatal(err)
	}

	b, err := r.Render("# everything is uppercase\n## everything is titled\n### everything is lowercase")
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(b))
}

func FuzzData(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		func() int {
			_, err := RenderBytes(data, styles.DarkStyle)
			if err != nil {
				return 0
			}
			return 1
		}()
	})
}

func TestTableAscii(t *testing.T) {
	markdown := strings.TrimSpace(`
| Header A  | Header B  |
| --------- | --------- |
| Cell 1    | Cell 2    |
| Cell 3    | Cell 4    |
| Cell 5    | Cell 6    |
`)

	renderer, err := NewTermRenderer(
		WithStyles(styles.ASCIIStyleConfig),
		WithWordWrap(80),
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := renderer.Render(markdown)
	if err != nil {
		t.Fatal(err)
	}

	nonAsciiRegexp := regexp.MustCompile(`[^\x00-\x7f]+`)
	nonAsciiChars := nonAsciiRegexp.FindAllString(result, -1)
	if len(nonAsciiChars) > 0 {
		t.Errorf("Non-ASCII characters found in output: %v", nonAsciiChars)
	}
}

func ExampleASCIIStyleConfig() {
	markdown := strings.TrimSpace(`
| Header A  | Header B  |
| --------- | --------- |
| Cell 1    | Cell 2    |
| Cell 3    | Cell 4    |
| Cell 5    | Cell 6    |
`)

	renderer, err := NewTermRenderer(
		WithStyles(styles.ASCIIStyleConfig),
		WithWordWrap(80),
	)
	if err != nil {
		return
	}

	result, err := renderer.Render(markdown)
	if err != nil {
		return
	}
	result = strings.ReplaceAll(result, " ", ".")
	fmt.Println(result)

	// Output:
	// ..............................................................................
	// ...Header.A............................|.Header.B.............................
	// ..-------------------------------------|------------------------------------..
	// ...Cell.1..............................|.Cell.2...............................
	// ...Cell.3..............................|.Cell.4...............................
	// ...Cell.5..............................|.Cell.6...............................
}

// stripOSC8 removes OSC 8 hyperlink escape sequences, leaving only visible text.
var osc8Re = regexp.MustCompile(`\x1b\]8;[^\x1b\a]*(?:\a|\x1b\\)`)

func TestWithLinkStyler(t *testing.T) {
	md := "[Example](https://example.com)"

	tests := []struct {
		name     string
		styler   ansi.LinkStyle
		wantText bool
		wantHref bool
	}{
		{
			name:     "default (nil) shows text and href",
			styler:   nil,
			wantText: true,
			wantHref: true,
		},
		{
			name:     "FullLinkStyler shows text and href",
			styler:   ansi.FullLinkStyler,
			wantText: true,
			wantHref: true,
		},
		{
			name:     "TextLinkStyler shows only text",
			styler:   ansi.TextLinkStyler,
			wantText: true,
			wantHref: false,
		},
		{
			name:     "URLLinkStyler shows only href",
			styler:   ansi.URLLinkStyler,
			wantText: false,
			wantHref: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := []TermRendererOption{
				WithStandardStyle(styles.DarkStyle),
				WithWordWrap(80),
			}
			if tc.styler != nil {
				opts = append(opts, WithLinkStyler(tc.styler))
			}
			r, err := NewTermRenderer(opts...)
			if err != nil {
				t.Fatal(err)
			}

			result, err := r.Render(md)
			if err != nil {
				t.Fatal(err)
			}

			// Strip OSC 8 sequences so we only check visible text content.
			visible := osc8Re.ReplaceAllString(result, "")
			hasText := strings.Contains(visible, "Example")
			hasHref := strings.Contains(visible, "https://example.com")

			if hasText != tc.wantText {
				t.Errorf("text presence: got %v, want %v\nOutput: %q", hasText, tc.wantText, result)
			}
			if hasHref != tc.wantHref {
				t.Errorf("href presence: got %v, want %v\nOutput: %q", hasHref, tc.wantHref, result)
			}
		})
	}
}

func TestWithLinkStylerCustom(t *testing.T) {
	md := "[HTTP](https://example.com) and [mail](mailto:test@example.com)"

	// Custom styler: hide href for HTTP links, show for mailto.
	custom := func(url string) (bool, bool) {
		if strings.HasPrefix(url, "mailto:") {
			return true, true
		}
		return true, false
	}

	r, err := NewTermRenderer(
		WithStandardStyle(styles.DarkStyle),
		WithWordWrap(80),
		WithLinkStyler(custom),
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := r.Render(md)
	if err != nil {
		t.Fatal(err)
	}

	visible := osc8Re.ReplaceAllString(result, "")
	if !strings.Contains(visible, "HTTP") {
		t.Error("expected HTTP link text")
	}
	if strings.Contains(visible, "https://example.com") {
		t.Error("expected https URL to be hidden")
	}
	if !strings.Contains(visible, "mailto:test@example.com") {
		t.Error("expected mailto URL to be shown")
	}
}

func TestWithLinkStylerCheckboxLink(t *testing.T) {
	md := "- [ ] [example](http://example.com)"

	r, err := NewTermRenderer(
		WithStandardStyle(styles.DarkStyle),
		WithWordWrap(80),
		WithLinkStyler(ansi.TextLinkStyler),
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := r.Render(md)
	if err != nil {
		t.Fatal(err)
	}

	visible := osc8Re.ReplaceAllString(result, "")
	if !strings.Contains(visible, "example") {
		t.Errorf("expected link text 'example' in output, got: %q", visible)
	}
	if strings.Contains(visible, "http://example.com") {
		t.Errorf("expected URL to be hidden, but found 'http://example.com' in output: %q", visible)
	}
}

func TestWithChromaFormatterDefault(t *testing.T) {
	r, err := NewTermRenderer(
		WithStandardStyle(styles.DarkStyle),
	)
	if err != nil {
		t.Fatal(err)
	}

	in, err := os.ReadFile("testdata/TestWithChromaFormatter.md")
	if err != nil {
		t.Fatal(err)
	}

	b, err := r.Render(string(in))
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(b))
}

func TestWithChromaFormatterCustom(t *testing.T) {
	r, err := NewTermRenderer(
		WithStandardStyle(styles.DarkStyle),
		WithChromaFormatter("terminal16"),
	)
	if err != nil {
		t.Fatal(err)
	}

	in, err := os.ReadFile("testdata/TestWithChromaFormatter.md")
	if err != nil {
		t.Fatal(err)
	}

	b, err := r.Render(string(in))
	if err != nil {
		t.Fatal(err)
	}

	golden.RequireEqual(t, []byte(b))
}
