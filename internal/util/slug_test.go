package util

import "testing"

func TestSlugify(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Hello World", "hello-world"},
		{"  My Story --- v2!! ", "my-story-v2"},
		{"Mr. Smith & Co.", "mr-smith-co"},
		{"", ""},
		{"--leading--", "leading"},
	}
	for _, tc := range cases {
		if got := Slugify(tc.in); got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCountWords(t *testing.T) {
	if got := CountWords("hello world"); got != 2 {
		t.Errorf("expected 2, got %d", got)
	}
	if got := CountWords("   "); got != 0 {
		t.Errorf("expected 0 for blank, got %d", got)
	}
	if got := CountWords("one"); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}
}

func TestStripHTML(t *testing.T) {
	got := CountWords(StripHTML("<p>Hello <b>world</b></p>"))
	if got != 2 {
		t.Errorf("expected 2 words after stripping HTML, got %d", got)
	}
}
