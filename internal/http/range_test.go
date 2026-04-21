package httpx

import "testing"

func TestParseSingleRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		header  string
		size    int64
		want    ByteRange
		wantErr bool
	}{
		{
			name:   "empty header returns full file",
			header: "",
			size:   10,
			want:   ByteRange{Start: 0, End: 9, Partial: false},
		},
		{
			name:   "explicit bounded range",
			header: "bytes=2-5",
			size:   10,
			want:   ByteRange{Start: 2, End: 5, Partial: true},
		},
		{
			name:   "open ended range",
			header: "bytes=4-",
			size:   10,
			want:   ByteRange{Start: 4, End: 9, Partial: true},
		},
		{
			name:    "rejects invalid unit",
			header:  "items=0-1",
			size:    10,
			wantErr: true,
		},
		{
			name:    "rejects suffix range",
			header:  "bytes=-5",
			size:    10,
			wantErr: true,
		},
		{
			name:    "rejects multi range",
			header:  "bytes=0-1,3-4",
			size:    10,
			wantErr: true,
		},
		{
			name:    "rejects start beyond size",
			header:  "bytes=10-12",
			size:    10,
			wantErr: true,
		},
		{
			name:   "clamps end beyond size",
			header: "bytes=8-99",
			size:   10,
			want:   ByteRange{Start: 8, End: 9, Partial: true},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseSingleRange(tt.header, tt.size)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseSingleRange() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("ParseSingleRange() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
