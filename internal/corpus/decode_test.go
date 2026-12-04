package corpus

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

// A caching layer can serve a gzip body with the Content-Encoding header
// stripped. The transport then declines to inflate it, and extraction is handed
// compressed bytes; one real corpus run stored such a page as 116 chunks of gzip.
func TestDecodeBodyHandlesGzipWithoutHeader(t *testing.T) {
	const page = "<html><body><p>" + "A paragraph of the page." + "</p></body></html>"
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(page)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		body  []byte
		enc   string
		want  string
		fails bool
	}{
		{name: "gzip with no header", body: buf.Bytes(), enc: "", want: page},
		{name: "gzip with header", body: buf.Bytes(), enc: "gzip", want: page},
		{name: "plain HTML untouched", body: []byte(page), enc: "", want: page},
		{
			// A header that claims gzip over plain bytes is a broken header; the
			// bytes are the truth, so they are passed through.
			name: "mislabeled plain body", body: []byte(page), enc: "gzip", want: page,
		},
		{name: "corrupt gzip fails", body: []byte{0x1f, 0x8b, 0x08, 0x00, 0xde, 0xad}, enc: "", fails: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeBody(tt.body, tt.enc)
			if tt.fails {
				if err == nil {
					t.Fatal("want an error for a corrupt container")
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeBody: %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("decoded %q, want %q", got, tt.want)
			}
		})
	}
}

// A compressed body that reached extraction was accepted as prose, because line
// shape cannot tell random bytes from a paragraph. The gate must refuse it.
func TestGateRefusesBinaryBody(t *testing.T) {
	// Random-ish bytes with a realistic share of letters and spaces, which is
	// what defeated the shape checks.
	var b strings.Builder
	for i := 0; i < 400; i++ {
		b.WriteByte(byte(0x20 + (i*37)%0x5f))
		if i%7 == 0 {
			b.WriteByte(0x01) // a control character, which prose never carries
		}
	}
	verdict := DefaultValidator.Check(b.String(), &HTMLPage{})
	if verdict.OK {
		t.Fatal("binary body accepted as an article")
	}
	if !strings.Contains(verdict.Reason, "binary-body") {
		t.Fatalf("reason = %q, want binary-body", verdict.Reason)
	}
}

// Ordinary prose, including a page with an em dash and curly quotes, must never
// be refused by the binary check.
func TestGateAcceptsProseWithPunctuation(t *testing.T) {
	text := strings.Repeat("The committee published its findings — a short report, “unusually blunt” — on Tuesday. ", 20)
	if v := DefaultValidator.Check(text, &HTMLPage{}); !v.OK {
		t.Fatalf("prose refused: %s", v.Reason)
	}
}
