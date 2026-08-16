# video2md 项目踩坑汇总（pitfall.md）

> 所有 Go 服务运行时 BUG、线上故障、开发陷阱归档位置。每条严格使用固定模板；新坑持续追加、序号自增；相近问题补充原条目，不重复新建。
> 来源：QwenPaw 工作区记忆 2026-08-02 ~ 2026-08-16 迁移整理。

---

## 1.【yt-dlp 虚拟环境损坏（dev 版本）】

【场景】：所有调 yt-dlp 的下载链路（video2md 转换下载阶段）
【现象】：`No module named yt_dlp.__main__`，转换在下载阶段直接崩溃
【根因】：yt-dlp 安装了 dev 版本（如 `2026.7.23.234303.dev0`），包结构不完整
【修复方案】：
```bash
cd /root/Documents/github/video2md && .video2md_venv/bin/pip install --force-reinstall yt-dlp
```
【禁忌操作】：不要安装/使用 yt-dlp dev 版本，一律用稳定版
【检索标签】：yt-dlp, venv, 虚拟环境, module not found, 下载失败

---

## 2.【YouTube bot 检测 / HTTP 403】

【场景】：YouTube 链接下载阶段（yt-dlp `resolve_source`）
【现象】：`Sign in to confirm you're not a bot`；HTTP 403；`Unable to download API page`；部分节点还报 `yt-dlp requires JavaScript runtime`
【根因】：出口 IP 被 YouTube 标记（频率限制/IP 段）；**config 中 `download.yt_dlp.proxy` 为空时 yt-dlp 走机器原生出口，最易触发**；不同订阅节点 IP 段被标记程度不同
【修复方案】：
1. 核对 `configs/config.yaml` 的 `download.yt_dlp.proxy` 为 `http://127.0.0.1:7890`（持久生效，曾因此修复）
2. mihomo 换节点（订阅节点不是策略组，须两步）：
   ```bash
   curl -s -X PUT http://127.0.0.1:9090/proxies/全部节点 -H "Content-Type: application/json" -d '{}'
   curl -s -X PUT http://127.0.0.1:9090/proxies/Proxy -H "Content-Type: application/json" -d '{"name":"全部节点"}'
   ```
3. 节点轮序：自动选择 → 日本 → 美国 → 新加坡 → **🇩🇪DE（德国，本机验证唯一能过 bot 检测的订阅节点，2.8MB/s）**
4. 若音频与原始转写已缓存 → 直接走降级路径（见条目 6），不必重下
【禁忌操作】：不要用机器原生出口直连下载 YouTube；不要反复重试同一被标记节点；不要对订阅节点直接 `PUT /proxies/Proxy`（切不动）
【检索标签】：YouTube, bot检测, 403, resolve_source, JS runtime, 换节点, 德国节点

---

## 3.【网络阻塞 TLS/SSL 错误】

【场景】：下载阶段网络抖动（代理链路/目标站点）
【现象】：`TLS/SSL connection has been closed (EOF)`；`Unable to download API page`；日志出现 `[NETWORK_BLOCK]`
【根因】：代理链路或目标站点连接被重置，网络级瞬时故障
【修复方案】：`scripts/run-with-retry.sh` 已封装：标注 `[NETWORK_BLOCK]`，等待 30s 自动重试，**最多 3 次**；仍失败则按节点轮序切换（自动选择→日本→美国→新加坡）
【禁忌操作】：不要连续立即重试（易触发风控）；不要把可恢复的网络阻塞直接判为任务失败
【检索标签】：网络阻塞, TLS, SSL, EOF, NETWORK_BLOCK, 重试

---

## 4.【抖音 Cookie 失效】

【场景】：抖音（douyin.com）链接下载阶段
【现象】：`Fresh cookies are needed`
【根因】：抖音下载需要登录 Cookie；Cookie 过期或被平台吊销
【修复方案】：`configs/config.yaml` 的 `douyin.cookies.mode: file` 指向 `media/wechat_d0820e34_www.douyin.com_cookies.txt`（Netscape 格式）；失效则请用户重新上传 Cookie 文件替换
【禁忌操作】：不要删除 Cookie 文件后仍按 file 模式运行；不要期望无 Cookie 能下载抖音
【检索标签】：抖音, douyin, cookie, Fresh cookies are needed, 登录

---

## 5.【代理链配置陷阱：双重代理 + mihomo 节点操作】

【场景】：所有下载链路（yt-dlp 子进程代理；mihomo 节点切换）
【现象】：config.yaml 配了代理但 yt-dlp 仍走了错误出口；切换订阅节点失败；手动切节点后后续流量走错节点
【根因】：① 仅 config.yaml 代理不足以覆盖 yt-dlp 子进程，必须同时传环境变量；② config proxy 为空 ⇒ 直连原生出口；③ 订阅节点是 provider 节点不是策略组，不能直接 PUT 到 Proxy
【修复方案】：
```bash
# 双重代理：命令行环境变量 + config 双保险
cd /root/Documents/github/video2md && http_proxy=http://127.0.0.1:7890 https_proxy=http://127.0.0.1:7890 \
  ./dist/video2md -config configs/config.yaml -url "<URL>" -language zh -enable-llm=true

# 切换订阅节点：先选入「全部节点」策略组，再切 Proxy
curl -s -X PUT http://127.0.0.1:9090/proxies/全部节点 -H "Content-Type: application/json" -d '{"name":"节点名"}'
curl -s -X PUT http://127.0.0.1:9090/proxies/Proxy -H "Content-Type: application/json" -d '{"name":"全部节点"}'

# 任务完成切回自动选择
curl -s -X PUT http://127.0.0.1:9090/proxies/Proxy -H "Content-Type: application/json" -d '{"name":"自动选择"}'
```
【禁忌操作】：不要只配 config.yaml 不传环境变量；不要直接 `PUT /proxies/Proxy` 到订阅节点名；手动切节点完成任务后**必须切回「自动选择」**，否则后续流量走错节点
【检索标签】：代理, proxy, mihomo, yt-dlp, 节点切换, 自动选择, 双重代理

---

## 6.【YouTube bot 检测降级路径：LLM 直调重跑优化】

【场景】：YouTube bot 检测致 `resolve_source` 失败，且 mihomo 换节点已确认走不通，但该视频**音频与原始转写已缓存**
【现象】：下载阶段反复失败；`data/audio_cache/ytb_<id>.mp3` 与 `data/transcripts/ytb_<id>.txt` 已存在
【根因】：下载链路彻底不可用时不必重下——缺的只是 LLM 优化一步
【修复方案】：
1. 核对缓存完备：`.mp3` + `.txt` 均存在且非空
2. 放弃下载阶段，不调 yt-dlp、不切节点
3. 构造 prompt：视频标题作头部元信息（标题/分类/核心议题）+ 原始转写正文 → 结构化 Markdown 要求
4. 直接调 `.env` 配置的 LLM API（sensenova），不经过 video2md 主流程
5. 输出到标准路径 `data/transcripts/ytb_<id>_<标题>.md`
6. 若日志仍在写，追加 `=== VIDEO2MD_DONE ===` 让 Monitor 收尾
【禁忌操作】：缓存不完整不要走此路径；产物路径必须与常规工作流一致（下游找不到）；不 commit/push
【检索标签】：降级, LLM直接调用, bot检测, 缓存复用, 重跑优化, .md生成
【已验证】：孙富贵"逼着胖东来关店" & 央行二季度货币政策报告解读(D95S0ExIuC8)；2026-08-16《重返牛市？但散户躺平了...》约 25 分钟完成

---

## 7.【sensenova LLM API 参数陷阱（优化阶段）】

【场景】：LLM 优化阶段（生成 `.md`）；任何复用本转写优化模式的工具（如 douyin-archiver `llm_optimizer.py`）
【现象】：`content` 为空（`finish=length`）；单文件耗时 171~197s（对比正常 28s，慢约 7 倍）
【根因】：① `max_tokens` 已废弃、与推理模型不兼容；② 推理模型（如 deepseek-v4-flash）默认产出超长 reasoning，未关 thinking 时吃光 token 预算
【修复方案】：
- 必用 `max_completion_tokens`（如 16384）替代 `max_tokens`
- 非推理场景显式关闭 `thinking: {"type": "disabled"}`
- 重试：指数退避 1s/2s/4s/8s/16s/32s 最多 6 次（429/5xx/超时/连接错误/空响应）；401/403 直接失败不重试
- 幂等：目标 `.md` 已存在且非空 → SKIP（中断重跑不重复花钱）
- `LLM_BASE_URL=https://token.sensenova.cn/v1`，`/models` 可查模型列表
【禁忌操作】：不要再写 `max_tokens`；推理模型场景不显式关 thinking；同文件重复调用不幂等 = 重复烧钱
【检索标签】：sensenova, LLM, max_completion_tokens, thinking, 空响应, finish=length, 指数退避, 幂等

---

## 8.【平台约束与安装 OOM】

【场景】：新环境初始化 `setup_env.sh`；安装大型依赖包
【现象】：安装进程无报错被系统 kill；setup 中断；`mlx-qwen3-asr` 装了也用不了
【根因】：本机 4GB 内存、无 swap，pip 安装大包 OOM；`mlx-qwen3-asr` 依赖 Apple MLX 框架，仅支持 Apple Silicon（M1-M4）
【修复方案】：重试或分批安装；Linux x86_64 上 ASR 自动后端用 **qwen3-asr-rs**（Qwen3-ASR 0.6B），需显式 `ASR_PROVIDER=faster-whisper` 才用 faster-whisper（base 模型）
【禁忌操作】：不要并发跑多个安装进程（一起 OOM）；不要在 x86_64 上装 mlx-qwen3-asr
【检索标签】：OOM, 内存, setup_env, mlx, faster-whisper, 平台约束

---

## 9.【mihomo GitHub 订阅源 EOF（代理依赖层）】

【场景】：mihomo 订阅源更新（video2md 下载的代理依赖层）
【现象】：HTTP 类型订阅拉取失败（EOF/连接错误）；`api.github.com`、`/releases/download` 不稳
【根因】：GitHub API / releases 下载通道在该网络下不稳定；`raw.githubusercontent.com/<repo>/refs/heads/<branch>/<file>` 直连可用
【修复方案】：换源时先试 HTTP 类型 + raw.githubusercontent.com 直链；失败再回退 `type: file` 本地订阅
【禁忌操作】：不要一遇 EOF 就放弃 HTTP 类型；不要用 api.github.com 下载订阅
【检索标签】：mihomo, 订阅, github, EOF, raw, 代理依赖