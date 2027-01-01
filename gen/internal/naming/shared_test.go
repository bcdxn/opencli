package naming

import (
	"go/token"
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
		// Internal capitals are preserved rather than re-cased.
		{"photoUrls", "PhotoUrls"},
		{"api-URL", "ApiURL"},
		// Mixed, repeated, leading and trailing separators never leak into the identifier.
		{"--find__by-_status--", "FindByStatus"},
		{"-_-", ""},
		{"oauth-2-token", "Oauth2Token"},
		{"élan-über", "ÉlanÜber"},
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
		// The first word of a separated name is lowercased entirely; later words keep their capitals.
		{"API-key", "apiKey"},
		{"user-ID", "userID"},
		{"--dry__run--", "dryRun"},
		{"Élan-über", "élanÜber"},
		// A name made only of separators has no words, so it is returned unchanged.
		{"-", "-"},
		// All-caps names are lowercased before conversion.
		{"URL", "url"},
		{"ID2", "id2"},
		{"API-KEY", "apiKey"},
		{"DRY_RUN", "dryRun"},
		{"URL-path", "urlPath"},
		{"_-_", "_-_"},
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
		{"OAuth2_token.v1", "oauth2tokenv1"},
		{"Über-Café", "übercafé"},
		// Names Go would reject are prefixed.
		{"", "pkg"},
		{"-_!", "pkg"},
		{"2fa", "pkg2fa"},
		{"123", "pkg123"},
		{"import", "pkgimport"},
		{"Type", "pkgtype"},
		{"init", "pkginit"},
		{"main", "pkgmain"},
	}
	for _, tt := range tests {
		got := ToGoPackageName(tt.in)
		if got != tt.want {
			t.Errorf("toGoPackageName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestToGoPackageNameIsAlwaysValid(t *testing.T) {
	for _, in := range []string{"", "-", "7", "9-lives", "go", "func", "default", "pet"} {
		if got := ToGoPackageName(in); !token.IsIdentifier(got) {
			t.Errorf("ToGoPackageName(%q) = %q, which is not a Go identifier", in, got)
		}
	}
}

func TestBuildMethodName(t *testing.T) {
	tests := []struct {
		segments []string
		want     string
	}{
		{[]string{"pet", "add"}, "PetAdd"},
		{[]string{"petstore", "pet", "find-by-status"}, "PetstorePetFindByStatus"},
		{[]string{"pet_store", "upload-image"}, "PetStoreUploadImage"},
		{nil, ""},
	}
	for _, tt := range tests {
		if got := BuildMethodName(tt.segments); got != tt.want {
			t.Errorf("BuildMethodName(%q) = %q, want %q", tt.segments, got, tt.want)
		}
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
