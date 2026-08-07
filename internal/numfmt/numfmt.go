package numfmt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Group 给整数部分加千分位。小数部分原样保留。
func Group(s string, sep string) string {
	if sep == "" {
		sep = ","
	}
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}

	intPart, frac, hasFrac := strings.Cut(s, ".")

	var b strings.Builder
	for i, r := range intPart {
		// 从左往右数，剩余位数是 3 的倍数时插分隔符
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(r)
	}

	out := b.String()
	if hasFrac {
		out += "." + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

var (
	binUnits = []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	decUnits = []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
)

// Human 把字节数转成人看得懂的单位。binary 为真用 1024 进制。
func Human(n float64, binary bool, prec int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	base := 1000.0
	units := decUnits
	if binary {
		base = 1024.0
		units = binUnits
	}

	i := 0
	for n >= base && i < len(units)-1 {
		n /= base
		i++
	}

	// 字节数没有小数意义，1.00 B 很怪
	if i == 0 {
		prec = 0
	}
	s := strconv.FormatFloat(n, 'f', prec, 64)
	if neg {
		s = "-" + s
	}
	return s + " " + units[i]
}

// ParseHuman 反过来，把 1.5GB 这种解析成字节数。
func ParseHuman(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("空字符串")
	}
	// 把数字和单位切开
	i := 0
	for i < len(s) && (s[i] == '-' || s[i] == '+' || s[i] == '.' || (s[i] >= '0' && s[i] <= '9')) {
		i++
	}
	numPart := strings.TrimSpace(s[:i])
	unitPart := strings.TrimSpace(strings.ToUpper(s[i:]))

	if numPart == "" {
		return 0, fmt.Errorf("没找到数字: %s", s)
	}
	v, err := strconv.ParseFloat(numPart, 64)
	if err != nil {
		return 0, fmt.Errorf("数字部分看不懂: %s", numPart)
	}
	if unitPart == "" || unitPart == "B" {
		return v, nil
	}

	// KiB 这类明确是 1024；单个 K/KB 按 1000 算
	binary := strings.Contains(unitPart, "I")
	letter := unitPart[:1]
	base := 1000.0
	if binary {
		base = 1024.0
	}

	pow := strings.Index("BKMGTPE", letter)
	if pow < 0 {
		return 0, fmt.Errorf("不认识的单位: %s", unitPart)
	}
	return v * math.Pow(base, float64(pow)), nil
}

// Percent 算百分比，分母为 0 时说清楚而不是给 NaN。
func Percent(part, total float64) (string, error) {
	if total == 0 {
		return "", fmt.Errorf("分母不能为 0")
	}
	return strconv.FormatFloat(part/total*100, 'f', 2, 64) + "%", nil
}
