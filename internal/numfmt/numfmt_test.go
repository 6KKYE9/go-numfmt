package numfmt

import (
	"math"
	"testing"
)

func TestGroup(t *testing.T) {
	cases := map[string]string{
		"1":          "1",
		"12":         "12",
		"123":        "123",
		"1234":       "1,234",
		"1234567":    "1,234,567",
		"1234567890": "1,234,567,890",
	}
	for in, want := range cases {
		if got := Group(in, ","); got != want {
			t.Errorf("Group(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGroupNegative(t *testing.T) {
	if got := Group("-1234567", ","); got != "-1,234,567" {
		t.Fatalf("负数分组错了: %q", got)
	}
}

// 小数部分不能被分组，不然 1234.5678 会变成 1,234.567,8
func TestGroupKeepsFraction(t *testing.T) {
	if got := Group("1234.5678", ","); got != "1,234.5678" {
		t.Fatalf("小数部分不该分组: %q", got)
	}
}

func TestGroupCustomSep(t *testing.T) {
	if got := Group("1234567", " "); got != "1 234 567" {
		t.Fatalf("自定义分隔符错了: %q", got)
	}
}

func TestHumanDecimal(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0 B"},
		{999, "999 B"},
		{1000, "1.00 KB"},
		{1500, "1.50 KB"},
		{1000000, "1.00 MB"},
		{1500000000, "1.50 GB"},
	}
	for _, c := range cases {
		if got := Human(c.in, false, 2); got != c.want {
			t.Errorf("Human(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHumanBinary(t *testing.T) {
	if got := Human(1024, true, 2); got != "1.00 KiB" {
		t.Fatalf("1024 应为 1.00 KiB，实际 %q", got)
	}
	if got := Human(1048576, true, 2); got != "1.00 MiB" {
		t.Fatalf("1M 应为 1.00 MiB，实际 %q", got)
	}
}

// 纯字节数带小数很怪，1.00 B 应该显示成 1 B
func TestHumanBytesNoDecimals(t *testing.T) {
	if got := Human(512, false, 2); got != "512 B" {
		t.Fatalf("字节数不该带小数: %q", got)
	}
}

func TestHumanNegative(t *testing.T) {
	if got := Human(-1500, false, 2); got != "-1.50 KB" {
		t.Fatalf("负数错了: %q", got)
	}
}

// 超大数不能越界跑到 units 数组外面
func TestHumanHuge(t *testing.T) {
	got := Human(math.Pow(1000, 8), false, 2)
	if got == "" {
		t.Fatal("超大数不该返回空")
	}
	// 最大单位是 EB，再大也只能停在 EB
	if got[len(got)-2:] != "EB" {
		t.Fatalf("应停在 EB，实际 %q", got)
	}
}

func TestParseHuman(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"100", 100},
		{"100B", 100},
		{"1KB", 1000},
		{"1.5KB", 1500},
		{"1KiB", 1024},
		{"2MiB", 2 * 1024 * 1024},
		{"1 GB", 1e9},
	}
	for _, c := range cases {
		got, err := ParseHuman(c.in)
		if err != nil {
			t.Errorf("ParseHuman(%q) 报错: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseHuman(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestParseHumanBad(t *testing.T) {
	for _, s := range []string{"", "abc", "KB", "1XB"} {
		if _, err := ParseHuman(s); err == nil {
			t.Errorf("%q 应该报错", s)
		}
	}
}

// 转过去再转回来不能差太多
func TestHumanRoundTrip(t *testing.T) {
	orig := 1536.0
	s := Human(orig, true, 2)
	back, err := ParseHuman(s)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(back-orig) > 1 {
		t.Fatalf("来回转差太多: %v -> %s -> %v", orig, s, back)
	}
}

func TestPercent(t *testing.T) {
	got, err := Percent(25, 200)
	if err != nil {
		t.Fatal(err)
	}
	if got != "12.50%" {
		t.Fatalf("want 12.50%%, got %s", got)
	}
}

// 分母为 0 得报错，不能给 NaN 或 Inf
func TestPercentZeroTotal(t *testing.T) {
	if _, err := Percent(1, 0); err == nil {
		t.Fatal("分母为 0 应该报错")
	}
}
