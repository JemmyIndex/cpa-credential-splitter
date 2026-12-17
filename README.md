# CPA Credential Splitter

这是一个遵循 CLIProxyAPI（CPA）标准 C ABI 的 Go 动态库插件。

## 做什么

- 识别 `第1张`、`第2张` 这类分段标记。
- 校验每一段是否包含 JSON 对象。
- 输出按编号排序的脱敏摘要。
- 可选地把脱敏 JSON 写入本地目录。
- 默认不写磁盘，不调用 `host.auth.save`，不访问网络，也不上传凭证。

插件会替换 `access_token`、`refresh_token`、`id_token`、`api_key`、`authorization`、`cookie`、`password` 等敏感字段。JWT、Bearer token 和 `rt.` 形式的值也会被替换。

## 构建

```powershell
go test ./...
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -o cpa-credential-splitter.dll ./cmd/cpa-credential-splitter
```

将生成的 DLL 放进 CPA 的插件目录，并把文件基名作为插件 ID。配置示例：

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    cpa-credential-splitter:
      enabled: true
      priority: 1
```

## 使用

资源地址为 `/v0/resource/plugins/cpa-credential-splitter/split`。

提交 JSON：

```json
{
  "text": "第1张\n{\"type\":\"codex\",\"access_token\":\"placeholder\"}",
  "write_files": true,
  "output_dir": "C:\\temp\\cpa-redacted"
}
```

响应只包含字段摘要和脱敏文件路径。插件刻意不提供认证上传功能，避免把 live access token 或 refresh token 写入 CPA 或 GitHub。

## 安全提醒

你之前粘贴的内容包含真实 OAuth 凭证。请立即在对应服务中撤销并重新登录，且不要把原始文本加入 Git、日志、Issue 或 Pull Request。
