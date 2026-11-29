# AI 错因分析

学生在提交详情页可以让 AI 解释「为什么没过」。功能通过 **OpenAI 兼容接口**（`/chat/completions`）实现，因此 DeepSeek、OpenAI、通义、Moonshot、自建 vLLM 等只要兼容这套协议都能用。

默认关闭，需要管理员在后台「系统设置 → AI 错因分析」开启并填写凭据。

## 一、配置

后台「系统设置 → AI 错因分析」：

| 项 | 说明 |
| --- | --- |
| 启用 AI 分析 | 总开关，关闭时提交详情页不显示入口 |
| 每人每日次数 | 单用户每天的调用上限，`0` 表示不限制（默认 20） |
| 接口地址 | 兼容接口的 base 地址，系统会自行拼接 `/chat/completions`，例如 `https://api.deepseek.com/v1` |
| 模型名 | 例如 `deepseek-chat`、`gpt-4o-mini` |
| 回复长度上限 | `max_tokens`，256–8192，默认 1500 |
| 温度 | 0–2，默认 0.3，越低越稳定 |

密钥在「密钥与集成 → AI API Key」中填写，以 `Authorization: Bearer <key>` 发送；保存后不回显，留空表示不修改，勾选「清除 AI 密钥」可清空。

> 清除密钥前请先关闭开关：同时保持「已启用」并清空密钥会被校验拦下。

常见服务商的接口地址：

| 服务 | base 地址 | 模型示例 |
| --- | --- | --- |
| DeepSeek | `https://api.deepseek.com/v1` | `deepseek-chat` |
| OpenAI | `https://api.openai.com/v1` | `gpt-4o-mini` |
| 阿里云百炼 | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus` |
| 自建 vLLM / one-api | `http://<内网地址>:8000/v1` | 按部署填 |

## 二、学生怎么用

1. 打开自己某次未通过的提交详情（他人提交不可分析，管理员除外）；
2. 点「源代码」面板右上角的 **AI 分析错因**；
3. 等待十几秒，弹窗里给出 Markdown 格式的分析：结论、依据、修改方向与易错点。

每人每日次数用完后接口返回 `429`，提示「今日 AI 分析次数已用完」。

## 三、送给模型的内容

后端会把下面这些信息拼成提示词（均为纯文本，代码放在代码块里）：

- 题面：题目描述、输入输出格式、提示、前两组样例，超长会截断；
- 提交信息：语言、状态、得分、耗时、内存、时间与内存限制、评测信息；
- 编译器输出（编译错误时，最长 2000 字）；
- 最多 3 个未通过测试点的状态、耗时、内存、提示与 stderr；
- 选手代码（最长 6000 字符）。

**不会外发测试数据**：标准输入/标准答案的内容从不进入提示词，未通过测试点只给状态与消息。沙箱里的测试数据、隐藏测试点内容都不会离开服务器。

系统提示词约束了回答风格：先结论后依据、不编造题目条件、不直接给完整可提交代码、信息不足时明确说明。

## 四、限额与成本

- 计数键为 `akioi:ai:daily:<用户ID>:<YYYY-MM-DD>`，保存在 Redis，过期 25 小时；
- 只有成功拿到回复才计数，网络或上游故障不消耗额度；
- 想整体停用又没有成本顾虑时，关掉总开关即可，前端入口会一起消失。

## 五、排错

| 现象 | 原因 |
| --- | --- |
| 提交页没有「AI 分析错因」按钮 | 后台未启用，或该提交的源码对当前用户不可见（非本人且非管理员） |
| 提示「AI 接口返回 401」 | API Key 不对或用错了服务商 |
| 提示「AI 接口返回 404」 | 接口地址多写/少写了 `/v1`，或该地址不支持 `/chat/completions` |
| 提示「AI 接口响应超时」 | 上游较慢或网络不通，后端超时设为 90 秒 |
| 提示「AI 没有返回分析内容」 | 模型返回空内容，通常是 max_tokens 太小或触发了内容过滤 |

日志里可以用 `AI` 关键字检索后端错误日志。

## 六、实现位置

- 配置项与校验：`main/backend/internal/service/settings.go`（`AIEnabled` 等字段与 `normalizeAISettings`）
- 密钥：`main/backend/internal/service/secrets.go`（`AIAPIKey`）
- 调用与提示词：`main/backend/internal/service/ai.go`
- 接口：`POST /api/v1/submissions/:id/ai-analysis`（`main/backend/internal/handler/ai.go`）
- 前端：`main/frontend/src/views/SubmissionDetail.vue`，后台配置在 `admin/Settings.vue`
