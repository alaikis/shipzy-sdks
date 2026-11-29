---
AIGC:
    Label: "1"
    ContentProducer: 001191440300708461136T1XGW3
    ProduceID: ccdb5f1afb85a6c9dc58ee10b06ac953_865fc41bdd9111f19232525400248c00
    ReservedCode1: VGGdLOQhIqEfGki1Nkp6qteT4B/Rg2AG+axL0UQg4Irflqex2RxtSqzgCcI8+qd45DLyAXTwU5Tmb2DmPC8zvvDRwutcV7TRhPdKCW5slazXFxn7NDX3T75w6kPEQ3cQhZhuL5B1zTLUT3KwLydlJ9qEGusuWj6ch0Mufa7Kif4If7zdOeg7cPRslN0=
    ContentPropagator: 001191440300708461136T1XGW3
    PropagateID: ccdb5f1afb85a6c9dc58ee10b06ac953_865fc41bdd9111f19232525400248c00
    ReservedCode2: VGGdLOQhIqEfGki1Nkp6qteT4B/Rg2AG+axL0UQg4Irflqex2RxtSqzgCcI8+qd45DLyAXTwU5Tmb2DmPC8zvvDRwutcV7TRhPdKCW5slazXFxn7NDX3T75w6kPEQ3cQhZhuL5B1zTLUT3KwLydlJ9qEGusuWj6ch0Mufa7Kif4If7zdOeg7cPRslN0=
---

# Changelog — shipzy-sdks

> 记录方式：本文档基于仓库当前可观测版本状态整理（2026-11-11 核查），并约定后续发版时的维护规则。历史详细条目应在各语言包发布时按「GitHub Release 约定」补录。

## 版本基线（当前可观测）

| 位置 | 版本 | 说明 |
|---|---|---|
| 仓库顶层 `VERSION` | 2.0.2 | 全仓统一版本标记 |
| `node`（`@zymeup/sdk`） | 2.1.5 | npm 包，独立发版线 |
| `epod-elements`（`@shipzy/epod-elements`） | 1.1.1 | Web Components 包，独立发版线 |
| `go`（`github.com/alaikis/shipzy-sdks/go`） | 2.0.0 | Go module |
| `php` | ^2.0.1 | composer.json 约束 |
| python / rust / ruby / dotnet / swift / java / kotlin / zig | 2.0.x 族 | 各语言实现保持 2.0 系列 |

> **观察**：顶层 `VERSION`（2.0.2）与 `node` 包（2.1.5）、`epod-elements`（1.1.1）之间存在版本漂移，属当前已知状态，详见 `AGENTS.md`「版本基线结论」。

## 未发布（Unreleased）

### compliance-battery-followups-closure（open → build，未发版）

- **新增 Battery Passport（电池数字护照）子客户端**：`listModels/createModel/listUnits/createUnit/getUnit/submitRecord/register/listEvents/createEvent/listFieldDefinitions/uploadAttachment`，`payload` 为动态 map（不透传 71 项固定类型）。
- 覆盖语言：Node（`node/src/battery.ts`）、Go（`go/battery.go`）、PHP（`php/src/BatteryPassportClient.php`）、Python（`python/zymeup_sdk/battery_passport.py`）、Ruby（`ruby/lib/zymeup.rb` 内类）。Rust/.NET/Java/Kotlin/Swift/Zig 暂未覆盖，已在 README 特性矩阵标注。
- 附件上传：Node/Python/Ruby 复用既有 multipart 能力，Go/PHP 新增最小 multipart 实现；`field_key` 可选。
- 版本号未变更（顶层 `VERSION=2.0.2` 保持；各语言包版本漂移状态维持）。

### tracking-contract-update（open → build，未发版）

- **SDK 跟踪契约新增可选字段（向后兼容）**：`TrackingDetail`/`TrackingResult` 与 `TrackingEvent` 新增 `data_source`（api|scrape）、`last_scrape_at`、`scrape_status`（ok|throttled|cooldown|blocked|aggregator_fallback）、`raw_status_text`；`TrackingListItem` 新增 `data_source`/`last_scrape_at`/`scrape_status`。所有新增字段可选，服务端缺省不返回，既有调用方无破坏性变更。
- 落点：`go/tms/tracking.go`、`node/src/tracking.ts`、`rust/src/tracking.rs`、`dotnet/src/Shipzy/Models/TrackingModels.cs`、`swift/Sources/ShipzySDK/TrackingClient.swift`；Python/PHP/Ruby 动态返回自动透传并补充文档说明。
- 契约依据：主仓 `api.shipzy.me` `non-api-carrier-tracking` design.md §3.5/§3.6/§3.7（已落地推送 468725f）。
- 版本号未变更（顶层 `VERSION=2.0.2` 保持；node 2.1.5 / epod-elements 1.1.1 漂移状态维持）。

## 已确认的近期变更（可追溯）

### node 包（v2.1.x 线，早于本 CHANGELOG 建立）
- v2.1.5：当前发布版本，包含 `ZymeupClient`（23 个领域子客户端聚合）、`http-client.ts`（指数退避重试、401 抛 `ZymeupAuthError`）、`epod.ts`（`generateSignUrl`）、`public-epod.ts`（公开签名端点，裸对象响应）。
- 本 CHANGELOG 建立前的历史条目未逐一追录，后续按下方约定补齐。

### epod-elements（v1.1.x 线）
- v1.1.1：当前发布版本，浏览器原生 Web Components，直连后端 `/api/v1/shipment/...`。

## 约定：GitHub Release 流程

1. **tag 格式**：`v<major>.<minor>.<patch>`（如 `v2.0.3`），与顶层 `VERSION` 保持一致。
2. **发版前置**：先更新 `VERSION`、各语言包版本号与依赖约束（如 `package.json` / `composer.json` / `go.mod` / `Cargo.toml` / `*.gemspec` 等），再打 tag。
3. **CHANGELOG 同步**：每次发版必须在本文件新增条目，格式为 `## [版本号] - YYYY-MM-DD`，列出 Added / Changed / Fixed / Deprecated / Removed。
4. **双契约核对**：发版前核对公开端点与鉴权端点的响应契约是否有变更（见 `AGENTS.md`「API 响应双契约」），有变更必须在 CHANGELOG 与 Release Notes 中显著说明。
5. **Release Notes**：GitHub Release 正文引用对应 CHANGELOG 条目，并列出各语言包产物（npm / Packagist / PyPI / Go proxy / crates.io / rubygems / NuGet / SwiftPM）发布状态。
6. **版本源统一**：顶层 `VERSION` 与各语言包版本对齐为发版目标版本；已知漂移项（如 node 2.1.5、epod-elements 1.1.1）在收敛前，Release Notes 需单独说明差异。

## 未发布 / 待确认

- 版本源统一方案（顶层 VERSION 与各语言包对齐）：架构级决策，待确认后执行，不落入本次 CHANGELOG。
*（内容由AI生成，仅供参考）*
