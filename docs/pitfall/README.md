# 项目踩坑知识库

所有 Go 服务运行时 BUG、线上故障、开发陷阱归档位置。**编码、调试、排查问题前优先查阅本目录文档，避免重复踩坑。**

主文档：[pitfall.md](./pitfall.md) —— 若场景可聚类，则在 pitfall 目录下提取新的独立 md 文档并在此登记。

## 当前条目索引

1. [yt-dlp 虚拟环境损坏（dev 版本）](./pitfall.md#1yt-dlp-虚拟环境损坏dev-版本)
2. [YouTube bot 检测 / HTTP 403](./pitfall.md#2youtube-bot-检测--http-403)
3. [网络阻塞 TLS/SSL 错误](./pitfall.md#3网络阻塞-tlsssl-错误)
4. [抖音 Cookie 失效](./pitfall.md#4抖音-cookie-失效)
5. [代理链配置陷阱：双重代理 + mihomo 节点操作](./pitfall.md#5代理链配置陷阱双重代理--mihomo-节点操作)
6. [YouTube bot 检测降级路径：LLM 直调重跑优化](./pitfall.md#6youtube-bot-检测降级路径llm-直调重跑优化)
7. [sensenova LLM API 参数陷阱（优化阶段）](./pitfall.md#7sensenova-llm-api-参数陷阱优化阶段)
8. [平台约束与安装 OOM](./pitfall.md#8平台约束与安装-oom)
9. [mihomo GitHub 订阅源 EOF（代理依赖层）](./pitfall.md#9mihomo-github-订阅源-eof代理依赖层)

---

*长期规则：新增踩坑一律写入主文档 pitfall.md（固定模板、序号自增、相近问题补充原条目）；禁止写入根目录 memory.md。*