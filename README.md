# CPA Credential Importer

这是一个遵循 CLIProxyAPI（CPA）标准 C ABI 的 Go 动态库插件。

## 功能

- 从日志、Markdown、聊天文本、代码块、带编号的内容中提取 JSON 对象。
- 支持连续 JSON 对象和“对象数组”，数组会拆成多个凭证文件。
- 自动跳过普通文本和嵌套 JSON，保持每个顶层对象完整。
- 可将原始 JSON 保存到 CPA 的本地认证目录。
- 可选生成脱敏副本用于预览和排错。

插件不会把凭证发送到外部服务器。导入操作只通过 CPA 的本地 `host.auth.save` 回调执行。

## 构建

```powershell
go test ./...
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -ldflags "-X main.pluginVersion=0.2.0" -o cpa-credential-splitter.dll ./cmd/cpa-credential-splitter
```

将生成的动态库放进 CPA 的插件目录，并启用同名配置：

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    cpa-credential-splitter:
      enabled: true
      priority: 1
```

## 管理页面

资源地址为 `/v0/resource/plugins/cpa-credential-splitter/split`。

提交 JSON 时，`text` 可以是任意混杂文本：

```json
{
  "text": "日志前缀 [{\"type\":\"codex\",\"email\":\"a@example.com\"},{\"type\":\"codex\",\"email\":\"b@example.com\"}] 日志后缀",
  "import": true,
  "write_files": true,
  "output_dir": "C:\\temp\\cpa-preview"
}
```

参数说明：

- `text` 必填。支持对象、对象数组、连续对象和包含这些内容的任意文本。
- `import` 可选。设为 `true` 后逐条调用 CPA 的本地认证保存回调。
- `write_files` 可选。设为 `true` 后写出脱敏预览文件。
- `output_dir` 在 `write_files=true` 时必填。

响应会列出提取数量、字段摘要、成功导入的文件名和脱敏预览文件路径。

## 插件商店

本插件已按 CPA 插件商店 schema v2 的布局准备发布文件。商店发布需要公开仓库、六个平台动态库构建和插件级版本 tag。完成商店审核后，CPA 的插件商店源才会显示该插件。
