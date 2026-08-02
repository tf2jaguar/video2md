# video2md 优化方案

> 评审日期：2026-08-02
> 当前 LLM 中转地址：`https://xxxx.cn/v1`
> 当前模型：`deepseek-v4-flash`

---

## 一、总体优化目标

- **清理死代码**，减少维护负担
- **增强工程严谨性**，补全 已验证的最佳实践（配置校验、持久化、独立重试策略）
- **改进 LLM 集成**，复用 Eino 生态替代手写 HTTP
- **优化 Skill 分发与安装体验**，从远程获取构建产物，首次使用引导配置持久化
- **消除架构摩擦**，将平台特殊逻辑封装到适配器内部

---

## 二、优先级 P0：必须修复

### 2.1 清理死代码

| 文件 | 行数 | 问题 | 操作 |
|---|---|---|---|
| `internal/service/metadata_service.go` | 35 | `ExtractMetadata` 零引用，功能已被 `yt_dlp_adapter.go` 的 `Resolve` 替代 | **删除** |
| `pkg/graphviz/graphviz.go` | 154 | 整包零引用 | **删除** |
| `pkg/utils/hash.go` | 11 | `StableID`/`FileSHA256` 在 `internal/service/file.go` 已有实现 | **删除** |

### 2.2 添加配置校验

当前 `pkg/config/config.go` 的 `Load()` 不做校验，错误配置静默走默认值。

**参考 xx 的 `Validate()` 模式**，需添加：

- `paths.output_dir`、`paths.cache_dir` 非空校验
- `download.yt_dlp.cookies` 各平台模式仅为 `none`/`file`/`browser`
- `download.retry_times >= 0` && `<= 5`
- `llm.timeout_seconds` 范围 30~600
- Cookie file 模式要求 `file` 路径非空
- Cookie browser 模式要求 `browser` 非空
- `proxy` 格式校验（非空时可解析为 URL）

```go
func (c Config) Validate() error {
    // 示例：路径校验
    if strings.TrimSpace(c.Paths.OutputDir) == "" {
        return fmt.Errorf("paths.output_dir is required")
    }
    // ... 其余校验项
}
```

### 2.3 LLM 适配器改用 Eino ChatModel

当前 `internal/adapters/llm/openai_compatible_adapter.go` 使用手写 `http.Client` 调用 `/chat/completions`，无重试、无 token 用量、无 JSON Schema。

**改为使用 Eino 的 `openai.ChatModel`**（参考 xx `internal/adapters/llm/openai.go`）：

```go
import "github.com/cloudwego/eino-ext/components/model/openai"

func (a *OpenAICompatible) Optimize(ctx context.Context, req Request) (Result, error) {
    model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
        APIKey:  a.cfg.LLM.APIKey,
        BaseURL: a.cfg.LLM.BaseURL,
        Model:   a.cfg.LLM.Model,
        Timeout: time.Duration(a.cfg.LLM.TimeoutSeconds) * time.Second,
    })
    // ... 使用 model.Generate 替代手动 HTTP 调用
}
```

**收益**：
- 自动支持重试、退避、token 用量统计
- 统一 Eino callback 埋点
- 消除重复的 HTTP 客户端代码

---

## 三、优先级 P1：建议修复

### 3.1 运行时依赖安装移出节点热路径

当前 `env_init_node.go` 在每次工作流执行时检查并安装 Python 包、ffmpeg。

**方案**：
- `env_init_node` 只做**检查**（存量校验），不做**安装**
- 安装逻辑移至 `scripts/setup_env.sh`，仅首次运行调用
- 新增 `env.skip_checks` 配置项，生产环境可跳过全部检查

```mermaid
flowchart LR
    A[setup_env.sh<br/>首次安装] --> B[Python venv + pip<br/>yt-dlp / mlx-qwen3-asr]
    A --> C[brew install ffmpeg]
    D[env_init 节点] --> E[只检查：<br/>Python 版本、ffmpeg 存在、<br/>venv 可用]
    E -->|缺失| F[warning 提示运行 setup_env.sh]
    E -->|就绪| G[Continue]
```

### 3.2 重试策略按阶段独立配置

当前所有节点共用 `download.retry_times`。

**方案**：新增独立配置字段

```yaml
download:
  retry_times: 1          # 下载阶段重试次数
asr:
  retry_times: 1          # ASR 转写重试次数
llm:
  retry_times: 0          # LLM 非关键路径，不重试或少量重试
```

### 3.3 平台特殊逻辑封装到适配器

当前 `CheckAudioCache` 中特殊判断 `PlatformDouyin`，`AcquireAudio` 中特殊判断 `PlatformLocal`。

**方案**：在适配器接口中暴露 `RequiresCachePair()` 和 `FallbackSource()` 方法

```go
type Adapter interface {
    Resolve(ctx, req) (ResolvedMedia, error)
    FetchAudio(ctx, req) (AudioResult, error)
    FetchVideo(ctx, req) (VideoResult, error)
    // 新增：适配器告知节点层是否需要特殊处理
    CacheRequirements() CacheRequirement // 单文件 / 双文件（mp3+mp4）
    FallbackSource() string              // 降级时使用的源路径
}
```

### 3.4 添加 task 持久化（可选，面向服务化）

当前工作流状态全在内存中，进程退出后丢失。如果后续需要对接 n8n、Webhook：

**方案**：引入 SQLite 轻量任务表

```sql
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    trace_id TEXT NOT NULL,
    source TEXT NOT NULL,
    platform TEXT,
    status TEXT NOT NULL CHECK (status IN ('pending','running','success','failed')),
    created_at_utc TEXT NOT NULL,
    finished_at_utc TEXT
);
```

**当前阶段暂不实施**，保留为架构演进方向。

---

## 四、优先级 P2：体验优化

### 4.1 Skill 远程分发

当前 `skills/video2md/dist/video2md` 在本地编译打包，无法独立分发。

**方案**：

1. 在 GitHub Releases 或内部制品仓库发布预编译二进制
2. `scripts/setup_env.sh` 增加远程下载逻辑：

```bash
#!/usr/bin/env bash
set -euo pipefail

# 配置（可被环境变量覆盖）
VIDEO2MD_VERSION="${VIDEO2MD_VERSION:-latest}"
VIDEO2MD_REPO="${VIDEO2MD_REPO:-https://github.com/your-org/video2md/releases}"
INSTALL_DIR="${INSTALL_DIR:-./skills/video2md}"

# 检测平台
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
    x86_64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
esac

# 如果本地已有且版本匹配，跳过下载
if [[ -f "$INSTALL_DIR/dist/video2md" ]]; then
    echo "video2md 已存在，跳过下载"
    echo "如需强制更新，请先执行: rm $INSTALL_DIR/dist/video2md"
fi

# 下载并校验
DOWNLOAD_URL="${VIDEO2MD_REPO}/download/${VIDEO2MD_VERSION}/video2md_${OS}_${ARCH}"
echo "正在从远程下载 video2md ${VIDEO2MD_VERSION}..."
curl -fsSL "$DOWNLOAD_URL" -o "$INSTALL_DIR/dist/video2md"
chmod 0755 "$INSTALL_DIR/dist/video2md"
echo "下载完成: $INSTALL_DIR/dist/video2md"
```

3. `SKILL.md` 中将构建方式改为下载，而非本地编译：

```markdown
## Installation

Run `scripts/setup_env.sh` to download the prebuilt binary and configure
the environment. The script will prompt for the LLM API endpoint and key
on first run (see "Persistent configuration" below).
```

### 4.2 首次使用引导配置持久化

当前 `configs/config.yaml` 和 `skills/video2md/assets/config.yaml` 中 `llm.api_key` 和 `llm.base_url` 为空，用户需手动配置环境变量或修改配置文件。

**方案**：`scripts/setup_env.sh` 交互式引导 + 持久化

```bash
# 交互式引导（仅首次运行，或当关键配置缺失时）
if [[ -z "${LLM_BASE_URL:-}" && -z "${LLM_API_KEY:-}" ]]; then
    echo ""
    echo "========================================"
    echo "  video2md LLM 配置向导"
    echo "========================================"
    echo "LLM 用于优化转写文本为结构化 Markdown，"
    echo "需要 OpenAI 兼容接口的地址和密钥。"
    echo ""

    read -r -p "请输入中转 API 地址 (如 https://api.example.com/v1): " input_base_url
    read -r -s -p "请输入 API Key (输入不可见): " input_api_key
    echo ""

    # 询问持久化方式
    echo ""
    echo "配置持久化方式："
    echo "  1) 写入 .env 文件（推荐，项目级持久化，不提交到 Git）"
    echo "  2) 导出到 shell 配置文件 (~/.zshrc)，全局生效"
    echo "  3) 仅当前会话有效（不持久化）"
    read -r -p "请选择 [1/2/3] (默认 1): " persist_choice
    persist_choice="${persist_choice:-1}"

    case "$persist_choice" in
        2)
            RC_FILE="$HOME/.zshrc"
            echo "export LLM_BASE_URL=\"$input_base_url\"" >> "$RC_FILE"
            echo "export LLM_API_KEY=\"$input_api_key\"" >> "$RC_FILE"
            echo "已写入 $RC_FILE，下次终端生效"
            echo "当前会话请执行: source $RC_FILE"
            ;;
        3)
            echo "请手动设置环境变量："
            echo "  export LLM_BASE_URL=\"$input_base_url\""
            echo "  export LLM_API_KEY=\"$input_api_key\""
            ;;
        *)  # 默认写入 .env
            ENV_FILE=".env"
            cat > "$ENV_FILE" << EOF
LLM_BASE_URL=$input_base_url
LLM_API_KEY=$input_api_key
EOF
            chmod 600 "$ENV_FILE"
            echo "已写入 $ENV_FILE（已加入 .gitignore）"
            ;;
    esac

    # 导出到当前会话，后续步骤可直接使用
    export LLM_BASE_URL="$input_base_url"
    export LLM_API_KEY="$input_api_key"
    echo ""
    echo "LLM 配置完成！"
fi
```

**持久化方案对比**：

| 方式 | 作用域 | 优点 | 缺点 |
|---|---|---|---|
| `.env` 文件 | 项目级 | 不污染全局，可被程序自动加载，可加入 `.gitignore` | 仅限项目目录内 |
| `~/.zshrc` / `~/.bashrc` | 用户级 | 全局生效，所有终端会话可用 | 污染全局命名空间，卸载需手动清理 |
| 配置 yaml | 项目级 | 配置集中管理 | 密钥可能被提交到 Git |
| 密钥管理服务 | 团队级 | 安全，可轮换，可审计 | 需要额外基础设施 |

**推荐**：`.env` 文件 + 程序自动加载，在 `config.Load()` 中先读取 `.env` 再合并环境变量。

### 4.3 程序自动加载 .env 文件

在 `pkg/config/config.go` 的 `Load()` 中增加自动加载 `.env` 逻辑：

```go
import "github.com/joho/godotenv"  // 或手写轻量解析

func Load(path string) (Config, error) {
    // 自动加载 .env 文件（不存在时静默跳过）
    _ = godotenv.Load()
    _ = godotenv.Load(".env.local")  // 本地覆盖

    cfg := Default()
    // ... 已有逻辑
}
```

**不引入第三方依赖的轻量方案**：手写 .env 解析（约 30 行）：

```go
func loadDotenv(path string) {
    raw, err := os.ReadFile(path)
    if err != nil {
        return
    }
    for _, line := range strings.Split(string(raw), "\n") {
        line = strings.TrimSpace(line)
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }
        parts := strings.SplitN(line, "=", 2)
        if len(parts) == 2 && os.Getenv(parts[0]) == "" {
            os.Setenv(parts[0], parts[1])
        }
    }
}
```

### 4.4 Skill 配置协同

当前 `skills/video2md/assets/config.yaml` 与 `configs/config.yaml` 配置不同步（skill 配置中 LLM 默认关闭，主配置中 LLM 默认开启，Cookie 模式也不同）。

**方案**：`scripts/setup_env.sh` 在配置持久化后，同步更新 skill 配置：

```bash
# 将 LLM 配置同步到 skill 的 assets/config.yaml
SKILL_CONFIG="skills/video2md/assets/config.yaml"
if [[ -f "$SKILL_CONFIG" ]]; then
    # 使用 yq 或 sed 更新配置
    sed -i '' "s|base_url: \".*\"|base_url: \"$input_base_url\"|" "$SKILL_CONFIG"
    sed -i '' "s|api_key: \".*\"|api_key: \"$input_api_key\"|" "$SKILL_CONFIG"
    sed -i '' "s|enabled: false|enabled: true|" "$SKILL_CONFIG"
    echo "Skill 配置已更新: $SKILL_CONFIG"
fi
```

---

## 五、实施路线图

| 阶段 | 任务 | 预估工作量 | 依赖 |
|---|---|---|---|
| **Phase 1** | 清理死代码（3 处） | 0.5h | 无 |
| **Phase 1** | 添加配置校验 `Validate()` | 1h | 无 |
| **Phase 1** | LLM 适配器改用 Eino ChatModel | 2h | 需测试兼容性 |
| **Phase 2** | 运行时安装移出节点热路径 | 1h | Phase 1 |
| **Phase 2** | 重试策略按阶段独立配置 | 1h | Phase 1 配置校验 |
| **Phase 2** | 平台特殊逻辑封装到适配器 | 2h | 无 |
| **Phase 3** | setup_env.sh 远程下载 + 交互式引导 + 持久化 | 2h | 需发布二进制 |
| **Phase 3** | .env 自动加载 | 0.5h | 无 |
| **Phase 3** | Skill 配置协同同步 | 0.5h | Phase 3 setup_env.sh |
| **Phase 4** | 任务持久化（SQLite） | 3h | 按需实施 |

---

## 六、不纳入当前优化范围

| 事项 | 原因 |
|---|---|
| 迁移到 xx 的模块路径 | 当前项目独立，无此必要 |
| Dashboard / 报告层 | 视频转写场景不需要 |
| 增量分析 / 水位线 | 视频转写是单次任务，无增量需求 |
| 媒体处理状态机 | 视频转写是线性流程，不需要复杂状态机 |
| PII 脱敏 | 视频转写输入是公开 URL，非敏感群聊数据 |
| 测试覆盖 ASR / LLM / 端到端 | 依赖外部服务，不适合自动化 CI |