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

## 变更记录

1. 发布后的首次提交前，运行 `make changelog-sync`，将已发布条目归档到[变更记录](CHANGELOG.md)的对应版本下。
2. 在 `[Unreleased]` 下按新增、优化、修复、变更、安全、废弃、移除分类记录本次改动，只保留有内容的分类。
3. 暂存代码和变更记录后，运行 `make changelog-check`。CI 会逐个提交检查摘要。

GitHub Release 使用标签对应提交的 `[Unreleased]` 正文。可运行 `make release-notes TAG=v0.1.0` 查看指定版本的发布说明。
