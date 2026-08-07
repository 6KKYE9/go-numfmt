package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// 千分位分组。传进来的必须是纯数字串（不带符号、不带小数点）
func group(digits string, sep string, size int) string {
	if size <= 0 || len(digits) <= size {
		return digits
	}
	var parts []string
	for len(digits) > size {
		parts = append([]string{digits[len(digits)-size:]}, parts...)
		digits = digits[:len(digits)-size]
	}
	parts = append([]string{digits}, parts...)
	return strings.Join(parts, sep)
}

// 把用户输入里的干扰字符去掉：逗号、空格、货币符号
func cleanNumber(s string) string {
	r := strings.NewReplacer(",", "", " ", "", "\u00a0", "", "￥", "", "¥", "", "$", "", "_", "")
	return r.Replace(strings.TrimSpace(s))
}

func formatNumber(s string, prec int, sep string, size int) (string, error) {
	s = cleanNumber(s)
	if s == "" {
		return "", fmt.Errorf("空输入")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return "", fmt.Errorf("解析不了 %q", s)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "", fmt.Errorf("不支持 NaN/Inf")
	}
	neg := math.Signbit(v)
	txt := strconv.FormatFloat(math.Abs(v), 'f', prec, 64)
	intPart, frac := txt, ""
	if i := strings.IndexByte(txt, '.'); i >= 0 {
		intPart, frac = txt[:i], txt[i+1:]
	}
	out := group(intPart, sep, size)
	if frac != "" {
		out += "." + frac
	}
	if neg {
		out = "-" + out
	}
	return out, nil
}

var cnDigit = []rune("零一二三四五六七八九")
var cnUnit = []string{"", "十", "百", "千"}
var cnBig = []string{"", "万", "亿", "万亿"}

// 四位一节转中文，节内自己处理零的合并
func cnSection(n int) string {
	var b strings.Builder
	zero := false
	for pos := 3; pos >= 0; pos-- {
		d := n / int(math.Pow10(pos)) % 10
		if d == 0 {
			if b.Len() > 0 {
				zero = true
			}
			continue
		}
		if zero {
			b.WriteRune(cnDigit[0])
			zero = false
		}
		b.WriteRune(cnDigit[d])
		b.WriteString(cnUnit[pos])
	}
	return b.String()
}

// 整数转中文读法。只处理到万亿，再大就没意义了
func toChinese(n int64) string {
	if n == 0 {
		return "零"
	}
	sign := ""
	if n < 0 {
		sign, n = "负", -n
	}
	var secs []int
	for n > 0 {
		secs = append(secs, int(n%10000))
		n /= 10000
	}
	if len(secs) > len(cnBig) {
		return sign + strconv.FormatInt(n, 10)
	}
	var b strings.Builder
	for i := len(secs) - 1; i >= 0; i-- {
		s := secs[i]
		if s == 0 {
			// 中间整节为零，补一个零字但不重复
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "零") {
				b.WriteString("零")
			}
			continue
		}
		txt := cnSection(s)
		// 高位节非零而本节不足四位，中间要补零，比如 100000005
		if b.Len() > 0 && s < 1000 && !strings.HasSuffix(b.String(), "零") {
			b.WriteString("零")
		}
		b.WriteString(txt)
		b.WriteString(cnBig[i])
	}
	out := b.String()
	// 一十二 读作 十二
	out = strings.TrimSuffix(out, "零")
	if strings.HasPrefix(out, "一十") {
		out = out[len("一"):]
	}
	return sign + out
}

// 按 1024 进制的可读体积
func human(n float64, base float64, units []string) string {
	i := 0
	for n >= base && i < len(units)-1 {
		n /= base
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f%s", n, units[0])
	}
	return fmt.Sprintf("%.2f%s", n, units[i])
}

func run() error {
	prec := flag.Int("p", 2, "小数位数")
	sep := flag.String("sep", ",", "千分位分隔符")
	size := flag.Int("size", 3, "每组位数")
	cn := flag.Bool("cn", false, "整数转中文读法")
	hb := flag.Bool("bytes", false, "按字节量输出可读体积")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			args = append(args, line)
		}
		if err := sc.Err(); err != nil {
			return err
		}
	}
	if len(args) == 0 {
		return fmt.Errorf("用法: go-numfmt [-p 2] [-cn] [-bytes] 数字...")
	}

	for _, a := range args {
		switch {
		case *cn:
			v, err := strconv.ParseInt(cleanNumber(a), 10, 64)
			if err != nil {
				return fmt.Errorf("中文读法只支持整数: %q", a)
			}
			fmt.Println(toChinese(v))
		case *hb:
			v, err := strconv.ParseFloat(cleanNumber(a), 64)
			if err != nil {
				return fmt.Errorf("解析不了 %q", a)
			}
			fmt.Println(human(v, 1024, []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}))
		default:
			out, err := formatNumber(a, *prec, *sep, *size)
			if err != nil {
				return err
			}
			fmt.Println(out)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
