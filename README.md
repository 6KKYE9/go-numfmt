# go-numfmt

`1234567` 这串数字一眼看不出是几百万，加个千分位才顺眼。

数字格式化：加千分位、转人类可读单位、反过来解析。零依赖。

## 装

```
go build -o go-numfmt .
```

## 用

```
go-numfmt 1234567                    # 1,234,567
go-numfmt -sep " " 1234567           # 1 234 567
go-numfmt 1234.5678                  # 1,234.5678（小数部分不动）

go-numfmt -m human 1500000           # 1.50 MB
go-numfmt -m human -b 1048576        # 1.00 MiB
go-numfmt -m human -p 0 1500000      # 2 MB

go-numfmt -m parse 1.5GB             # 1500000000
go-numfmt -m parse 2MiB              # 2097152

cat nums.txt | go-numfmt             # 管道批量处理
```

## 模式

| 模式 | 说明 |
|---|---|
| `group`（默认） | 整数部分加千分位，小数部分原样保留 |
| `human` | 字节数转 KB/MB/GB，`-b` 切 1024 进制 |
| `parse` | 反向，`1.5GB` → `1500000000` |

## 说明

- `KiB`/`MiB` 这类带 i 的按 1024 算，`KB`/`MB` 按 1000 算，符合惯例。
- 纯字节数不显示小数——`512 B` 而不是 `512.00 B`。
- 超大数最多停在 `EB`，不会越界。
- 算百分比时分母为 0 会报错，而不是给你一个 `NaN`。
