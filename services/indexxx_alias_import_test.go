package services

import (
	"reflect"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestIsIndexxxURLRequiresHTTPSAndAllowedHost(t *testing.T) {
	for _, input := range []string{
		"https://www.indexxx.com/m/angel-constance",
		"https://indexxx.com/m/angel-constance",
	} {
		if !IsIndexxxURL(input) {
			t.Errorf("IsIndexxxURL(%q) = false, want true", input)
		}
	}
	for _, input := range []string{
		"http://www.indexxx.com/m/angel-constance",
		"https://evil.example/indexxx.com",
		"https://www.indexxx.com.evil.example/m/angel",
	} {
		if IsIndexxxURL(input) {
			t.Errorf("IsIndexxxURL(%q) = true, want false", input)
		}
	}
}

func TestParseIndexxxModelDocumentExtractsSupportedAliases(t *testing.T) {
	html := `<html><head><meta property="og:title" content="Angel Constance - Indexxx"></head><body>
		<h1>Angel Constance</h1>
		<a href="https://www.instagram.com/angel.constance">Instagram</a>
		<a href="https://www.femjoy.com/models/angel-constance">FemJoy</a>
		<div>MetArt 12 sets Glam, Pic</div>
		<div>FemJoy 3 sets Glam, Pic</div>
	</body></html>`
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("NewDocumentFromReader() error = %v", err)
	}

	model := ParseIndexxxModelDocument(doc, "https://www.indexxx.com/m/angel-constance")
	if model.Name != "Angel Constance" {
		t.Fatalf("model.Name = %q, want Angel Constance", model.Name)
	}
	t.Logf("lines=%v sites=%v", indexxxPageLines(doc), model.Sites)
	if len(model.Sites) != 2 {
		t.Fatalf("len(model.Sites) = %d, want 2", len(model.Sites))
	}
	if len(model.Links) != 2 {
		t.Fatalf("len(model.Links) = %d, want 2", len(model.Links))
	}
}

func TestParseIndexxxAliasRowsMapsSupportedDomains(t *testing.T) {
	got, err := ParseIndexxxAliasRows("metart.com\tDanna Bliss\t18\r\nmetartx.com | Danna\nthelifeerotic.com | Alice\nzishy.com | Zoe\nwww.euronudes1.com | Kata A\nwatch4beauty.com | Chloe Moss\nalsscan.com | Liz Ocean")
	if err != nil {
		t.Fatalf("ParseIndexxxAliasRows() error = %v", err)
	}
	want := []IndexxxAliasCandidate{
		{Domain: "metart.com", Provider: "metart", Alias: "Danna Bliss"},
		{Domain: "metartx.com", Provider: "metartx", Alias: "Danna"},
		{Domain: "thelifeerotic.com", Provider: "lifeerotic", Alias: "Alice"},
		{Domain: "zishy.com", Provider: "zishy", Alias: "Zoe"},
		{Domain: "euronudes1.com", Provider: "euronudes", Alias: "Kata A"},
		{Domain: "watch4beauty.com", Provider: "watch4beauty", Alias: "Chloe Moss"},
		{Domain: "alsscan.com", Provider: "alsscan", Alias: "Liz Ocean"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseIndexxxAliasRows() = %#v, want %#v", got, want)
	}
}

func TestParseIndexxxAliasRowsHandlesCompactCopiedRowsAndDeduplicates(t *testing.T) {
	got, err := ParseIndexxxAliasRows("metart.comiDanna Bliss 18 vid\nmetart.com | danna bliss")
	if err != nil {
		t.Fatalf("ParseIndexxxAliasRows() error = %v", err)
	}
	want := []IndexxxAliasCandidate{
		{Domain: "metart.com", Provider: "metart", Alias: "Danna Bliss"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseIndexxxAliasRows() = %#v, want %#v", got, want)
	}
}

func TestParseIndexxxAliasRowsUsesAliasCellAfterSiteURL(t *testing.T) {
	got, err := ParseIndexxxAliasRows("https://www.metart.com/models/danna\tDanna Bliss\t18")
	if err != nil {
		t.Fatalf("ParseIndexxxAliasRows() error = %v", err)
	}
	want := []IndexxxAliasCandidate{
		{Domain: "metart.com", Provider: "metart", Alias: "Danna Bliss"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseIndexxxAliasRows() = %#v, want %#v", got, want)
	}
}

func TestParseIndexxxAliasRowsParsesCopiedIndexxxRows(t *testing.T) {
	raw := `Aphroditas i 2
 euronudes1.com i Kata A 2
watch4beauty.com i Chloe Moss 1
alsscan.com i Liz Ocean 26
 flash-in-public.com i Kata A
AVRevenue sites i
 baberotica.com i Alice Nekrasova vid
femjoy.com i Alice Nekrasova 2
metartnetwork.com i 42
metart.com i Alice Nekrasova 21 vid
metartx.com i Alice Nekrasova 17 vid
 sexart.com i Alice Nekrasova 4`
	got, err := ParseIndexxxAliasRows(raw)
	if err != nil {
		t.Fatalf("ParseIndexxxAliasRows() error = %v", err)
	}
	want := []IndexxxAliasCandidate{
		{Domain: "euronudes1.com", Provider: "euronudes", Alias: "Kata A"},
		{Domain: "watch4beauty.com", Provider: "watch4beauty", Alias: "Chloe Moss"},
		{Domain: "alsscan.com", Provider: "alsscan", Alias: "Liz Ocean"},
		{Domain: "femjoy.com", Provider: "femjoy", Alias: "Alice Nekrasova"},
		{Domain: "metart.com", Provider: "metart", Alias: "Alice Nekrasova"},
		{Domain: "metartx.com", Provider: "metartx", Alias: "Alice Nekrasova"},
		{Domain: "sexart.com", Provider: "sexart", Alias: "Alice Nekrasova"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseIndexxxAliasRows() = %#v, want %#v", got, want)
	}
}

func TestParseIndexxxAliasRowsIgnoresUnsupportedAndDomainLookalikes(t *testing.T) {
	got, err := ParseIndexxxAliasRows("metartnetwork.comi34\nunknownstudio.com | Alias\nmetart.com | Danna")
	if err != nil {
		t.Fatalf("ParseIndexxxAliasRows() error = %v", err)
	}
	want := []IndexxxAliasCandidate{
		{Domain: "metart.com", Provider: "metart", Alias: "Danna"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseIndexxxAliasRows() = %#v, want %#v", got, want)
	}
}

func TestParseIndexxxAliasRowsRejectsEmptyOrUnrecognizedInput(t *testing.T) {
	for _, input := range []string{"", "some unrelated pasted text"} {
		if _, err := ParseIndexxxAliasRows(input); err == nil {
			t.Errorf("ParseIndexxxAliasRows(%q) succeeded, want an explanatory error", input)
		}
	}
}
