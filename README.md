<p align="center">
  <a href="https://github.com/whalesky-labs">
    <img src="https://avatars.githubusercontent.com/u/277389313?s=200&amp;v=4" width="128" height="128" alt="whalesky-labs">
  </a>
</p>

<h1 align="center">微信小店开放平台 Go SDK</h1>

<p align="center">
  由 <a href="https://github.com/whalesky-labs">whalesky-labs</a> 维护 · 多店铺授权、业务接口、消息回调与事件分发
</p>

<p align="center">
  <a href="https://github.com/whalesky-labs/wechatStore-sdk-golang/actions/workflows/ci.yml"><img src="https://github.com/whalesky-labs/wechatStore-sdk-golang/actions/workflows/ci.yml/badge.svg?branch=main" alt="main 分支构建与测试"></a>
  <a href="https://github.com/whalesky-labs/wechatStore-sdk-golang/releases/latest"><img src="https://img.shields.io/github/v/release/whalesky-labs/wechatStore-sdk-golang" alt="最新版本"></a>
  <a href="https://pkg.go.dev/github.com/whalesky-labs/wechatStore-sdk-golang"><img src="https://pkg.go.dev/badge/github.com/whalesky-labs/wechatStore-sdk-golang.svg" alt="Go Reference"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&amp;logoColor=white" alt="Go 1.24 及以上"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-0F766E" alt="MIT 许可证"></a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#安装">安装</a> ·
  <a href="docs/api.md">接口索引</a> ·
  <a href="docs/callbacks.md">回调索引</a> ·
  <a href="#接入指南">接入指南</a> ·
  <a href="#从-php-sdk-迁移">迁移说明</a> ·
  <a href="CHANGELOG.md">变更记录</a> ·
  <a href="#参与贡献">参与贡献</a>
</p>

`wechatStore-sdk-golang` 提供 **47 个服务分组、308 个 API 方法和 43 种回调事件**，覆盖订单、商品、库存、售后、物流和数据分析等场景。SDK 运行时仅依赖 Go 标准库。

## 快速开始

使用 **Go 1.24 或更高版本**，在仓库根目录运行 `make example`。两个示例都使用本地模拟数据，也可以单独运行。

| 示例源码 | 运行命令 | 演示内容 |
| --- | --- | --- |
| [订单查询](examples/quickstart/main.go) | `go run ./examples/quickstart` | 获取令牌并按时间范围查询订单列表 |
| [支付回调](examples/callback/main.go) | `go run ./examples/callback` | 验签、解密并解析支付事件 |

## 安装

在业务项目的 Go 模块目录中执行以下命令。要固定版本，可将 `@latest` 换成 `@v0.1.0`。

```sh
go get github.com/whalesky-labs/wechatStore-sdk-golang@latest
```

## 常用接口

| 服务 | Go 方法 | 用途 |
| --- | --- | --- |
| [订单](docs/api.md#order) | [Order.GetOrderList](services/order/get_order_list_gen.go) | 查询订单列表 |
| [商品](docs/api.md#product) | [Product.GetProduct](services/product/get_product_gen.go) | 查询商品详情 |
| [库存](docs/api.md#stock) | [Stock.GetStock](services/stock/get_stock_gen.go) | 查询商品库存 |
| [物流](docs/api.md#delivery) | [Delivery.SendDelivery](services/delivery/send_delivery_gen.go) | 订单发货 |
| [售后](docs/api.md#aftersale) | [AfterSale.GetAfterSaleOrder](services/aftersale/get_after_sale_order_gen.go) | 查询售后单详情 |
| [罗盘 V2](docs/api.md#compassv2) | [CompassV2.TransactionAnalysisV2](services/compassv2/transaction_analysis_v2_gen.go) | 查询交易分析数据 |

## 接入指南

### 店铺授权

同一应用可并发复用一个客户端。每次业务请求传入对应店铺的令牌，应用负责按店铺保存、缓存和刷新令牌。

- 商家自研使用 `client.Auth.GetStableAccessToken(ctx, false)` 或 `GetAccessToken(ctx)`，取返回值中的 `AccessToken`。
- 服务商使用第三方平台的 AppID 与密钥创建客户端。将回调收到的票据传给 `GetComponentAccessToken`，再调用 `CreatePreAuthorizationCode` 和 `BuildAuthorizationURL` 引导商家授权。
- 通过 `QueryAuthorization` 换取授权信息，保存 `AuthorizerRefreshToken`。调用 `GetAuthorizerAccessToken` 刷新后保存新的刷新令牌，并使用 `AuthorizerAccessToken` 调用业务接口。

### 查询订单详情

将以下环境变量设置为目标店铺的实际值，运行示例即可查询订单号和状态。

| 环境变量 | 说明 |
| --- | --- |
| `WECHATSTORE_APP_ID` | 应用 AppID |
| `WECHATSTORE_APP_SECRET` | 应用密钥 |
| `WECHATSTORE_ACCESS_TOKEN` | 目标店铺的访问令牌 |
| `WECHATSTORE_ORDER_ID` | 订单号 |

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	store "github.com/whalesky-labs/wechatStore-sdk-golang"
	"github.com/whalesky-labs/wechatStore-sdk-golang/services/order"
)

func main() {
	client := store.NewClient(
		os.Getenv("WECHATSTORE_APP_ID"),
		os.Getenv("WECHATSTORE_APP_SECRET"),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	token := os.Getenv("WECHATSTORE_ACCESS_TOKEN")
	result, err := client.Order.GetOrder(ctx, token, &order.GetOrderParams{
		OrderID: os.Getenv("WECHATSTORE_ORDER_ID"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if result.Order != nil {
		fmt.Println(result.Order.OrderID, result.Order.Status)
	}
}
```

### 请求参数与响应

- [接口索引](docs/api.md)中的 Go 方法链接指向对应的 `Params` 和 `Result` 定义。无业务参数时传入空参数结构体。可选标量用指针表示，例如 `store.Ptr(int64(0))` 会显式发送零值。
- 订单号等标识符用 `types.ID` 接收，保留长整数和字符串中的前导零。未定义内部结构的 JSON 字段可通过 `json.RawMessage` 自行解析。
- 上传文件时传入 `&store.File{Name: name, Reader: file}`，调用方负责关闭文件。媒体下载通过 `GetDataByMediaID` 的 `Media` 字段读取字节。单次响应体上限为 32 MiB，默认请求超时为 30 秒。
- 罗盘 V2 的 `Dimensions` 使用字符串切片，`CatID` 按从父到子的顺序传入整数切片。直播和短视频洞察文档里也有单个字符串的示例，反序列化为参数时 SDK 会将其转为单元素数组。

### 错误处理

使用 `errors.As` 区分 `ValidationError`、`TransportError`、`HTTPError`、`APIError` 和 `DecodeError`。微信业务错误可从 `APIError` 读取 `Code`、`Message`、`RequestID` 和原始响应。

### 接收回调

用 `callback.NewCrypto(token, encodingAESKey, appID)` 创建回调处理器。初次验证 URL 时通过 `VerifyURL(r.URL.Query())` 获取回显内容。收到加密推送时调用 `Open(r.URL.Query(), body)` 完成验签、解密与解析。

已验签的明文 JSON 或 XML 可直接交给 `callback.Parse`。通过 `message.Event` 获取具体事件类型，`message.Raw` 保留完整明文。可按事件名给 `callback.Dispatcher` 注册处理函数，通配符 `*` 接收所有事件。应用负责 HTTP 应答和业务幂等处理。

[查看回调事件与 Go 类型](docs/callbacks.md) · [查看支付回调示例](examples/callback/main.go)

## 从 PHP SDK 迁移

原 PHP SDK 的 292 个接口可以按官方英文名或 PHP 清单中的操作名调用。例如，`getorder` 对应 `client.Order.GetOrder`。罗盘 V1 和 V2 分别通过 `client.Compass` 和 `client.CompassV2` 调用。

使用 `Raw` 可按清单名称直接获得响应字节。名称区分大小写，令牌单独传入。

```go
data, err := client.Raw(ctx, "getorder", token, map[string]any{"order_id": orderID})
```

## 参与贡献

[维护指南](CONTRIBUTING.md)介绍了如何同步微信文档、生成代码和运行测试。各版本的更新见[变更记录](CHANGELOG.md)。

## 许可证与来源

本项目采用 [MIT 许可证](LICENSE)。接口与事件定义来自微信小店官方的[开发指南](https://developers.weixin.qq.com/doc/store/shop/dev_before/guide.html)和[消息推送文档](https://developers.weixin.qq.com/doc/store/shop/dev_before/message_push.html)。
