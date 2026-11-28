package main

import (
	"testing"
	"time"
)

func TestExpandSnippetAcrossReferences(t *testing.T) {
	v := testVault(t)
	id := addSnippet(t, v, "Greeting", `Hello {{input:Name}} · {{select:Size=S,*M,L}} · {{clipboard}}`, "plain")
	nested, err := v.store.Find("id", id)
	if err != nil {
		t.Fatal(err)
	}
	root := Phrase{ShortID: "abc1234", ExpandedText: `{{phrase:` + nested.ShortID + `}} · {{date:+2|DD/MM/YYYY}} · \{{date}} · {{phrase:abc1234}}`}
	content, err := v.insertionSource(root)
	if err != nil {
		t.Fatal(err)
	}
	fields := insertFields(content)
	if len(fields) != 2 || fields[0].label != "Name" || fields[1].value != "M" {
		t.Fatalf("expected fields inherited from the referenced snippet, got %#v", fields)
	}
	fields[0].value = "Lin"
	got := expandPhrase(content, "Copied text", "en-US", time.Date(2024, 2, 28, 14, 30, 0, 0, time.UTC), fields)
	want := "Hello Lin · M · Copied text · 01/03/2024 · {{date}} · {{phrase:abc1234}}"
	if got != want {
		t.Fatalf("expanded snippet:\n%s\nwant:\n%s", got, want)
	}
}
