# 微信小店 Go SDK

由 whalesky-labs 维护，适用于 Go 1.24 及以上版本，运行时仅使用 Go 标准库。

[接口索引](docs/api.md) · [回调索引](docs/callbacks.md) · [订单示例](examples/quickstart/main.go) · [回调示例](examples/callback/main.go) · [更新日志](CHANGELOG.md) · [维护指南](CONTRIBUTING.md)

SDK 提供 47 个服务分组、308 个 API 和 43 种回调事件。原 PHP 版的 292 个接口可按官方英文名或 PHP 清单中的操作名查找。罗盘 V1 和 V2 分别通过 `client.Compass` 和 `client.CompassV2` 调用。

## 快速开始

在仓库根目录运行 `make example`，使用本地模拟服务体验获取令牌、查询订单和解密支付回调。接入业务项目时，安装模块后使用 `wechatstore` 包。

```sh
go get github.com/whalesky-labs/wechatStore-sdk-golang
```

以下示例读取店铺令牌与订单号，并查询订单详情。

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
    client := store.NewClient(os.Getenv("WECHATSTORE_APP_ID"), os.Getenv("WECHATSTORE_APP_SECRET"))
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

## 多店铺与授权

同一应用可并发复用一个客户端。每次业务请求传入对应店铺的令牌，应用负责按店铺保存、缓存和刷新令牌。

- 商家自研使用 `client.Auth.GetStableAccessToken(ctx, false)` 或 `GetAccessToken(ctx)`，取返回值中的 `AccessToken`。
- 服务商使用第三方平台的 AppID 与密钥创建客户端。将回调收到的票据传给 `GetComponentAccessToken`，再调用 `CreatePreAuthorizationCode` 和 `BuildAuthorizationURL` 引导商家授权。
- 通过 `QueryAuthorization` 换取授权信息，保存 `AuthorizerRefreshToken`。调用 `GetAuthorizerAccessToken` 刷新后保存新的刷新令牌，并使用 `AuthorizerAccessToken` 调用业务接口。

## 参数和返回值

- 接口索引中的 Go 方法链接指向对应的 `Params` 和 `Result` 定义。无业务参数时传入空参数结构体。可选标量用指针表示，例如 `store.Ptr(int64(0))` 会显式发送零值。
- 订单号等标识符用 `types.ID` 接收，保留长整数和字符串中的前导零。未定义内部结构的 JSON 字段可通过 `json.RawMessage` 自行解析。
- 上传文件时传入 `&store.File{Name: name, Reader: file}`，调用方负责关闭文件。媒体下载通过 `GetDataByMediaID` 的 `Media` 字段读取字节。单次响应体上限为 32 MiB，默认请求超时为 30 秒。
- 罗盘 V2 的 `Dimensions` 使用字符串切片，`CatID` 按从父到子的顺序传入整数切片。直播和短视频洞察文档里也有单个字符串的示例，反序列化为参数时 SDK 会将其转为单元素数组。
- 使用 `errors.As` 区分 `ValidationError`、`TransportError`、`HTTPError`、`APIError` 和 `DecodeError`。微信业务错误可从 `APIError` 读取 `Code`、`Message`、`RequestID` 和原始响应。

使用 `Raw` 可按清单名称直接获得响应字节。名称区分大小写，令牌单独传入。

```go
data, err := client.Raw(ctx, "getorder", token, map[string]any{"order_id": orderID})
```

## 回调

用 `callback.NewCrypto(token, encodingAESKey, appID)` 创建回调处理器。初次验证 URL 时通过 `VerifyURL(r.URL.Query())` 获取回显内容。收到加密推送时调用 `Open(r.URL.Query(), body)` 完成验签、解密与解析。

已验签的明文 JSON 或 XML 可直接交给 `callback.Parse`。通过 `message.Event` 获取具体事件类型，`message.Raw` 保留完整明文。可按事件名给 `callback.Dispatcher` 注册处理函数，通配符 `*` 接收所有事件。应用负责 HTTP 应答和业务幂等处理。
