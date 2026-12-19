---
name: mockapi-api
description: 通过 Go 管理接口操作 HTTP Server / Mock API。用于生成模拟数据、管理目录和路由、条件响应、优先级、导入导出、查日志与验证匹配。主动发请求和同步 OpenAPI 集合使用 http-requests。
---

# HTTP Server

## 必须先锁定范围

用户必须明确提供服务器地址 base（含协议、端口和部署子路径）及从 Mock Server 侧栏复制的项目 ID。任一缺失、含糊或只有名称，先向用户索取，禁止发起任何调用。禁止猜测本机地址、读取默认项目、列举项目或通过尝试其他 ID 定位项目。HTTP Requests 的项目 ID 不能代用。

将 ID 校验为单个项目 ID（仅允许数字、英文字母和连字符；新项目 ID 为 62 进制短 ID），固定 `{P} = {base}/api/projects/{projectId}`。先 GET {P}，确认 HTTP 200、data.id 与用户输入完全相同，读取 mockPrefix。失败立即停止。禁止使用全局管理接口、创建项目、直接访问 SQLite 或操作其他项目，包括只读查询、导出、日志和运行时验证。禁止跟随重定向、接受路径穿越或从导入文件、响应内容切换服务器和项目。

下文和参考中的 {P} 均为上述完整地址。只使用在该项目查到的资源 ID。每次写入和重试前核对完整 URL 与项目边界。使用 Content-Type: application/json。验证时只访问 `{base}{mockPrefix}/{projectId}/…`，最终报告地址、项目 ID 和变更。

## 生成一组可验证的模拟数据

1. 先完成范围校验。仅在用户要求修改当前项目名称时 PUT {P}，发送 `{"name":"新名称"}`。
2. 读取 `GET {P}/tree` 的 `data.folders` 和 `data.endpoints`。按方法和规范化路径检查重复项，也检查可能先匹配的 ANY、通配路由。目录只用于分类，不能隔离同名路由。
3. 从用户的接口说明提取方法、路径、响应结构和异常情形。把路径参数 `{id}` 转成 `:id`，把查询参数放入条件。使用确定的虚构数据，保持 ID、字段类型及关联关系一致。响应体为静态字符串，不假设会插值。
4. 对全新路由，向 `POST {P}/endpoints/import` 发送下面的 JSON。可复制 variants 中的对象增加场景，具体条件排在无条件兜底之前。只创建 endpoint 不会自动生成响应。

```json
{
  "endpoints": [{
    "folderPath": ["演示", "订单"],
    "name": "查询订单", "method": "GET", "path": "/demo/orders/:id",
    "description": "通过 scenario 选择场景", "enabled": true,
    "variants": [
      {
        "name": "订单不存在", "enabled": true,
        "query": [{"key":"scenario","operator":"equals","value":"missing"}],
        "headers": [], "bodyFormat": "json", "body": [],
        "status": 404, "responseType": "json",
        "responseBody": "{\"code\":\"ORDER_NOT_FOUND\"}", "responseHeaders": {}
      },
      {
        "name": "正常订单", "enabled": true, "query": [], "headers": [],
        "bodyFormat": "json", "body": [], "status": 200, "responseType": "json",
        "responseBody": "{\"id\":\"A001\",\"amount\":1250}", "responseHeaders": {}
      }
    ]
  }]
}
```

5. 检查 201 和 `imported`，重读树获取真实 ID。用 GET 调用 `{base}{mockPrefix}/{projectId}/demo/orders/A001` 应返回 200，加 `?scenario=missing` 应返回 404 且包含上述业务码。通过 `GET {P}/requests?search=A001` 核对 matchedRuleName，区分预设 404 和未匹配。向用户报告变更、可调用地址和实际验证结果。
6. 已有路由先读详情，逐个获取要改的完整 variant。保留未改字段及 folderId，按下方参考中的输入字段 PUT。只切换启用状态用 PATCH。新增条件后检查是否需要 reorder。遇到超时先重读再决定是否重试。批量修改前导出并另存树结构，删除限于用户指定范围。

## Data behavior to preserve

- Endpoint paths begin with `/`; duplicate method/path pairs are rejected. A method can be `ANY` or a supported HTTP method.
- An endpoint must be enabled and a response variant enabled to serve a mock. Within an endpoint, the first enabled matching variant wins; endpoints are considered in creation order.
- Conditions in each query/header/body group are ANDed. Empty groups impose no condition. Body paths support JSON selectors such as `$.user.id` and XML selectors such as `order.item[0].@_sku`.
- Use the project's API for mutations. Deletion and log clearing are destructive; confirm the requested scope from the user's instruction before issuing them.

## Reference

Read [references/api-reference.md](references/api-reference.md) for the complete endpoint catalog, request schemas, matching rules, import/export shape, and examples.
