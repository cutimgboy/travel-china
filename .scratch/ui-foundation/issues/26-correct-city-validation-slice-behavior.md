# 修正城市验证切片行为

Status: resolved

Type: bugfix

Blocked by: 07

## 目标

修复 Task 7 review 确认的四个 Important 行为/质量缺口，同时保留 Web Server Component、Admin 最小 client seam、共享 UI 根入口和批准图片字节不变。

## 范围

- Error Retry 必须以 Server-safe GET action 返回有效城市列表路由。
- Empty CTA 必须指向已实现的路由。
- 未注入 `onSubmit` 的 Admin 默认组合必须本地更新编辑行，并以明确本地验证文案说明不发生远程持久化。
- Web 城市图片必须改为有明确尺寸、sizes 与 loading 策略的 `next/image`；批准 JPG 字节不变。
- 为每项缺口先写真实行为 RED，再实现最小修复和映射门禁。

## 非范围

- 不修改 `packages/ui`、API、认证、持久化、发布状态机、真实城市管理或 Task 7 已关闭 trace/result。
- 不处理 Task 7 review 的两个 Minor finding。

## 验收

- Retry、empty CTA、默认 Admin Save 和 Next Image 行为均有实际交互/DOM regression test。
- Web 仍是 Server Component；Admin 仍只在互动 screen/form 声明 client。
- 两端 focused tests、typecheck/build、boundary check、资产 SHA、corrective trace validation 与 diff check 通过。

## Comments

- 2026-08-11：根据 `.superpowers/sdd/2026-08-09-ui-component-library/task-7-review.md` 的四项 Important findings 创建独立 corrective task；Task 7 trace 保持不可变。

## Answer

- Retry 改为 server-safe GET form，empty CTA 改为根路由，城市图片改为保持原 JPG 字节的 `next/image` 响应式优化输出。
- 默认 Admin Save 现在仅本地更新显示行，并明确提示“未保存到服务端”；focused tests、双应用 typecheck/build、boundary、SHA、trace/Git validation 均通过。
