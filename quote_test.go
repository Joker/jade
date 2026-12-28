package jade

import (
	"bytes"
	"testing"
	"text/template"
)

func TestEscapedApostrophe(t *testing.T) {
	for input, want := range map[string]string{
		`!= '\''`:     "'",
		`!= 'don\'t'`: "don't",
		`!= 'a\\b'`:   `a\b`,
		`!= 'a\\\'b'`: `a\'b`,
		`!= 'a\"b'`:   `a"b`,
		`!= "a'b"`:    "a'b",
	} {
		src, err := Parse("quote", []byte(input))
		if err != nil {
			t.Fatal(err)
		}
		tpl, err := template.New("quote").Parse(src)
		if err != nil {
			t.Errorf("%s generated %s: %v", input, src, err)
			continue
		}
		var out bytes.Buffer
		if err := tpl.Execute(&out, nil); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("%s rendered %q, want %q", input, out.String(), want)
		}
	}
}
