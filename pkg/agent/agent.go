// Package agent 负责单次 run 的 turn 循环、工具编排与事件驱动。
// 该层仅通过共享类型、StreamFn 与 schema 校验与模型层交互，不接触 Provider 细节。
package agent

// 本文件承载 Agent 门面：生命周期、状态归约、队列与事件订阅。
