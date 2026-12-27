package branding

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// Tone is the ink a one-colour mark is served in.
type Tone int

const (
	// ToneAuto follows the reader's colour scheme, black on light and white on dark.
	ToneAuto Tone = iota
	// ToneLight serves black ink.
	ToneLight
	// ToneDark serves white ink.
	ToneDark
)

const (
	inkLight  = "#000000"
	inkDark   = "#ffffff"
	toneClass = "za-tone"
)

// ParseTone reads a tone parameter; an empty value is auto.
func ParseTone(value string) (Tone, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "auto":
		return ToneAuto, nil
	case "light":
		return ToneLight, nil
	case "dark":
		return ToneDark, nil
	default:
		return ToneAuto, errors.New("tone must be auto, light or dark")
	}
}

// ApplyTone rewrites a one-colour SVG so its ink follows tone. A multi-colour
// SVG, a raster image or bytes it cannot read come back unchanged: recolouring a
// picture is not a decision this package may make.
func ApplyTone(data []byte, contentType string, tone Tone) []byte {
	if !strings.HasPrefix(contentType, "image/svg") {
		return data
	}
	out, ok := recolourSVG(data, tone)
	if !ok {
		return data
	}
	return out
}

type svgElement struct {
	name  xml.Name
	attrs []xml.Attr
}

type svgToken struct {
	start *svgElement
	end   *xml.Name
	text  []byte
}

func recolourSVG(data []byte, tone Tone) ([]byte, bool) {
	tokens, ok := readSVG(data)
	if !ok || len(tokens) == 0 {
		return nil, false
	}
	inks, ok := collectInks(tokens)
	if !ok || len(inks) > 1 {
		return nil, false
	}
	return writeTonedSVG(tokens, tone), true
}

func readSVG(data []byte) ([]svgToken, bool) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.Entity = map[string]string{}
	dec.CharsetReader = latin1Reader
	var tokens []svgToken
	for {
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) {
			return tokens, true
		}
		if err != nil {
			return nil, false
		}
		switch t := tok.(type) {
		case xml.Directive, xml.ProcInst, xml.Comment:
			continue
		case xml.StartElement:
			el := svgElement{name: t.Name, attrs: append([]xml.Attr(nil), t.Attr...)}
			tokens = append(tokens, svgToken{start: &el})
		case xml.EndElement:
			name := t.Name
			tokens = append(tokens, svgToken{end: &name})
		case xml.CharData:
			tokens = append(tokens, svgToken{text: append([]byte(nil), t.Copy()...)})
		}
	}
}

func collectInks(tokens []svgToken) (map[string]bool, bool) {
	inks := map[string]bool{}
	for _, tok := range tokens {
		if tok.start == nil {
			continue
		}
		for _, attr := range tok.start.attrs {
			switch strings.ToLower(attr.Name.Local) {
			case "fill", "stroke", "stop-color", "color":
				ink, isInk, ok := normaliseInk(attr.Value)
				if !ok {
					return nil, false
				}
				if isInk {
					inks[ink] = true
				}
			case "style":
				for _, decl := range strings.Split(attr.Value, ";") {
					name, value, found := strings.Cut(decl, ":")
					if !found {
						continue
					}
					switch strings.ToLower(strings.TrimSpace(name)) {
					case "fill", "stroke", "stop-color", "color":
						ink, isInk, ok := normaliseInk(value)
						if !ok {
							return nil, false
						}
						if isInk {
							inks[ink] = true
						}
					}
				}
			}
		}
	}
	return inks, true
}

func normaliseInk(value string) (string, bool, bool) {
	v := strings.ToLower(strings.TrimSpace(value))
	switch {
	case v == "":
		return "", false, true
	case v == "none", v == "transparent", v == "currentcolor", v == "inherit":
		return "", false, true
	case strings.HasPrefix(v, "url("):
		return "", false, true
	}
	if rgb, ok := parseHexInk(v); ok {
		return rgb, true, true
	}
	if rgb, ok := parseFuncInk(v); ok {
		return rgb, true, true
	}
	return "", false, false
}

func parseHexInk(v string) (string, bool) {
	if !strings.HasPrefix(v, "#") {
		return "", false
	}
	digits := v[1:]
	switch len(digits) {
	case 3:
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	case 4:
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	case 6, 8:
		digits = digits[:6]
	default:
		return "", false
	}
	if !isHex(digits) {
		return "", false
	}
	return "#" + digits, true
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func parseFuncInk(v string) (string, bool) {
	for _, prefix := range []string{"rgb(", "rgba("} {
		if !strings.HasPrefix(v, prefix) {
			continue
		}
		body := strings.TrimSuffix(strings.TrimPrefix(v, prefix), ")")
		parts := strings.Split(body, ",")
		if len(parts) < 3 {
			return "", false
		}
		var out strings.Builder
		out.WriteByte('#')
		for _, part := range parts[:3] {
			n, ok := parseChannel(part)
			if !ok {
				return "", false
			}
			out.WriteString(hexByte(n))
		}
		return out.String(), true
	}
	return "", false
}

func parseChannel(part string) (int, bool) {
	part = strings.TrimSpace(part)
	if part == "" || len(part) > 3 {
		return 0, false
	}
	n := 0
	for _, r := range part {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	if n > 255 {
		return 0, false
	}
	return n, true
}

func hexByte(n int) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[n>>4], digits[n&0xf]})
}

func writeTonedSVG(tokens []svgToken, tone Tone) []byte {
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)
	styleWritten := false
	for _, tok := range tokens {
		switch {
		case tok.start != nil:
			el := stripInk(*tok.start)
			_ = enc.EncodeToken(xml.StartElement{Name: el.name, Attr: el.attrs})
			if !styleWritten && el.name.Local == "svg" {
				writeToneStyle(enc, tone)
				styleWritten = true
			}
		case tok.end != nil:
			_ = enc.EncodeToken(xml.EndElement{Name: *tok.end})
		default:
			_ = enc.EncodeToken(xml.CharData(tok.text))
		}
	}
	_ = enc.Flush()
	return out.Bytes()
}

func stripInk(el svgElement) svgElement {
	out := svgElement{name: el.name}
	for _, attr := range el.attrs {
		switch strings.ToLower(attr.Name.Local) {
		case "fill", "stroke", "stop-color", "color":
			continue
		case "style":
			kept := stripInkDecls(attr.Value)
			if kept == "" {
				continue
			}
			attr.Value = kept
		case "class":
			attr.Value = strings.TrimSpace(attr.Value + " " + toneClass)
		}
		out.attrs = append(out.attrs, attr)
	}
	if !hasClass(out.attrs) {
		out.attrs = append(out.attrs, xml.Attr{Name: xml.Name{Local: "class"}, Value: toneClass})
	}
	return out
}

func hasClass(attrs []xml.Attr) bool {
	for _, attr := range attrs {
		if strings.EqualFold(attr.Name.Local, "class") {
			return true
		}
	}
	return false
}

func stripInkDecls(style string) string {
	var kept []string
	for _, decl := range strings.Split(style, ";") {
		name, _, found := strings.Cut(decl, ":")
		if !found {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "fill", "stroke", "stop-color", "color":
			continue
		}
		if trimmed := strings.TrimSpace(decl); trimmed != "" {
			kept = append(kept, trimmed)
		}
	}
	return strings.Join(kept, ";")
}

func writeToneStyle(enc *xml.Encoder, tone Tone) {
	_ = enc.EncodeToken(xml.StartElement{Name: xml.Name{Local: "style"}})
	_ = enc.EncodeToken(xml.CharData(toneCSS(tone)))
	_ = enc.EncodeToken(xml.EndElement{Name: xml.Name{Local: "style"}})
}

func toneCSS(tone Tone) string {
	rule := func(ink string) string {
		return "." + toneClass + "{fill:" + ink + ";stroke:" + ink + ";stop-color:" + ink + "}"
	}
	switch tone {
	case ToneLight:
		return rule(inkLight)
	case ToneDark:
		return rule(inkDark)
	default:
		return rule(inkLight) + "@media (prefers-color-scheme:dark){" + rule(inkDark) + "}"
	}
}

func latin1Reader(_ string, input io.Reader) (io.Reader, error) {
	return input, nil
}
