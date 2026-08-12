# 实现 PostgreSQL 管理员认证与 Session

Status: resolved

Type: feature

Blocked by: 04

## 目标

在 HTTP 无关的 identity Application 与 PostgreSQL adapter 中实现登录、Session、邀请/重置消费、自己的会话/改密和每请求 Principal 授权解析。

## 范围

- 实现统一登录失败、虚拟哈希、账号级失败窗口/锁定、成功清零和弱参数升级。
- 实现 30 分钟 idle、8 小时 absolute、最多 5 会话、5 分钟 touch、`auth_version` 和撤销。
- 实现邀请激活、密码重置消费、改密、自己的 Session 查看/撤销以及安全事件。
- 增加 identity sqlc stanza、查询、生成代码和无外键事务 store。
- 每次解析 Session 读取当前账号、角色与权限，构造稳定排序 Principal。

不实现管理员/角色管理写、不实现 HTTP Cookie/CSRF、不修改生产 bootstrap。

## 验收

- Application fake-port tests 覆盖认证、Session、token 和授权状态机。
- PostgreSQL tests 覆盖并发锁定、Session 上限/过期/touch、token 单次消费、系统管理员新权限、非法关系忽略和事件失败回滚。
- 原始密码/Session/token 不落库、不出日志和错误；所有关系写显式验证且无外键。
- sqlc、race、无外键、diff 与 trace 验证通过。

## Comments

- 密码哈希不得持有长数据库事务；只把完成校验后的短状态提交放入事务。
- 本 ticket 完成后仍没有可用 HTTP 登录入口，直到 Ticket 06 接入 transport。

## Answer

已实现 HTTP 无关的 identity Authentication/Authorization Application、独立 identity sqlc 查询与生成包、PostgreSQL 认证/Session/一次性令牌/授权 store。真实 PostGIS 测试证明并发五次失败锁定、第六会话淘汰、Session 过期/撤销/`auth_version`/五分钟 touch、一次性令牌单消费、非法关系不授权、系统管理员即时获得新权限以及安全事件失败整笔回滚。原始密码与 bearer token 通过不可序列化 secret value 进入 Application，PostgreSQL 只接收哈希或摘要；HTTP Cookie/CSRF、管理写和生产装配仍由后续 Ticket 06–08 完成。
