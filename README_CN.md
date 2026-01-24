# Claude Agent SDK for Go

Claude Agent 的 Go SDK。这是官方 [Python Claude Agent SDK](https://github.com/anthropics/claude-agent-sdk-python) 的 Go 移植版本。

## 安装

```bash
go get github.com/yhy0/claude-agent-sdk-go
```

**前置要求：**

- Go 1.21+
- 安装 Claude Code CLI：`npm install -g @anthropic-ai/claude-code`

**认证配置：**

设置 Anthropic API 密钥环境变量：

```bash
export ANTHROPIC_API_KEY="your-api-key-here"
```

或通过 Claude CLI 登录：

```bash
claude /login
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"

    claude "github.com/yhy0/claude-agent-sdk-go"
)

func main() {
    ctx := context.Background()

    msgs, errs := claude.Query(ctx, "2 + 2 等于多少？")

    for msg := range msgs {
        fmt.Println(msg)
    }

    if err := <-errs; err != nil {
        fmt.Printf("错误: %v\n", err)
    }
}
```

## 基本用法：Query()

`Query()` 是用于查询 Claude Code 的函数，返回消息和错误的 channel。

```go
import claude "github.com/yhy0/claude-agent-sdk-go"

// 简单查询
msgs, errs := claude.Query(ctx, "你好 Claude")

for msg := range msgs {
    switch m := msg.(type) {
    case *claude.AssistantMessage:
        for _, block := range m.Content {
            if text, ok := block.(*claude.TextBlock); ok {
                fmt.Println(text.Text)
            }
        }
    case *claude.ResultMessage:
        if m.TotalCostUSD != nil {
            fmt.Printf("费用: $%.6f\n", *m.TotalCostUSD)
        }
    }
}

// 带配置选项
msgs, errs := claude.Query(ctx, "讲个笑话",
    claude.WithSystemPrompt("你是一个有帮助的助手"),
    claude.WithMaxTurns(1),
)
```

### 使用工具

```go
msgs, errs := claude.Query(ctx, "创建一个 hello.go 文件",
    claude.WithAllowedTools("Read", "Write", "Bash"),
    claude.WithPermissionMode(claude.PermissionModeAcceptEdits),
)
```

### 工作目录

```go
msgs, errs := claude.Query(ctx, "列出文件",
    claude.WithWorkingDir("/path/to/project"),
)
```

## ClaudeSDKClient

`ClaudeSDKClient` 支持与 Claude Code 进行双向交互式对话。

与 `Query()` 不同，`ClaudeSDKClient` 还支持**自定义工具**和**钩子（Hooks）**，两者都可以定义为 Go 函数。

```go
client := claude.NewClaudeSDKClient(
    claude.WithSystemPrompt("你是一个有帮助的助手"),
    claude.WithMaxTurns(10),
)

if err := client.Connect(ctx); err != nil {
    log.Fatal(err)
}
defer client.Disconnect()

// 发送查询
client.Query(ctx, "你好！")

// 接收消息
for msg := range client.ReceiveMessages() {
    switch m := msg.(type) {
    case *claude.AssistantMessage:
        // 处理响应
    case *claude.ResultMessage:
        // 查询完成
    }
}
```

### 自定义工具（进程内 SDK MCP 服务器）

**自定义工具**是你可以提供给 Claude 的 Go 函数，供 Claude 按需调用。

自定义工具作为进程内 MCP 服务器实现，直接在你的 Go 应用程序中运行。

**重要：** SDK MCP 服务器需要使用 `ClaudeSDKClient`（流式模式），因为工具发现是通过双向控制协议进行的。CLI 通过控制协议发送 `tools/list` 请求，SDK 响应可用的工具列表。

```go
// 定义工具
addTool := claude.NewTool(
    "add",
    "将两个数字相加",
    map[string]any{
        "type": "object",
        "properties": map[string]any{
            "a": map[string]any{"type": "number"},
            "b": map[string]any{"type": "number"},
        },
        "required": []string{"a", "b"},
    },
    func(args map[string]any) (*claude.ToolResult, error) {
        a := args["a"].(float64)
        b := args["b"].(float64)
        return claude.TextResult(fmt.Sprintf("%v", a+b)), nil
    },
)

// 创建 SDK MCP 服务器
server := claude.NewMCPServer("calculator",
    claude.WithMCPTools(addTool),
)

// 使用 ClaudeSDKClient（SDK MCP 服务器需要流式模式）
client := claude.NewClaudeSDKClient(
    claude.WithMCPServers(map[string]claude.MCPServerConfig{
        "calculator": server.ToConfig(),
    }),
    // 允许计算器工具（格式：mcp__<服务器名>__<工具名>）
    claude.WithAllowedTools("mcp__calculator__add"),
)

client.Connect(ctx)
defer client.Disconnect()

client.Query(ctx, "2 + 3 等于多少？")
for msg := range client.ReceiveMessages() {
    // 处理消息
}
```

#### 相比外部 MCP 服务器的优势

- **无需子进程管理** - 在应用程序同一进程中运行
- **更好的性能** - 无工具调用的 IPC 开销
- **更简单的部署** - 单个二进制文件而非多个进程
- **更容易调试** - 所有代码在同一进程中运行
- **类型安全** - 直接的 Go 函数调用

#### 混合服务器支持

你可以同时使用 SDK 和外部 MCP 服务器。注意：外部 MCP 服务器（stdio/sse/http）可以使用 `Query()`，因为 CLI 直接与子进程通信来发现工具；而 SDK MCP 服务器需要使用 `ClaudeSDKClient`：

```go
// 外部 MCP 服务器可以使用 Query()（非流式模式）
msgs, errs := claude.Query(ctx, "你好",
    claude.WithMCPServers(map[string]claude.MCPServerConfig{
        "external": claude.MCPStdioServerConfig{
            Command: "npx",
            Args:    []string{"-y", "@upstash/context7-mcp"},
        },
    }),
    claude.WithAllowedTools("mcp__external__query-docs"),
)

// SDK MCP 服务器需要 ClaudeSDKClient（流式模式）
client := claude.NewClaudeSDKClient(
    claude.WithMCPServers(map[string]claude.MCPServerConfig{
        "internal": server.ToConfig(),  // 进程内 SDK 服务器
        "external": claude.MCPStdioServerConfig{  // 外部子进程
            Command: "external-server",
        },
    }),
    claude.WithAllowedTools(
        "mcp__internal__add",
        "mcp__external__some-tool",
    ),
)
```

### 钩子（Hooks）

**钩子**是 Claude Code 应用程序在 Claude 代理循环的特定点调用的 Go 函数。钩子可以为 Claude 提供确定性处理和自动反馈。

```go
hooks := &claude.Hooks{
    PreToolUse: []claude.PreToolUseHookMatcher{
        {
            Matcher: "Bash",
            Handler: func(input claude.PreToolUseInput, toolUseID string) (*claude.HookOutput, error) {
                command := input.ToolInput["command"].(string)

                // 阻止危险命令
                if strings.Contains(command, "rm -rf") {
                    return claude.DenyTool("危险命令已被阻止"), nil
                }

                return claude.AllowHook(), nil
            },
        },
    },
    PostToolUse: []claude.PostToolUseHookMatcher{
        {
            Matcher: "*",  // 匹配所有工具
            Handler: func(input claude.PostToolUseInput, toolUseID string) (*claude.HookOutput, error) {
                fmt.Printf("工具 %s 已完成\n", input.ToolName)
                return claude.AllowHook(), nil
            },
        },
    },
}

msgs, errs := claude.Query(ctx, "运行 ls 命令",
    claude.WithHooks(hooks),
    claude.WithAllowedTools("Bash"),
)
```

### 权限回调

自定义工具使用的权限处理：

```go
canUseTool := func(ctx context.Context, toolName string, input map[string]any, permCtx claude.ToolPermissionContext) (claude.PermissionResult, error) {
    if toolName == "Bash" {
        cmd := input["command"].(string)
        if strings.HasPrefix(cmd, "sudo") {
            return claude.PermissionResultDeny{
                Message: "不允许使用 sudo 命令",
            }, nil
        }
    }
    return claude.PermissionResultAllow{}, nil
}

msgs, errs := claude.Query(ctx, "运行一个命令",
    claude.WithCanUseTool(canUseTool),
)
```

### 会话历史

访问会话记录和元数据：

```go
client := claude.NewClaudeSDKClient()
client.Connect(ctx)

// 获取当前会话的 transcript 路径
transcriptPath := client.TranscriptPath()
// 返回: ~/.claude/projects/{encoded_cwd}/{session_id}.jsonl

// 获取所有会话及其元数据和子代理
sessions, err := client.GetSessionsIndex()
if err != nil {
    log.Fatal(err)
}

for _, session := range sessions {
    fmt.Printf("会话: %s\n", session["sessionId"])
    fmt.Printf("摘要: %s\n", session["summary"])
    fmt.Printf("消息数: %d\n", session["messageCount"])

    // 访问子代理
    subagents := session["subagents"].([]interface{})
    for _, sa := range subagents {
        agent := sa.(map[string]interface{})
        fmt.Printf("  子代理: %s\n", agent["agentId"])
    }
}
```

#### 会话存储

会话存储在 `~/.claude/projects/{encoded_cwd}/` 目录下：

- **sessions-index.json** - 所有会话的索引及元数据
- **{session_id}.jsonl** - 单个会话的记录（JSONL 格式）
- **{session_id}/subagents/agent-*.jsonl** - 子代理的记录

`encoded_cwd` 是通过将工作目录路径中的 "/" 替换为 "-" 得到的。

#### 会话条目结构

每个会话包含以下字段：

```go
{
    "sessionId":    string,           // 唯一的会话标识符
    "fullPath":     string,           // Transcript 文件路径
    "firstPrompt":  string,           // 会话中的第一个用户提示
    "summary":      string,           // AI 生成的会话摘要
    "messageCount": int,              // 消息数量
    "created":      string,           // ISO 8601 创建时间戳
    "modified":     string,           // ISO 8601 修改时间戳
    "subagents": [
        {
            "agentId":  string,       // 子代理标识符
            "fullPath": string        // 子代理 transcript 路径
        }
    ]
}
```

#### 工作目录与会话路径

会话路径根据工作目录自动计算：

- **如果指定了工作目录**（使用 `WithWorkingDir(dir)`）：
  - CLI 在该目录运行
  - 会话存储在 `~/.claude/projects/{encoded_dir}/`

- **如果没有指定工作目录**：
  - CLI 在当前目录运行
  - 会话存储在 `~/.claude/projects/{encoded_current_dir}/`

示例：

```go
// 会话存储在 ~/.claude/projects/-Users-yhy-Documents-project/
client := claude.NewClaudeSDKClient(
    claude.WithWorkingDir("/Users/yhy/Documents/project"),
)
client.Connect(ctx)

path := client.TranscriptPath()
// 返回: ~/.claude/projects/-Users-yhy-Documents-project/{session_id}.jsonl
```

## 类型


查看源文件获取完整的类型定义：

- `ClaudeSDKClient` - 用于对话的交互式客户端
- `AssistantMessage`、`UserMessage`、`SystemMessage`、`ResultMessage` - 消息类型
- `TextBlock`、`ThinkingBlock`、`ToolUseBlock`、`ToolResultBlock` - 内容块

## 错误处理

```go
import (
    "errors"
    claude "github.com/yhy0/claude-agent-sdk-go"
)

msgs, errs := claude.Query(ctx, "你好")

for msg := range msgs {
    // 处理消息
}

if err := <-errs; err != nil {
    if errors.Is(err, claude.ErrCLINotFound) {
        fmt.Println("请安装 Claude Code CLI")
    } else if errors.Is(err, claude.ErrConnection) {
        fmt.Println("连接失败")
    } else if errors.Is(err, claude.ErrProcess) {
        fmt.Println("进程错误")
    } else {
        fmt.Printf("错误: %v\n", err)
    }
}
```

可用的错误类型：
- `ErrCLINotFound` - Claude Code CLI 未安装
- `ErrConnection` - 连接问题
- `ErrProcess` - 进程失败
- `ErrJSONDecode` - JSON 解析问题
- `ErrMessageParse` - 消息解析失败
- `ErrNotConnected` - 客户端未连接
- `ErrTimeout` - 操作超时

## 配置选项

| 选项 | 描述 |
|------|------|
| `WithModel(model)` | 设置使用的 Claude 模型 |
| `WithMaxTurns(n)` | 限制对话轮数 |
| `WithMaxBudgetUSD(budget)` | 设置最大费用预算 |
| `WithSystemPrompt(prompt)` | 设置自定义系统提示 |
| `WithAllowedTools(tools...)` | 指定允许的工具 |
| `WithDisallowedTools(tools...)` | 指定禁止的工具 |
| `WithPermissionMode(mode)` | 设置权限模式 |
| `WithWorkingDir(dir)` | 设置工作目录 |
| `WithCLIPath(path)` | 自定义 CLI 路径 |
| `WithEnv(env)` | 环境变量 |
| `WithMCPServers(servers)` | 配置 MCP 服务器 |
| `WithHooks(hooks)` | 添加钩子回调 |
| `WithCanUseTool(fn)` | 权限回调 |
| `WithLogger(logger)` | 自定义 slog 日志器 |
| `WithContinueConversation(bool)` | 继续上一个会话 |
| `WithResume(sessionID)` | 恢复特定会话 |

## 示例

查看 [examples](examples/) 目录获取完整的工作示例：

- [quickstart](examples/quickstart/) - 简单的一次性查询
- [streaming](examples/streaming/) - 交互式客户端
- [hooks](examples/hooks/) - 使用钩子拦截工具使用
- [permissions](examples/permissions/) - 自定义权限处理
- [mcp_calculator](examples/mcp_calculator/) - 带自定义工具的 MCP 服务器

## 项目结构

```
claude-agent-sdk-go/
├── sdk.go              # 包文档
├── types.go            # 消息和内容块类型
├── options.go          # 函数式选项（30+ 选项）
├── query.go            # Query 函数
├── client.go           # ClaudeSDKClient
├── errors.go           # 错误类型
├── hooks.go            # 钩子系统
├── mcp.go              # MCP 服务器支持
├── permissions.go      # 权限系统
├── internal/
│   ├── protocol/       # 控制协议处理
│   └── transport/      # CLI 子进程传输
└── examples/           # 示例应用
```

## 许可证

本项目采用 MIT 许可证 - 详见 LICENSE 文件。

## 致谢

这是 Anthropic 官方 [Python Claude Agent SDK](https://github.com/anthropics/claude-agent-sdk-python) 的非官方 Go 移植版本。
