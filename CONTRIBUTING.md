# 维护指南

开发环境使用 Go 1.24 及以上版本、Python 3.9 及以上版本和 Make。同步微信文档时还需 curl。

## 更新接口与回调

1. 运行 `make sync` 比对微信文档目录，下载新增页面并生成代码。已有页面内容变更时，运行 `python3 -B scripts/import-api-docs.py --refresh` 重新抓取全部页面，再执行 `make generate`。
2. 核对 `resources/` 中的清单变化、请求路径、字段类型与文档示例。命名映射在 `cmd/sdkgen/names.py`，字段规则在 `cmd/sdkgen/main.py`。若目录数量变化，同步调整 `catalog_test.go` 中的覆盖断言。
3. 在本地快照上运行 `make generate` 可离线重建服务、回调类型、路由和索引。将生成结果与清单一起提交。

## 本地验证

```sh
make check-generated
make check
make example
python3 -B -m unittest discover -s scripts
python3 scripts/release_changelog.py check
```

在 [更新日志](CHANGELOG.md) 的 `[Unreleased]` 下按分类记录变更。暂存后可用 `make changelog-check` 检查变更摘要。
