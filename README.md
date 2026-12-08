# MAgent

可嵌入的 Go Agent Runtime。它将一次用户请求转化为模型调用、工具执行和可恢复的会话记录，并将不同模型 Provider 的协议差异收口在统一抽象层之后。

## 架构分层

依赖方向严格单向：`runtime → session → agent → ai`，`schema` 为零兄弟依赖的基础包：

```text
pkg/
├── runtime/    # 可选组装层：Profile 加载、ToolRegistry、SkillRegistry
├── session/    # 会话层：持久化（Store/JSONL）、转录、压缩、扩展、审批
├── agent/      # Agent 层：turn 循环、工具编排、事件流
├── ai/         # 模型层：共享类型、模型注册表、Provider 协议翻译、认证、流归并
└── schema/     # 基础层：JSON Schema 编译、校验与流式参数解析
```

- `pkg/session` 可直接引用 `pkg/ai` 的共享数据类型（如 `Message`、`Tool`、`Model`、`ImageContent`），但不允许绕过 `pkg/agent` 驱动循环。
- `pkg/agent` 不接触 Provider 名称、认证与 HTTP/SSE 细节，仅通过 `StreamFn` 与 `pkg/ai` 交互。

## 常用命令

```bash
make fmt       # 格式化代码
make vet       # 静态检查
make test      # 运行全部测试（含 -race 与架构依赖边界检查）
make check     # 运行 fmt-check + vet + test
```
