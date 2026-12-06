package lib

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/text/unicode/norm"
)

var (
	headingUnwantedRegex = regexp.MustCompile(`[^\p{Hangul}a-zA-Z0-9\s-]+`)
	headingHyphenRegex   = regexp.MustCompile(`[\s-]+`)
)

// HeadingAnchor is an inline AST node appended inside headings to render
// GitHub-style octicon anchor links matching github-markdown.css.
type HeadingAnchor struct {
	gast.BaseInline
	ID string
}

var KindHeadingAnchor = gast.NewNodeKind("HeadingAnchor")

func (n *HeadingAnchor) Kind() gast.NodeKind {
	return KindHeadingAnchor
}

func (n *HeadingAnchor) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, map[string]string{"ID": n.ID}, nil)
}

func slugifyHeading(headingText string) string {
	s := norm.NFC.String(strings.ToLower(strings.TrimSpace(headingText)))
	s = headingUnwantedRegex.ReplaceAllString(s, "")
	s = headingHyphenRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "heading"
	}
	return s
}

func extractHeadingText(h *gast.Heading, source []byte) string {
	var buf bytes.Buffer
	_ = gast.Walk(h, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		if !entering {
			return gast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *gast.Text:
			val := node.Segment.Value(source)
			isCodeSpan := node.Parent() != nil && node.Parent().Kind() == gast.KindCodeSpan
			if !node.IsRaw() && !isCodeSpan {
				val = util.UnescapePunctuations(val)
			}
			buf.Write(val)
			if node.SoftLineBreak() || node.HardLineBreak() {
				buf.WriteString(" ")
			}
		case *gast.String:
			buf.Write(node.Value)
		}
		return gast.WalkContinue, nil
	})
	return buf.String()
}

func extractNodeID(n gast.Node) (string, bool) {
	val, ok := n.AttributeString("id")
	if !ok {
		return "", false
	}
	var raw string
	switch v := val.(type) {
	case []byte:
		raw = string(v)
	case string:
		raw = v
	default:
		return "", false
	}
	id := norm.NFC.String(strings.TrimSpace(raw))
	if id == "" {
		return "", false
	}
	return id, true
}

type headingAnchorTransformer struct{}

func (t *headingAnchorTransformer) Transform(doc *gast.Document, reader text.Reader, pc parser.Context) {
	var headings []*gast.Heading
	usedIDs := make(map[string]bool)

	// Pass 1: Reserve all manually specified IDs before generating automatic ones
	// so manual {#custom-id} attributes always take precedence regardless of position.
	_ = gast.Walk(doc, func(n gast.Node, entering bool) (gast.WalkStatus, error) {
		if !entering {
			return gast.WalkContinue, nil
		}
		if h, ok := n.(*gast.Heading); ok {
			headings = append(headings, h)
		}
		if id, ok := extractNodeID(n); ok {
			usedIDs[id] = true
		}
		return gast.WalkContinue, nil
	})

	source := reader.Source()

	// Pass 2: Assign unique Korean-aware IDs where missing and append GitHub anchor nodes.
	for _, h := range headings {
		id, hasManual := extractNodeID(h)
		if !hasManual {
			base := slugifyHeading(extractHeadingText(h, source))
			id = base
			for suffix := 1; usedIDs[id]; suffix++ {
				id = fmt.Sprintf("%s-%d", base, suffix)
			}
			usedIDs[id] = true
			h.SetAttributeString("id", []byte(id))
		}

		h.AppendChild(h, &HeadingAnchor{ID: id})
	}
}

type headingAnchorHTMLRenderer struct{}

func (r *headingAnchorHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindHeadingAnchor, r.renderHeadingAnchor)
}

func (r *headingAnchorHTMLRenderer) renderHeadingAnchor(w util.BufWriter, source []byte, node gast.Node, entering bool) (gast.WalkStatus, error) {
	if entering {
		n := node.(*HeadingAnchor)
		fmt.Fprintf(w, `<a class="anchor" href="#%s" aria-hidden="true"><span class="octicon octicon-link"></span></a>`, stdhtml.EscapeString(n.ID))
	}
	return gast.WalkContinue, nil
}

type headingAnchorExtension struct{}

// HeadingAnchorExtension assigns Korean-friendly automatic heading IDs (respecting manual {#id} priority)
// and appends GitHub-style anchor links inside headings.
var HeadingAnchorExtension = &headingAnchorExtension{}

func (e *headingAnchorExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithASTTransformers(
			util.Prioritized(&headingAnchorTransformer{}, 500),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&headingAnchorHTMLRenderer{}, 500),
		),
	)
}
