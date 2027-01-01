package docs

import (
	"bytes"
	_ "embed"
	"fmt"
	"text/template"

	"github.com/bcdxn/opencli/gen/internal/naming"
)

//go:embed templates/md/markdown.tmpl
var mdTemplate []byte

// Markdown executes the template in combination with the spec data + options.
// The result is a fully rendered markdown document.
func Markdown(data Data) ([]byte, error) {
	t, err := template.New("markdown.tmpl").Funcs(template.FuncMap{"isShortAlias": naming.IsShortAlias, "docDefault": docDefault}).Parse(string(mdTemplate))
	if err != nil {
		return []byte{}, fmt.Errorf("unable to generate markdown docs template: %w", err)
	}

	buf := bytes.NewBuffer([]byte{})

	err = t.ExecuteTemplate(buf, "markdown.tmpl", data)
	if err != nil {
		return []byte{}, fmt.Errorf("unable to render markdown docs: %w", err)
	}

	return buf.Bytes(), nil
}
