package amount

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int64
		wantErr bool
	}{
		{name: "数字だけ", in: "1200", want: 1200},
		{name: "カンマ入り", in: "1,200", want: 1200},
		{name: "前後の空白", in: " 300 ", want: 300},
		{name: "ゼロ", in: "0", want: 0},
		{name: "空文字", in: "", wantErr: true},
		{name: "負の数", in: "-5", wantErr: true},
		{name: "数字でない", in: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseEmpty(t *testing.T) {
	_, err := Parse("  ")
	if !errors.Is(err, ErrEmpty) {
		t.Errorf("Parse of blank: err = %v, want ErrEmpty", err)
	}
}

// 種になる入力を与えておくと、go test でも1件ずつ実行される
func FuzzParse(f *testing.F) {
	f.Add("1,200")
	f.Add("")
	f.Add("-1")
	f.Fuzz(func(t *testing.T, s string) {
		n, err := Parse(s)
		if err != nil {
			return
		}
		if n < 0 {
			t.Errorf("Parse(%q) = %d, 負の数は返らないはず", s, n)
		}
		if back, err := Parse(Format(n)); err != nil || back != n {
			t.Errorf("Format(%d) を読み直すと %d, %v", n, back, err)
		}
	})
}
