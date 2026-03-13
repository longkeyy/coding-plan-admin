# Coding Plan 渠道 & 模型文档

## 本平台 API 接口

### OpenAI 兼容接口（当前已实现）

| 接口 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/v1/chat/completions` | POST | `Bearer sk-cpXXX` | 主代理接口，支持 streaming |
| `/v1/models` | GET | `Bearer sk-cpXXX` | 返回所有已启用 channel 的模型列表 |

**IDE 工具配置（以 Claude Code 为例）：**
```
ANTHROPIC_BASE_URL = http://your-server:8080/v1
ANTHROPIC_AUTH_TOKEN = sk-cp<your-virtual-key>
```

### Anthropic 兼容接口（已实现）

| 接口 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/anthropic/v1/messages` | POST | `x-api-key: sk-cpXXX` | Anthropic 代理，支持 streaming |

**Claude Code 配置：**
```
ANTHROPIC_API_KEY=sk-cp<your-virtual-key>
ANTHROPIC_BASE_URL=http://your-server:8080/anthropic
```

---

## 各渠道详情

### 1. 阿里云 Qwen（Type = 1）

| 项目 | 国内版 | 国际版 |
|------|--------|--------|
| **OpenAI 兼容 URL** | `https://coding.dashscope.aliyuncs.com/v1` | `https://coding-intl.dashscope.aliyuncs.com/v1` |
| **Anthropic 兼容 URL** | `https://coding.dashscope.aliyuncs.com/apps/anthropic` | `https://coding-intl.dashscope.aliyuncs.com/apps/anthropic` |
| **Key 格式** | `sk-sp-xxxxxxxxx`（Coding Plan 专属，区别于普通 `sk-` 开头） |
| **认证方式** | `Authorization: Bearer sk-sp-xxx` |

> ⚠️ **注意**：Coding Plan 专属 Key（`sk-sp-`）和 Base URL 与百炼按量计费（`sk-` + `dashscope.aliyuncs.com/compatible-mode/v1`）**不互通，不可混用**。

**可用模型：**

| 模型 ID | 说明 |
|---------|------|
| `qwen3-coder-plus` | Coding Plan 主力，代码生成优化 |
| `qwen3-coder-next` | 最新变体 |
| `qwen3.5-plus` | 通用编码，2026-02-16 上线 |
| `qwen3-max` | 高性能版本 |
| `kimi-k2.5` | 高级套餐内含（月之暗面） |
| `glm-5` | 高级套餐内含（智谱） |
| `MiniMax-M2.5` | 高级套餐内含（MiniMax） |

---

### 2. 字节跳动 Doubao（Type = 2）

| 项目 | 地址 |
|------|------|
| **OpenAI 兼容 URL** | `https://ark.cn-beijing.volces.com/api/v3` |
| **Coding Plan Anthropic URL** | `https://ark.cn-beijing.volces.com/api/coding` |
| **通用 Anthropic URL** | `https://ark.cn-beijing.volces.com/api/compatible` |
| **Key 格式** | UUID 格式（火山引擎控制台生成） |
| **认证方式** | `Authorization: Bearer <uuid-key>` 或环境变量 `ARK_API_KEY` |

> 💡 Coding Plan 专用 Anthropic 接口（`/api/coding`）与通用兼容接口（`/api/compatible`）的区别：前者走套餐配额，后者按量计费。

**可用模型：**

| 模型 ID | 说明 |
|---------|------|
| `doubao-seed-code-preview-latest` | Coding Plan 主力模型（推荐） |
| `doubao-seed-1-6-thinking-code-preview` | 带思考链的编程模型 |
| `doubao-seed-code` | 稳定版 |
| `DeepSeek-V3.2` | Coding Plan 套餐内含 |
| `GLM-4.7` | Coding Plan 套餐内含 |
| `Kimi-K2` | Coding Plan 套餐内含 |

**Coding Plan 套餐：**
- Lite：每 5 小时 ~1,200 次请求，首月 ¥9.9
- Pro：每 5 小时 ~6,000 次请求，首月 ¥49.9

---

### 3. 百度 ERNIE（Type = 3）

百度提供两套接入方式：

#### 方式 A：AI Studio（OpenAI 兼容，推荐）

| 项目 | 值 |
|------|----|
| **Base URL** | `https://aistudio.baidu.com/llm/lmapi/v3` |
| **API 格式** | OpenAI 兼容 ✅ |
| **Key 获取** | AI Studio 个人中心 → Access Token |
| **认证方式** | `Authorization: Bearer <access_token>` |

```python
# 直接使用 OpenAI SDK
client = OpenAI(
    api_key="your_aistudio_access_token",
    base_url="https://aistudio.baidu.com/llm/lmapi/v3",
)
```

#### 方式 B：千帆平台（OAuth2，原生接口）

| 项目 | 值 |
|------|----|
| **Base URL** | `https://aip.baidubce.com` |
| **Key 格式** | `API_KEY:SECRET_KEY`（冒号分隔） |
| **认证方式** | OAuth2，自动换取 access_token |
| **Token 地址** | `https://aip.baidubce.com/oauth/2.0/token` |

> 💡 推荐优先使用 **方式 A（AI Studio）**，直接支持 OpenAI SDK，无需 OAuth2 换 token。

**可用模型（AI Studio 方式 A）：**

| 模型 ID | 说明 |
|---------|------|
| `ernie-4.5` | 主力模型 |
| `ernie-4.5-8k` | 8K 上下文版本 |
| `ernie-x1` | 推理模型 |
| `ernie-x1.1` | X1 升级版 |
| `ernie-4.0` | 旗舰版 |
| `ernie-3.5-8k` | 经典版 |
| `ernie-speed` | 快速版，低延迟 |

**可用模型（千帆方式 B，chat endpoint）：**

| 模型 ID | Chat Endpoint 路径 |
|---------|--------------------|
| `ernie-4.5` | `completions_pro` |
| `ernie-x1` | `ernie_x1` |
| `ernie-4.0` | `completions` |
| `ernie-3.5` | `completions` |
| `ernie-speed` | `ernie_speed` |

---

### 4. MiniMax（Type = 4）

| 项目 | 国内版 | 国际版 |
|------|--------|--------|
| **OpenAI 兼容 URL** | `https://api.minimaxi.com/v1` | `https://api.minimax.io/v1` |
| **Anthropic 兼容 URL** | `https://api.minimaxi.com/anthropic` | `https://api.minimax.io/anthropic` |
| **Key 格式** | Coding Plan 专属 Key（与按量付费 Key 不通用） |
| **认证方式** | `Authorization: Bearer <key>` |

> ⚠️ 国内域名是 `api.minimaxi.com`（minimax 后多一个 **i**，后缀 `.com`），国际是 `api.minimax.io`（后缀 `.io`）。API Key 需与域名匹配，否则报 `invalid api key`。

**可用模型：**

| 模型 ID | 说明 |
|---------|------|
| `MiniMax-M2.5` | 最新旗舰，SWE-Bench 80.2%，**推荐** |
| `MiniMax-M2.5-highspeed` | M2.5 高速版，等效性能 |
| `MiniMax-M2.1` | Coding Plan 稳定版 |
| `MiniMax-M2.1-highspeed` | M2.1 高速版 |
| `MiniMax-M2` | 上一代版本 |

---

### 5. 智谱 GLM（Type = 5）

| 项目 | 国内版（bigmodel.cn） | 国际版（z.ai） |
|------|----------------------|----------------|
| **Coding Plan URL** | `https://open.bigmodel.cn/api/coding/paas/v4` | `https://api.z.ai/api/coding/paas/v4` |
| **通用 API URL** | `https://open.bigmodel.cn/api/paas/v4` | `https://api.z.ai/api/paas/v4` |
| **Anthropic 兼容 URL** | — | `https://api.z.ai/api/anthropic` |
| **Key 格式** | `<id>.<secret>`（本平台自动生成 JWT） |
| **认证方式** | 本平台自动签名 JWT，无需手动处理 |

> ⚠️ **注意路径**：智谱 API 路径为 `/api/coding/paas/v4/chat/completions`，**无 `/v1` 前缀**，本平台适配器已处理，填写 base_url 时直接填到 `/v4` 即可。

**可用模型：**

| 模型 ID | 说明 |
|---------|------|
| `glm-4.7` | Coding Plan 主力，SWE-Bench 73.8%，τ²-Bench 87.4% |
| `glm-5` | 下一代旗舰，Agentic Engineering 优化 |
| `glm-4.5-air` | 轻量快速版 |
| `glm-4-plus` | 高级版本 |
| `glm-4.6v` | 多模态版本 |

---

## 汇总对比

| 渠道 | Type | 国内 Base URL | OpenAI 兼容 | Anthropic 兼容 | Key 格式 | 认证 |
|------|------|---------------|:-----------:|:--------------:|----------|------|
| 阿里云 Qwen | 1 | `coding.dashscope.aliyuncs.com/v1` | ✅ | ✅ | `sk-sp-xxx` | Bearer |
| 字节 Doubao | 2 | `ark.cn-beijing.volces.com/api/v3` | ✅ | ✅ | UUID | Bearer |
| 百度 ERNIE | 3 | `aistudio.baidu.com/llm/lmapi/v3` | ✅ | ❌ | Access Token | Bearer |
| MiniMax | 4 | `api.minimaxi.com/v1` | ✅ | ✅ | 专属 Key | Bearer |
| 智谱 GLM | 5 | `open.bigmodel.cn/api/coding/paas/v4` | ✅ | ✅（z.ai） | `id.secret` | JWT（自动） |

---

## 添加 Channel 示例

### 阿里云 Qwen（国内）
```json
{
  "name": "阿里云 Qwen Coding Plan",
  "type": 1,
  "base_url": "",
  "api_key": "sk-sp-xxxxxxxxxxxxxxxx",
  "models": ["qwen3-coder-plus", "qwen3.5-plus", "qwen3-max"]
}
```

### 字节跳动 Doubao（国内）
```json
{
  "name": "字节 Doubao Coding Plan",
  "type": 2,
  "base_url": "",
  "api_key": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "models": ["doubao-seed-code-preview-latest", "doubao-seed-1-6-thinking-code-preview"]
}
```

### 百度 ERNIE（AI Studio，推荐）
```json
{
  "name": "百度 ERNIE (AI Studio)",
  "type": 3,
  "base_url": "https://aistudio.baidu.com/llm/lmapi/v3",
  "api_key": "your_aistudio_access_token",
  "models": ["ernie-4.5", "ernie-x1", "ernie-speed"]
}
```

### MiniMax（国内）
```json
{
  "name": "MiniMax Coding Plan",
  "type": 4,
  "base_url": "https://api.minimaxi.com/v1",
  "api_key": "your_minimax_coding_plan_key",
  "models": ["MiniMax-M2.5", "MiniMax-M2.1"]
}
```

### 智谱 GLM（国内）
```json
{
  "name": "智谱 GLM Coding Plan",
  "type": 5,
  "base_url": "https://open.bigmodel.cn/api/coding/paas/v4",
  "api_key": "your_id.your_secret",
  "models": ["glm-4.7", "glm-5"]
}
```
