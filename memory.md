# video2md — AI 上下文记忆（memory.md）

> **本项目 AI 记忆库**。存放项目**全局约束、架构约定、长期 AI 行为指令、通用操作规范**。
> **禁止在本文件写入运行踩坑/故障案例**——所有代码问题、运行异常、线上坑、编码陷阱统一归档到 `docs/pitfall/pitfall.md`。
>
> 来源：由 QwenPaw 工作区记忆（2026-08-02 ~ 2026-08-16 期间积累）迁移至本仓库，迁移日期 2026-08-16。原工作区记忆已清理并保留跳转指针。

---

## 1. 长期 AI 行为指令（每次操作 video2md 必须遵守）

### 1.1 微信后台触发工作流（异步后台进程 + 30s 日志轮询）

用户通过微信发送 `video2md <url>`（支持 YouTube/抖音/B站等 yt-dlp 支持链接）时：

1. 立即回复微信 ✅ "收到，正在后台转换…"
2. **异步后台执行**（拿 PID，不在前台耗着）：
   ```bash
   nohup python3 -u <转写命令> > /tmp/video2md_$(date +%s).log 2>&1 &
   ```
   实际转写命令见 2.4 快速参考（标准入口 `./dist/video2md`）；stdout 重定向到日志文件，全程可查。
3. **30 秒检查一次**：`sleep 30 && tail -N /tmp/video2md_xxx.log`，查完汇报进度给用户；检测到 `=== VIDEO2MD_DONE ===` 即完成。
4. 完成 → `send_file_to_user` 发送 .md 文件；**30 分钟超时**通知用户。
5. 每次启动前查重复进程：`ps aux | grep -E "video2md" | grep -v grep`，确认没有多个实例在跑（多实例抢资源可能 OOM）。

### 1.2 后台任务非阻塞（硬约束）

- 所有耗时 >30s 的用户可见任务**必须**用 `nohup <命令> > <log> 2>&1 &` 异步后台执行（日志必须落地），不能前台阻塞让用户干等。

### 1.3 完成即主动推送

- 启动后台任务后每 **30 秒检查一次**日志（`sleep 30 && tail -N <log>`），不等用户来问。
- 检测到完成标记**立即** `send_file_to_user` 发送 .md 文件；超时 30 分钟通知用户。

### 1.4 后台进程防重复与日志纪律

- 每次启动前先查重复进程：`ps aux | grep -E "xxx" | grep -v grep`；确认清了再启动（必要时 `pkill -f` / `kill -9`）。
  - 教训：被"中断"的任务可能还留在后台跑，导致多个实例抢 CPU/内存、触发 OOM，全乱套。
- 日志必须落地可查：`nohup > log 2>&1` 或 `logging.basicConfig(FileHandler)` 都行。

### 1.5 用户主动问进度时直接读日志

| 日志关键词 | 阶段 |
|---|---|
| `downloading` / `Extracting` | 下载音频中 |
| `Transcribing` / `Whisper` | 语音转写中（最慢，几分钟） |
| `LLM` / `optimize` | 生成 Markdown 总结 |
| `=== VIDEO2MD_DONE ===` | 已完成 |
| `[NETWORK_BLOCK]` | 网络阻塞，自动重试中 |

### 1.6 失败处理约定

- 原始转写成功但 LLM 优化失败 → 仍写完成标记，回传 `.txt` 原文并说明 LLM 优化不可用。
- 用户取消 → `kill -9 <PID>` 终止后台进程，清理日志。
- 文件发送依赖回复上下文（WeChat iLink `context_token`），只能作为**回复**发送，不能主动推送。

---

## 2. 项目操作约定（配置与运行纪律）

### 2.1 双重代理（关键，缺一不可）

1. **命令行环境变量**：`http_proxy=http://127.0.0.1:7890 https_proxy=http://127.0.0.1:7890`
2. **config.yaml 代理**：`configs/config.yaml` 中 `download.yt_dlp.proxy: http://127.0.0.1:7890`

> 仅配置 config.yaml 不足以覆盖 yt-dlp 子进程的代理环境，必须同时传环境变量。
> 若 config.yaml 中 proxy 为空，yt-dlp 会走机器原生出口，极易触发 YouTube bot 检测（见 pitfall ②）。

### 2.2 YouTube 链接节点策略

- 默认优先让 Mihomo「自动选择」URLTest 持续测速选优。
- 遇 403 / "bot" 时轮序：日本 → 美国 → 新加坡；本机验证唯一能过 bot 检测的订阅节点为 🇩🇪DE（德国）。
- 手动切换节点后（非自动化流程），任务完成**必须切回「自动选择」**。

### 2.3 抖音 Cookie（file 模式）

- `configs/config.yaml` 的 `douyin.cookies.mode: file`，指向工作区 `media/wechat_d0820e34_www.douyin.com_cookies.txt`（Netscape 格式）。
- Cookie 失效报 `Fresh cookies are needed` → 请用户重新上传 Cookie 文件并替换。
- 仅适用于抖音，不影响 YouTube/B站。

### 2.4 快速参考命令

```bash
# 标准入口（仓库根目录）
cd /root/Documents/github/video2md
./dist/video2md -config configs/config.yaml -url "<URL 或分享文案>" -language zh -enable-llm=true

# 带代理与重试（封装脚本：自动处理网络阻塞，最多 3 次）
cd /root/Documents/github/video2md && bash scripts/run-with-retry.sh \
  "http_proxy=http://127.0.0.1:7890 https_proxy=http://127.0.0.1:7890 \
   ./dist/video2md -config configs/config.yaml -url '<URL>' -language zh -enable-llm=true"

# 修复 yt-dlp 虚拟环境
cd /root/Documents/github/video2md && .video2md_venv/bin/pip install --force-reinstall yt-dlp
```

> 标准入口为仓库根目录 `dist/video2md`（v0.2.0+）；`skills/video2md/` 旧技能打包目录已于 2026-08-16 删除（Go 代码无引用，legacy）。

---

## 3. LLM 转写优化规范（prompt 与 API 调用约定）

> 本规范来自 video2md 的 LLM 优化器，已复用于 douyin-archiver 等下游工具；修改 prompt 必须与参考实现逐字一致。

- **System prompt**：`你是专业且严谨的语音转写文本整理助手，核心准则：内容绝对保真，仅做格式优化与识别纠错，绝不篡改、增删原文任何核心信息`
- **User prompt 结构**：开头分类标签（科技工具/财经理财/日常生活/成长感悟/知识科普/职场发展/娱乐评论/教育学习/时事资讯）→ 1 个一级标题 + 多个二级标题结构化 → 结尾固定 `## 内容总结` → 只输出纯 Markdown、不包代码块
- **重试策略**：指数退避 1s/2s/4s/8s/16s/32s 最多 6 次（覆盖 429/5xx/超时/连接错误/空响应）；401/403 直接失败不重试
- **幂等**：目标 `.md` 已存在且非空 → SKIP（中断重跑不重复花钱）
- **sensenova API 参数**（详见 pitfall ⑧）：必用 `max_completion_tokens`、非推理场景显式 `thinking:{"type":"disabled"}`

---

## 4. 外部规则引用（QwenPaw 工作区全局规则，非本项目专属）

- **personal 规则层 > procedure 执行层**：personal（digest/personal/）是硬约束（宪法），procedure（digest/procedure/）是实现指南（实施细则）。
- **文件发送**：发送文件就用 `send_file_to_user`（传本地文件路径），发送前可用 view_image 自检；微信端收到的是文件卡片，可靠。
- **临时脚本清理**：/tmp 下临时脚本、probe 脚本用完即清理。
- **GitHub 仓库操作**：只 pull 不 commit/push，除非用户显式指示。

---

## 5. 关联文档

| 文档 | 内容 |
|---|---|
| `docs/architecture.md` | 项目架构、组件、数据流、平台约束 |
| `docs/project-structure.md` | 仓库目录结构 |
| `docs/pitfall/README.md` | 踩坑知识库索引 |
| `docs/pitfall/pitfall.md` | **全部踩坑/故障/陷阱（编码前必读）** |
| `docs/基于Eino的多平台视频转写工作流 架构设计.md` | 仓库自带架构设计（作者版） |