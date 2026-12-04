package corpus

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strings"

	"golang.org/x/net/html"
)

// extractEPUB reads an EPUB as ordered sections. EPUB reading is not what
// epub.mdc covers (that spoke is about writing EPUB for report export), so the
// OPF is parsed directly here: the spine, not the filename order, is the
// reading order.
func extractEPUB(ctx context.Context, item Item, ref string, opts Options) (Body, error) {
	if err := ctx.Err(); err != nil {
		return Body{}, err
	}

	// An EPUB is a zip, so a remote one is read from memory through the same
	// reader as a local file. Reading only from disk would make every
	// URL-located book unimportable, which is most of them.
	zr, closeFn, err := openEPUB(ctx, item, ref, opts)
	if err != nil {
		return Body{}, err
	}
	defer closeFn()

	opfPath, err := epubOPFPath(zr)
	if err != nil {
		return Body{}, err
	}
	opf, err := readZipXML(zr, opfPath)
	if err != nil {
		return Body{}, err
	}

	var pkg struct {
		Manifest struct {
			Items []struct {
				ID   string `xml:"id,attr"`
				Href string `xml:"href,attr"`
			} `xml:"item"`
		} `xml:"manifest"`
		Spine struct {
			ItemRefs []struct {
				IDRef string `xml:"idref,attr"`
			} `xml:"itemref"`
		} `xml:"spine"`
	}
	if err := xml.Unmarshal(opf, &pkg); err != nil {
		return Body{}, fmt.Errorf("parse epub opf: %w", err)
	}

	hrefs := map[string]string{}
	for _, it := range pkg.Manifest.Items {
		hrefs[it.ID] = it.Href
	}
	base := path.Dir(opfPath)

	var sections []Section
	for _, ref := range pkg.Spine.ItemRefs {
		href, ok := hrefs[ref.IDRef]
		if !ok {
			continue
		}
		entry := path.Join(base, href)
		raw, err := readZipFile(zr, entry)
		if err != nil {
			continue // a missing spine entry is skipped, not fatal
		}
		text, title := xhtmlText(raw)
		if strings.TrimSpace(text) == "" {
			continue
		}
		if title == "" {
			title = fmt.Sprintf("Section %d", len(sections)+1)
		}
		sections = append(sections, Section{Path: []string{title}, Title: title, Text: text})
	}
	if len(sections) == 0 {
		return Body{}, fmt.Errorf("extract epub: no readable sections in %s", display(ref))
	}
	return Body{Sections: sections}, nil
}

// openEPUB returns a zip reader for a local file or a fetched remote one.
func openEPUB(ctx context.Context, item Item, ref string, opts Options) (*zip.Reader, func(), error) {
	if item.Locator != LocatorURL {
		rc, err := zip.OpenReader(ref)
		if err != nil {
			return nil, nil, fmt.Errorf("open epub: %w", err)
		}
		return &rc.Reader, func() { _ = rc.Close() }, nil
	}

	if opts.Fetch == nil {
		return nil, nil, fmt.Errorf("fetch a remote epub (%s) without a fetcher", display(ref))
	}
	// The book download follows a redirect to object storage, where the file
	// usually lives. The type was already verified by BookDownloadURL.
	raw, err := opts.Fetch.GetBookFile(ctx, ref, opts.maxBytes())
	if err != nil {
		return nil, nil, fmt.Errorf("fetch epub: %w", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, nil, fmt.Errorf("open epub from %s: %w", display(ref), err)
	}
	return zr, func() {}, nil
}

// epubOPFPath finds the package document through META-INF/container.xml.
func epubOPFPath(zr *zip.Reader) (string, error) {
	raw, err := readZipFile(zr, "META-INF/container.xml")
	if err != nil {
		return "", fmt.Errorf("extract epub: no container.xml: %w", err)
	}
	var c struct {
		Rootfiles []struct {
			FullPath  string `xml:"full-path,attr"`
			MediaType string `xml:"media-type,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := xml.Unmarshal(raw, &c); err != nil {
		return "", fmt.Errorf("extract epub: parse container.xml: %w", err)
	}
	for _, rf := range c.Rootfiles {
		if rf.FullPath != "" {
			return rf.FullPath, nil
		}
	}
	return "", fmt.Errorf("extract epub: container.xml names no rootfile")
}

func readZipXML(zr *zip.Reader, name string) ([]byte, error) {
	raw, err := readZipFile(zr, name)
	if err != nil {
		return nil, fmt.Errorf("extract epub: read %s: %w", path.Base(name), err)
	}
	return raw, nil
}

func readZipFile(zr *zip.Reader, name string) ([]byte, error) {
	name = strings.TrimPrefix(name, "./")
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		return io.ReadAll(io.LimitReader(rc, 8<<20))
	}
	return nil, fmt.Errorf("entry %s not found", name)
}

// xhtmlText flattens one XHTML document to text, using its first heading as the
// section title when there is one.
func xhtmlText(raw []byte) (text, title string) {
	doc, err := html.Parse(strings.NewReader(string(raw)))
	if err != nil {
		return "", ""
	}
	var sb strings.Builder
	walkText(doc, &sb, &title)
	out := strings.Join(strings.Fields(sb.String()), " ")
	return out, strings.TrimSpace(title)
}

func walkText(n *html.Node, sb *strings.Builder, title *string) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "script", "style", "head":
			return
		case "h1", "h2", "h3":
			if *title == "" {
				*title = nodeText(n)
			}
		}
	}
	if n.Type == html.TextNode {
		sb.WriteString(n.Data)
		sb.WriteByte(' ')
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkText(c, sb, title)
	}
}

func nodeText(n *html.Node) string {
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			sb.WriteString(c.Data)
		} else {
			sb.WriteString(nodeText(c))
		}
	}
	return strings.Join(strings.Fields(sb.String()), " ")
}
