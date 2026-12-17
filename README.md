# CPA Credential Importer

## 中文

从日志、Markdown、代码块、聊天文本和其他混杂内容中提取 JSON 凭证对象或对象数组，并可将结果导入 CPA 的本地认证目录。

### 功能

- 提取 JSON 对象和对象数组
- 支持连续 JSON、代码块、编号文本和前后缀内容
- 自动忽略普通文本与嵌套对象
- 使用 `import=true` 导入 CPA 本地认证目录
- 使用 `write_files=true` 生成脱敏预览文件

### 构建

```powershell
go test ./...
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -ldflags "-X main.pluginVersion=0.2.0" -o cpa-credential-splitter.dll ./cmd/cpa-credential-splitter
```

将生成的动态库放进 CPA 插件目录：

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    cpa-credential-splitter:
      enabled: true
      priority: 1
```

### 管理资源

资源地址为 `/v0/resource/plugins/cpa-credential-splitter/split`。

请求示例：

```json
{
  "text": "日志前缀 [{\"type\":\"codex\"},{\"type\":\"codex\"}] 日志后缀",
  "import": true,
  "write_files": true,
  "output_dir": "C:\\temp\\cpa-preview"
}
```

参数说明：

- `text` 必填，可以是包含 JSON 的任意文本
- `import` 可选，设为 `true` 后调用 CPA 本地认证保存回调
- `write_files` 可选，设为 `true` 后写出脱敏预览文件
- `output_dir` 在 `write_files=true` 时必填

插件不会访问外部上传接口。导入只通过 CPA 本地 `host.auth.save` 回调执行。

## English

Extracts JSON credential objects or arrays of objects from logs, Markdown, code blocks, chat text, and other mixed content. Extracted records can be imported into CPA's local auth directory.

### Features

- Extracts JSON objects and arrays of objects
- Supports concatenated JSON, code blocks, numbered text, and surrounding content
- Ignores ordinary text and nested objects
- Imports into CPA local auth storage with `import=true`
- Writes redacted preview files with `write_files=true`

### Build

```powershell
go test ./...
$env:CGO_ENABLED = "1"
go build -buildmode=c-shared -ldflags "-X main.pluginVersion=0.2.0" -o cpa-credential-splitter.dll ./cmd/cpa-credential-splitter
```

Place the generated dynamic library in the CPA plugin directory:

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    cpa-credential-splitter:
      enabled: true
      priority: 1
```

### Management resource

The resource path is `/v0/resource/plugins/cpa-credential-splitter/split`.

Example request:

```json
{
  "text": "log prefix [{\"type\":\"codex\"},{\"type\":\"codex\"}] log suffix",
  "import": true,
  "write_files": true,
  "output_dir": "C:\\temp\\cpa-preview"
}
```

Parameters:

- `text` is required and may contain JSON inside arbitrary text
- `import` is optional and calls CPA's local auth save callback when `true`
- `write_files` is optional and writes redacted preview files when `true`
- `output_dir` is required when `write_files=true`

The plugin does not use external upload endpoints. Imports use CPA's local `host.auth.save` callback.
