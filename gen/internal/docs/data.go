// Package docs renders an OpenCLI document as Markdown, HTML or a man page. Use it through gen.Docs.
package docs

import (
	"reflect"
	"strings"

	"github.com/bcdxn/opencli/spec"
)

// Options are the options the templates read.
type Options struct {
	IncludeBadge  bool
	IncludeFooter bool
	// Embed renders HTML as a script that embeds the docs in another page, instead of a whole page.
	Embed bool
}

// Data represents the data used to render the documentation template.
type Data struct {
	Opts Options
	Doc  *spec.Document
}

// docDefault renders a flag or argument default for the generated docs: a scalar in the canonical
// text of spec.ScalarString (so 1000000 is never shown as 1e+06) and a list as its elements in
// square brackets separated by spaces, e.g. [a b].
func docDefault(def any) string {
	rv := reflect.ValueOf(def)
	if rv.Kind() != reflect.Slice {
		return spec.ScalarString(def)
	}
	parts := make([]string, rv.Len())
	for i := range parts {
		parts[i] = spec.ScalarString(rv.Index(i).Interface())
	}
	return "[" + strings.Join(parts, " ") + "]"
}
