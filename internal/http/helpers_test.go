package httpx

import "testing"

func TestSanitizeFilename(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "keeps safe name", input: "video.mp4", want: "video.mp4"},
		{name: "drops parent paths", input: "../video.mp4", want: "video.mp4"},
		{name: "replaces spaces and symbols", input: "my clip @ 2026!.mp4", want: "my_clip___2026_.mp4"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := sanitizeFilename(tt.input); got != tt.want {
				t.Fatalf("sanitizeFilename(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMimeFromExt(t *testing.T) {
	t.Parallel()

	if got := mimeFromExt("clip.mp4"); got == "" {
		t.Fatalf("mimeFromExt returned empty for mp4")
	}
	if got := mimeFromExt("clip"); got != "" {
		t.Fatalf("mimeFromExt without extension = %q, want empty", got)
	}
}

func TestItoa(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input int64
		want  string
	}{
		{input: 0, want: "0"},
		{input: 42, want: "42"},
		{input: -7, want: "-7"},
	}

	for _, tt := range tests {
		if got := itoa(tt.input); got != tt.want {
			t.Fatalf("itoa(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
