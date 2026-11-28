package main

import (
	"errors"
	"testing"
)

func TestStartupInsertionPermission(t *testing.T) {
	unavailable := errors.New("test: permission status unavailable")
	for _, tc := range []struct {
		name   string
		status error
		open   bool
		asked  bool
		guided bool
	}{
		{name: "already granted", open: true},
		{name: "could not check", status: unavailable, open: true},
		{name: "not now", status: errAccessibility, asked: true},
		{name: "open settings", status: errAccessibility, open: true, asked: true, guided: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked, guided := false, false
			err := offerInsertionPermission(func() error { return tc.status }, func() (bool, error) {
				asked = true
				return tc.open, nil
			}, func() error {
				guided = true
				return nil
			})
			if asked != tc.asked || guided != tc.guided {
				t.Fatalf("asked %v, opened guide %v; want %v, %v", asked, guided, tc.asked, tc.guided)
			}
			if want := tc.status == unavailable; (err != nil) != want {
				t.Fatalf("unexpected permission check result: %v", err)
			}
		})
	}
}
