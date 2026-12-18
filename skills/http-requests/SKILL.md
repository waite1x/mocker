---
name: http-requests
description: 通过项目的 Go 接口操作 HTTP Requests / HTTP Request 客户端。用于生成和执行请求、处理鉴权、表单和文件、分析响应、生成 Postman 集合、预览和同步 OpenAPI 或 Swagger。管理模拟路由、响应和访问日志用 mockapi-api。
---

# HTTP Requests

## 必须先锁定范围

用户必须明确提供应用服务器地址 base（含协议、端口及部署子路径）和从 HTTP Requests 项目栏复制的项目 ID。缺少任一项或只给名称时先询问，禁止读取数据或发起调用。不能猜测本机地址、枚举项目、借用默认项目或 Mock Server 的 ID。

- 只处理该服务器、该 ID 的数据。核对用户提供的带项目标识快照，或在已授权浏览器中核对该应用地址和当前 HTTP Requests 项目 ID。ID 只允许字母、数字及连字符。仅访问精确前缀 `http-request:project:{projectId}:` 下的集合、环境、标签和历史。当前项目不同、无法核实来源或只有不带项目标识的导出时停止，要求用户切换并提供对应项目资料。禁止读取其他项目、回退旧全局键或跨项目合并。
- 仅允许调用指定 base 下的以下两个无状态 POST。它们不会验证或保存项目归属，须在调用前、预览后及应用前再次核实项目和数据来源。没有可信快照时不可声称已获取或更新项目。禁止借执行接口访问其他项目、项目列表或全局管理数据。
- 请求目标和文档来源必须是用户授权的该项目资源。不要从示例、响应、外部引用或重定向扩展权限。无法保证重定向留在授权范围时不要执行。输出注明服务器和项目 ID，敏感字段脱敏。

## 选择操作

- 需要发送真实 HTTP 请求时使用 `POST /api/http/execute`。请求从 Go 所在机器发出，目标地址中的 localhost 也指这台机器。
- 需要按接口文档生成或更新请求时使用 `POST /api/http/openapi/import`。该接口只计算差异和请求模板，不会执行模板或持久化集合。
- 项目、集合、环境、历史等由浏览器按本地状态管理。后端没有对应 CRUD。禁止用 Mock Server 的日志接口清理客户端历史。只有后端权限时交付可导入文件或合并后的快照，明确说明尚未写入浏览器。

下面两个 POST 都使用 `Content-Type: application/json`，直接读取返回对象，无 data 包装。示例中的 {target} 仅代表已核实的项目目标根地址，禁止按原样发送。

## 构造并执行请求

例如调用项目目标的健康检查，外层 POST 到 `{base}/api/http/execute`，内层方法为 GET。

```json
{"method":"GET","url":"{target}/health","headers":{"Accept":"application/json"},"bodyMode":"none"}
```

1. 从接口说明提取方法、路径、参数、鉴权和请求体。按用户指定的环境替换变量和路径参数，逐段编码。将启用的查询参数编码进 url，保留重复键。检查未解析占位符。使用完整 HTTP(S) 地址，禁止在 URL 用户信息段嵌入凭证。
2. headers 是字符串映射。Bearer 用 Authorization 头，Basic 对 `用户名:密码` 做标准 Base64 后加 Basic 前缀，API Key 按约定放头或查询。仅在执行时使用授权凭证，报告和示例脱敏。不要把目标鉴权放入外层 POST。
3. 生成符合字段类型、必填项、枚举及范围的虚构数据。优先用文档 example 或 default。正常、边界、缺字段等各自生成独立请求，每次只改变一个因素。用户只要求生成时不要发送。写操作超时后先核对目标状态，避免重复提交。
4. 根据下表生成内层字段。除 binary 和 form-data 外，后端直接发送 body 字符串。不要直接把集合中的 draft 或 Postman 对象传给执行接口。

| bodyMode | 生成方法 |
| --- | --- |
| none | 省略 body |
| json | JSON 序列化为字符串，headers 中设 Content-Type 为 application/json |
| xml / text | body 为原文，分别设 application/xml 或 text/plain |
| form-urlencoded | 键值逐项编码成 `name=A+B&qty=2`，设 application/x-www-form-urlencoded |
| binary | bodyBase64 为文件字节的标准 Base64，不带 data URL 前缀。bodyContentType 指定 MIME |
| form-data | 使用 formData 数组，普通值转字符串，文件传字节。后端生成 multipart 边界，省略 Content-Type |

以下是两个独立的执行载荷，目标路由需已存在。第二个示例上传内容为 hello 的文本文件。

```json
{"method":"POST","url":"{target}/orders","headers":{"Content-Type":"application/json"},"bodyMode":"json","body":"{\"sku\":\"A001\",\"qty\":2}"}
```

```json
{
  "method":"POST","url":"{target}/upload","bodyMode":"form-data",
  "formData":[
    {"key":"title","value":"样本","isFile":false},
    {"key":"attachment","isFile":true,"fileName":"sample.txt","fileContentType":"text/plain","fileBase64":"aGVsbG8="}
  ]
}
```

### 判断结果

- 外层 200 表示收到目标响应，检查内层 status、statusText、finalUrl、headers、durationMs、size、truncated、body。默认跟随重定向。健康检查示例预期内层 200 且解析 body 后 status 为 ok。按目标约定核对状态码和业务字段，记录差异。
- body 为字符串，不能保证无损返回二进制。超过 20 MiB 会截断，size 是保留的字节数。截断时不要把解析失败断言为目标返回无效 JSON。
- 外层失败读取 error。403 要检查调用方是否通过回环地址连接 Go，若有 Origin，其 Host 需与请求 Host 一致。413 检查发送体 10 MiB 上限，multipart 包含边界开销。422 检查方法、地址、头和 Base64。502 检查网络、TLS、读取错误或 45 秒超时。

## 按 OpenAPI 同步

1. 在调用端获取用户指定的 JSON 或 YAML，解析为对象并解析所需外部引用，只读取授权来源。项目已有 `frontend/src/lib/openapi-import.ts`。支持 OpenAPI 3.x、Swagger 2.0，需 paths 对象。sourceUrl 用作来源信息，单发 URL 无法导入。外层请求最多 64 MiB。
2. 新建时可用以下空快照预览。更新时必须取得当前集合完整快照，保留原 ID 和基线。只有 Postman 导出文件时不能准确恢复原始同步状态，应生成独立集合或在应用内完成同步。

```json
{
  "preview":true,
  "sourceUrl":"{target}/openapi.json",
  "document":{
    "openapi":"3.0.3","info":{"title":"Orders","version":"1.0"},
    "servers":[{"url":"{target}"}],
    "paths":{"/orders":{"get":{"summary":"订单列表","tags":["订单"],
      "parameters":[{"in":"query","name":"page","schema":{"type":"integer","default":1}}],
      "responses":{"200":{"description":"OK"}}}}}
  },
  "folderId":"demo",
  "folders":[{"id":"demo","name":"演示","order":0,"linked":false}],
  "requests":[],
  "managedFolderIds":[]
}
```

3. folderId 用选中目录 ID，根目录用空字符串。folders 传全部目录的 id、name、parentId、order、linked。linked 表示有独立 openApiSource。传入目标来源上次的 managedFolderIds。requests 传选中目录及子树的已保存请求，跳过另有来源的下级目录及其子树。每项需唯一非空 id，保留 folderId、order、method、url、params、headers、body、openApiIdentity、openApiBaseline 等原有字段。剔除 authValue、authPassword、apiKeyValue，检查其他字段中的密钥。
4. POST 到 `{base}/api/http/openapi/import`。先用 preview=true，查看 changes.added、updated、removed 名单以及 removedIds、removedFolderIds。预览中的 requests 和 folders 为 null。示例替换目标地址后预期新增一条，total 为 1。后端依次尝试同步标识、方法与去查询串的 URL、无同步标识且唯一的方法与路径。按首个 tag 和 x-tagGroups 建目录，保留匹配 ID 和兼容的手填值，忽略不兼容值。
5. **未匹配的手工请求也会列入删除，空 paths 可能清空整个范围。** 核对删除范围与用户授权，发现意外删除时保留快照并停在预览。确认快照未变，再对相同输入改用 preview=false。以正式结果为准，新建 ID 可能与预览不同。
6. 参照 `frontend/src/components/http-request-page.tsx` 的 applyImportResult。按 removedIds 和 removedFolderIds 移除指定项，按 id 替换或追加 requests，追加 folders，保留范围外数据。仅鉴权方式相同时恢复本地密钥，API Key 还需名称与位置相同。将来源 URL、同步时间、managedFolderIds 更新到目标目录或根集合的 openApiSource。保留返回的基线供下次同步。
7. 报告 added、updated、removed、total（同步范围内的请求数），列出删除项及保存状态。复用合并后的快照再预览，未改变文档时检查三项变更计数是否归零。

## 交付可导入集合

需要让用户在 HTTP Requests 中汇入新集合时，生成 UTF-8 的 `*.postman_collection.json`。将模板按 folderId 和 parentId 还原成嵌套 item，按 order 排列。请求头转成 header 数组。URL 可用字符串或带 raw、query 的对象，避免重复拼查询串。JSON 请求体用 body.mode=raw 和字符串 raw，表单用 formdata 或 urlencoded。文件路径不能替代实际字节，发送前重新选择文件。

```json
{
  "info":{"name":"本地检查","schema":"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
  "item":[{"name":"服务","item":[
    {"name":"健康检查","request":{"method":"GET","url":"{target}/health","header":[{"key":"Accept","value":"application/json"}]}}
  ]}]
}
```

此文件供集合导入功能使用。它会建立新集合，不能当成保留原 ID、同步来源和基线的备份。
