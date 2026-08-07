package main

import "testing"

func TestGroup(t *testing.T) {
	cases := map[string]string{
		"1":          "1",
		"123":        "123",
		"1234":       "1,234",
		"1234567":    "1,234,567",
		"1000000000": "1,000,000,000",
	}
	for in, want := range cases {
		if got := group(in, ",", 3); got != want {
			t.Errorf("group(%s)=%s 期望 %s", in, got, want)
		}
	}
}

func TestFormatNumber(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1234567.891", "1,234,567.89"},
		{"-1234.5", "-1,234.50"},
		{"0", "0.00"},
		{"1,234,567", "1,234,567.00"},
		{"￥8888", "8,888.00"},
	}
	for _, c := range cases {
		got, err := formatNumber(c.in, 2, ",", 3)
		if err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("formatNumber(%s)=%s 期望 %s", c.in, got, c.want)
		}
	}
}

func TestFormatNumberRejectsGarbage(t *testing.T) {
	if _, err := formatNumber("abc", 2, ",", 3); err == nil {
		t.Fatal("非数字应该报错")
	}
	if _, err := formatNumber("   ", 2, ",", 3); err == nil {
		t.Fatal("空输入应该报错")
	}
}

func TestNegativeZeroKeepsSign(t *testing.T) {
	// -0.001 保留两位后是 0.00，但符号不该丢
	got, err := formatNumber("-0.001", 2, ",", 3)
	if err != nil {
		t.Fatal(err)
	}
	if got != "-0.00" {
		t.Errorf("got %s", got)
	}
}

func TestToChinese(t *testing.T) {
	cases := map[int64]string{
		0:         "零",
		5:         "五",
		10:        "十",
		12:        "十二",
		100:       "一百",
		105:       "一百零五",
		1000:      "一千",
		10001:     "一万零一",
		100000000: "一亿",
		-23:       "负二十三",
	}
	for in, want := range cases {
		if got := toChinese(in); got != want {
			t.Errorf("toChinese(%d)=%s 期望 %s", in, got, want)
		}
	}
}

func TestHuman(t *testing.T) {
	units := []string{"B", "KB", "MB", "GB"}
	if got := human(512, 1024, units); got != "512B" {
		t.Errorf("got %s", got)
	}
	if got := human(1536, 1024, units); got != "1.50KB" {
		t.Errorf("got %s", got)
	}
	// 超出单位表时不该越界，停在最后一个单位
	if got := human(1<<50, 1024, units); got == "" {
		t.Error("空结果")
	}
}

func TestCleanNumber(t *testing.T) {
	if got := cleanNumber(" 1,234 "); got != "1234" {
		t.Errorf("got %q", got)
	}
	if got := cleanNumber("$1_000"); got != "1000" {
		t.Errorf("got %q", got)
	}
}
