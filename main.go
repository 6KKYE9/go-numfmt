package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go-numfmt/internal/numfmt"
)

func main() {
	mode := flag.String("m", "group", "模式: group 千分位 / human 人类可读 / parse 解析单位")
	sep := flag.String("sep", ",", "千分位分隔符")
	binary := flag.Bool("b", false, "human 模式用 1024 进制")
	prec := flag.Int("p", 2, "human 模式小数位数")
	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		for _, a := range args {
			run(a, *mode, *sep, *binary, *prec)
		}
		return
	}

	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		run(line, *mode, *sep, *binary, *prec)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "读输入失败:", err)
		os.Exit(1)
	}
}

func run(s, mode, sep string, binary bool, prec int) {
	switch mode {
	case "group":
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			fmt.Fprintf(os.Stderr, "不是数字: %s\n", s)
			os.Exit(1)
		}
		fmt.Println(numfmt.Group(s, sep))
	case "human":
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "不是数字: %s\n", s)
			os.Exit(1)
		}
		fmt.Println(numfmt.Human(v, binary, prec))
	case "parse":
		v, err := numfmt.ParseHuman(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(strconv.FormatFloat(v, 'f', -1, 64))
	default:
		fmt.Fprintf(os.Stderr, "不认识的模式: %s\n", mode)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `go-numfmt — 数字格式化

用法:
  go-numfmt [选项] [数字...]      不给参数就读标准输入

选项:
  -m 模式    group 加千分位 / human 转人类可读单位 / parse 把 1.5GB 解析成字节数
  -sep S     千分位分隔符，默认逗号
  -b         human 模式用 1024 进制（KiB/MiB）
  -p N       human 模式小数位数，默认 2

例子:
  go-numfmt 1234567                  1,234,567
  go-numfmt -m human 1500000         1.50 MB
  go-numfmt -m human -b 1048576      1.00 MiB
  go-numfmt -m parse 1.5GB           1500000000
  cat nums.txt | go-numfmt -sep " "
`)
}
