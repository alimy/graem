package model

import "testing"

func TestParseMarkdown(t *testing.T) {
	plain, entities := ParseMarkdown("Hello **bold** and _italic_ ~~gone~~ ||secret|| `code` [site](https://example.com)")
	want := "Hello bold and italic gone secret code site"
	if plain != want {
		t.Fatalf("plain = %q", plain)
	}
	kinds := map[EntityKind]bool{}
	for _, e := range entities {
		kinds[e.Kind] = true
		if e.Offset < 0 || e.Length <= 0 {
			t.Fatalf("bad entity %+v", e)
		}
	}
	for _, kind := range []EntityKind{EntityBold, EntityItalic, EntityStrike, EntitySpoiler, EntityCode, EntityLink} {
		if !kinds[kind] {
			t.Fatalf("missing entity kind %v in %+v", kind, entities)
		}
	}
	for _, e := range entities {
		if e.Kind == EntityLink && (e.URL != "https://example.com" || plain[e.Offset:e.Offset+e.Length] != "site") {
			t.Fatalf("link entity = %+v", e)
		}
	}
}

func TestParseMarkdownNestedAndEscaped(t *testing.T) {
	plain, entities := ParseMarkdown(`**bold _and italic_** \*literal\*`)
	if plain != "bold and italic *literal*" {
		t.Fatalf("plain = %q", plain)
	}
	var bold, italic bool
	for _, e := range entities {
		if e.Kind == EntityBold && e.Offset == 0 && e.Length == 15 {
			bold = true
		}
		if e.Kind == EntityItalic && e.Offset == 5 && e.Length == 10 {
			italic = true
		}
	}
	if !bold || !italic {
		t.Fatalf("entities = %+v", entities)
	}
}

func TestParseMarkdownUTF16Offsets(t *testing.T) {
	plain, entities := ParseMarkdown("😀 **hi**")
	if plain != "😀 hi" || len(entities) != 1 {
		t.Fatalf("plain=%q entities=%+v", plain, entities)
	}
	if entities[0].Offset != 3 || entities[0].Length != 2 {
		t.Fatalf("utf16 entity = %+v", entities[0])
	}
}
