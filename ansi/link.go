package ansi

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
)

// LinkStyle controls how a link is rendered. Given the destination URL, it
// returns whether the text part and href part should be rendered.
type LinkStyle func(url string) (showText bool, showHref bool)

// FullLinkStyler renders the link text followed by the URL (the default).
func FullLinkStyler(_ string) (bool, bool) { return true, true }

// TextLinkStyler renders only the link text, relying on OSC 8 terminal
// hyperlinks for clickability.
func TextLinkStyler(_ string) (bool, bool) { return true, false }

// URLLinkStyler renders only the URL.
func URLLinkStyler(_ string) (bool, bool) { return false, true }

// A LinkElement is used to render hyperlinks.
type LinkElement struct {
	BaseURL  string
	URL      string
	Children []ElementRenderer
	SkipText bool
	SkipHref bool
}

// Render renders a LinkElement.
func (e *LinkElement) Render(w io.Writer, ctx RenderContext) error {
	u := resolveRelativeURL(e.BaseURL, e.URL)

	if !e.SkipText {
		// Wrap text in OSC 8 hyperlink sequence for clickable links.
		fmt.Fprintf(w, "\x1b]8;;%s\x1b\\", u)
		if err := e.renderTextPart(w, ctx); err != nil {
			return err
		}
		fmt.Fprint(w, "\x1b]8;;\x1b\\")
	}
	if !e.SkipHref {
		if err := e.renderHrefPart(w, ctx); err != nil {
			return err
		}
	}
	return nil
}

func (e *LinkElement) renderTextPart(w io.Writer, ctx RenderContext) error {
	for _, child := range e.Children {
		if r, ok := child.(StyleOverriderElementRenderer); ok {
			st := ctx.options.Styles.LinkText
			if err := r.StyleOverrideRender(w, ctx, st); err != nil {
				return fmt.Errorf("glamour: error rendering with style: %w", err)
			}
		} else {
			var b bytes.Buffer
			if err := child.Render(&b, ctx); err != nil {
				return fmt.Errorf("glamour: error rendering: %w", err)
			}
			el := &BaseElement{
				Token: b.String(),
				Style: ctx.options.Styles.LinkText,
			}
			if err := el.Render(w, ctx); err != nil {
				return fmt.Errorf("glamour: error rendering: %w", err)
			}
		}
	}
	return nil
}

func (e *LinkElement) renderHrefPart(w io.Writer, ctx RenderContext) error {
	prefix := ""
	if !e.SkipText {
		prefix = " "
	}

	u, err := url.Parse(e.URL)
	if err == nil && "#"+u.Fragment != e.URL { // if the URL only consists of an anchor, ignore it
		el := &BaseElement{
			Token:  resolveRelativeURL(e.BaseURL, e.URL),
			Prefix: prefix,
			Style:  ctx.options.Styles.Link,
		}
		if err := el.Render(w, ctx); err != nil {
			return err
		}
	}
	return nil
}
