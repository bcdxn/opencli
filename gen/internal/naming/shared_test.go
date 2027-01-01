package naming

import (
	"strings"
	"testing"
)

func TestToPascalCase(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"find-by-status", "FindByStatus"},
		{"photo_urls", "PhotoUrls"},
		{"petstore", "Petstore"},
		{"a-b-c-d", "ABCD"},
		{"AlreadyPascal", "AlreadyPascal"},
		{"", ""},
	}
	for _, tt := range tests {
		got := ToPascalCase(tt.in)
		if got != tt.want {
			t.Errorf("toPascalCase(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"path-to-req-body", "pathToReqBody"},
		{"first_name", "firstName"},
		{"firstName", "firstName"},
		{"SingleWord", "singleWord"},
		{"", ""},
	}
	for _, tt := range tests {
		got := ToCamelCase(tt.in)
		if got != tt.want {
			t.Errorf("toCamelCase(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestToGoPackageName(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"find-by-status", "findbystatus"},
		{"UploadImage", "uploadimage"},
		{"hello_world!", "helloworld"},
	}
	for _, tt := range tests {
		got := ToGoPackageName(tt.in)
		if got != tt.want {
			t.Errorf("toGoPackageName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBuildMethodName(t *testing.T) {
	got := BuildMethodName([]string{"pet", "add"})
	if got != "PetAdd" {
		t.Errorf("buildMethodName = %q, want %q", got, "PetAdd")
	}
}

func TestSplitAliases(t *testing.T) {
	shorthand, extra := SplitAliases([]string{"v", "verbose", "V"})
	if shorthand != "v" {
		t.Errorf("shorthand = %q, want %q", shorthand, "v")
	}
	if len(extra) != 2 || extra[0] != "verbose" || extra[1] != "V" {
		t.Errorf("extra = %v, want [verbose V]", extra)
	}

	// No single-char alias
	shorthand, extra = SplitAliases([]string{"long1", "long2"})
	if shorthand != "" || len(extra) != 2 {
		t.Errorf("no shorthand case failed: shorthand=%q, extra=%v", shorthand, extra)
	}
}

func TestIsShortAlias(t *testing.T) {
	for alias, want := range map[string]bool{"v": true, "V": true, "7": true, "é": true, "": false, "vv": false, "verbose": false} {
		if got := IsShortAlias(alias); got != want {
			t.Errorf("isShortAlias(%q) = %v, want %v", alias, got, want)
		}
	}
}

func TestSplitFlagAliases(t *testing.T) {
	shorts, longs := SplitFlagAliases([]string{"v", "verbose", "V", "loud", "q"})
	if got := strings.Join(shorts, ","); got != "v,V,q" {
		t.Errorf("shorts = %q, want %q", got, "v,V,q")
	}
	if got := strings.Join(longs, ","); got != "verbose,loud" {
		t.Errorf("longs = %q, want %q", got, "verbose,loud")
	}

	shorts, longs = SplitFlagAliases(nil)
	if len(shorts) != 0 || len(longs) != 0 {
		t.Errorf("expected no aliases, got shorts=%v longs=%v", shorts, longs)
	}
}
