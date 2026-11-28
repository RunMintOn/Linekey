package main

import (
	"strings"
	"testing"
)

func TestStarterSnippetsIncludeWorkingTemplatesInEveryLanguage(t *testing.T) {
	for _, tc := range []struct{ language, signature, date string }{
		{"en", "sig", "today"},
		{"es", "firma", "hoy"},
		{"pt", "assinatura", "hoje"},
		{"fr", "signature", "aujourdhui"},
		{"de", "signatur", "heute"},
		{"it", "firma", "oggi"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			v := testVault(t)
			v.config["language"] = tc.language
			if err := v.seedExamples(); err != nil {
				t.Fatal(err)
			}
			signature, err := v.store.Find("phrase", tc.signature)
			if err != nil {
				t.Fatal(err)
			}
			content, err := v.insertionSource(signature)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(content, "+1 202-555-0143") || strings.Contains(content, "{{phrase:") {
				t.Fatalf("starter signature did not resolve the example phone number: %q", content)
			}
			date, err := v.store.Find("phrase", tc.date)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(date.ExpandedText, "{{date}}") {
				t.Fatalf("starter date lost its dynamic placeholder: %q", date.ExpandedText)
			}
		})
	}
}
