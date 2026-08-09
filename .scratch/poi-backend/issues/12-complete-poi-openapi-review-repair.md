# 完成 POI OpenAPI 审查遗留修复

Status: resolved

Type: bugfix

Blocked by: 11

## 目标

完成上一轮 POI OpenAPI 审查遗留的两个 Important 问题：generated router 对不支持 HTTP 方法必须保持 405 的共享错误语义，`PoiDictionaryPage` 必须是可满足的 closed schema；并补齐 Task 2 修复报告的可审计 RED/GREEN 证据。

## 范围

- 为 public generated router 增加不支持 method 的 RED/GREEN 回归，响应必须是 `middleware.MethodNotAllowed` 的标准 `ErrorResponse`。
- 将 Admin `PoiDictionaryPage` 扁平化为单个 closed object，并为代表性 dictionary page instance 增加 schema validation coverage。
- 在既有 Task 2 report 追加本轮的精确测试函数/文件、RED 与 GREEN 命令、输出/退出结果和 commits。

不改变开放时间 regex Minor finding，不引入身份、Session、业务 Handler、数据库或额外契约字段。

## 验收

- `POST /api/v1/pois` 返回 HTTP 405、`method_not_allowed` 和 `errors.methodNotAllowed`，仍经共享 ErrorWriter。
- 代表性 `PoiDictionaryPage` instance 满足其 closed OpenAPI schema；生成产物无 drift。
- 报告明确记录本轮 RED/GREEN 命令、测试函数、输出结果和 implementation/trace-close commits。

## Comments

- 2026-08-10：Task 11 已关闭且不可修改；本票据只记录其审查遗留修复。

## Answer

已保留 unsupported method 的标准 405 method_not_allowed ErrorResponse，扁平化并验证可满足的 PoiDictionaryPage，且已在既有 Task 2 report 追加精确 RED/GREEN evidence。Task 11 trace 保持未修改。
