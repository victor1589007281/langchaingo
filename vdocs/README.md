# LangChainGo 项目文档索引

欢迎阅读 LangChainGo 项目的详细技术文档！本系列文档深入分析了项目的架构、模块、运行原理和实战应用。

## 📖 文档列表

### 核心文档（推荐按顺序阅读）

1. **[00-概览总结](./00-overview.md)** 
   - 🌟 **推荐首先阅读**
   - 项目整体概述、架构全景图
   - 模块对比、选择指南
   - 快速开始、最佳实践

2. **[01-架构与Schema模块](./01-architecture-and-schema.md)**
   - 整体架构设计
   - 分层结构
   - 核心数据结构（Document, Agent*）
   - 核心接口（Retriever, Memory）
   - 设计模式与扩展性

3. **[02-LLMs模块](./02-llms-module.md)**
   - 语言模型接口
   - 15+提供商支持
   - 多模态（文本、图像）
   - 流式输出
   - Function Calling
   - 推理模型（o1系列）
   - 提供商对比与选择

4. **[03-Chains链式调用模块](./03-chains-module.md)**
   - Chain核心接口
   - 10+内置Chain类型
   - 文档处理策略（Stuff/MapReduce/Refine/MapRerank）
   - 顺序链与组合
   - 执行机制
   - 实战案例

5. **[04-Agents代理模块](./04-agents-module.md)**
   - Agent接口与执行流程
   - ReAct范式
   - Agent类型（MRKL/OpenAI Functions/Conversational）
   - Tools工具系统
   - Executor执行器
   - Agent vs Chain对比
   - 复杂任务案例

6. **[05-Memory与存储模块](./05-memory-and-storage.md)**
   - Memory接口
   - 7种记忆策略
   - 持久化支持（SQLite/PostgreSQL/Redis/MongoDB）
   - 记忆选择指南
   - 多会话管理
   - 混合记忆策略

7. **[06-Embeddings与VectorStores](./06-embeddings-vectorstores.md)**
   - Embeddings提供商
   - 10+向量数据库
   - RAG系统完整流程
   - 高级检索技术（混合搜索、重排序、MMR）
   - 性能优化
   - 实战案例

8. **[07-数据处理模块](./07-data-processing.md)**
   - **DocumentLoaders**: 多格式文档加载
   - **TextSplitters**: 智能文本分割
   - **Prompts**: 提示词工程
   - **OutputParsers**: 结构化输出
   - 完整数据处理管道

9. **[08-使用场景与案例](./08-use-cases-examples.md)**
   - 5大应用场景
   - 企业知识库问答
   - 智能客服机器人
   - 代码助手
   - 数据分析助手
   - 内容生成平台
   - 性能优化与生产部署

## 🎯 文档特色

### 图表丰富

- ✅ **架构图**：系统全景、模块关系
- ✅ **流程图**：执行流程、数据流转
- ✅ **时序图**：组件交互、调用顺序
- ✅ **决策树**：选择指南、场景匹配
- ✅ **对比图**：技术对比、优劣分析

所有图表使用 **Mermaid** 绘制，支持：
- 高亮节点（重点突出）
- 连接线标注
- 分组组织
- 颜色区分

### 代码示例

- ✅ **完整可运行**：每个示例都是完整的Go代码
- ✅ **渐进式**：从简单到复杂
- ✅ **注释详细**：关键步骤都有说明
- ✅ **实战导向**：可直接用于项目

### 深度分析

- ✅ **源码解读**：关键代码片段分析
- ✅ **设计原理**：为什么这样设计
- ✅ **最佳实践**：生产环境建议
- ✅ **性能优化**：成本控制、速度提升

## 🚀 快速导航

### 按使用场景查找

| 我想... | 阅读文档 |
|---------|---------|
| **了解整体架构** | [00-概览](./00-overview.md) + [01-架构](./01-architecture-and-schema.md) |
| **选择合适的LLM** | [02-LLMs模块](./02-llms-module.md) |
| **构建问答系统** | [03-Chains](./03-chains-module.md) + [06-VectorStores](./06-embeddings-vectorstores.md) |
| **开发智能代理** | [04-Agents](./04-agents-module.md) |
| **实现多轮对话** | [05-Memory](./05-memory-and-storage.md) |
| **处理文档** | [07-数据处理](./07-data-processing.md) |
| **看实际案例** | [08-使用场景](./08-use-cases-examples.md) |

### 按技术深度查找

| 层次 | 推荐阅读 |
|------|---------|
| **入门** | 00-概览 → 快速开始示例 |
| **进阶** | 01-架构 → 02-LLMs → 03-Chains |
| **高级** | 04-Agents → 06-VectorStores → 07-数据处理 |
| **实战** | 08-使用场景 → 完整项目案例 |

### 按模块查找

```mermaid
graph LR
    START["**开始**"]
    
    subgraph "**核心模块**"
        SCHEMA["**Schema**<br/>01-架构"]
        LLM["**LLMs**<br/>02-LLMs"]
    end
    
    subgraph "**编排层**"
        CHAIN["**Chains**<br/>03-Chains"]
        AGENT["**Agents**<br/>04-Agents"]
    end
    
    subgraph "**支持模块**"
        MEM["**Memory**<br/>05-Memory"]
        VEC["**Vectors**<br/>06-Embeddings"]
        DATA["**Data**<br/>07-数据处理"]
    end
    
    subgraph "**应用**"
        CASE["**Cases**<br/>08-场景案例"]
    end
    
    START --> SCHEMA
    SCHEMA --> LLM
    LLM --> CHAIN
    LLM --> AGENT
    CHAIN --> MEM
    AGENT --> MEM
    CHAIN --> VEC
    VEC --> DATA
    CHAIN --> CASE
    AGENT --> CASE
    
    style START fill:#e1f5ff,stroke:#01579b,stroke-width:3px
    style SCHEMA fill:#ffcdd2,stroke:#b71c1c,stroke-width:2px
    style LLM fill:#e3f2fd,stroke:#1565c0,stroke-width:2px
    style CHAIN fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style AGENT fill:#fff3e0,stroke:#e65100,stroke-width:2px
    style CASE fill:#c8e6c9,stroke:#388e3c,stroke-width:2px
```

## 📊 文档统计

- **总文档数**: 9篇
- **总字数**: 约50,000字
- **代码示例**: 100+个
- **架构图表**: 50+个
- **覆盖模块**: 全部核心模块

## 💡 阅读建议

### 对于新手

1. 先读 **00-概览总结**，了解全貌
2. 跟着 **快速开始** 运行第一个示例
3. 按需深入某个模块（如Chains或Agents）
4. 参考 **08-使用场景** 构建完整应用

### 对于有经验的开发者

1. 快速浏览 **00-概览** 的架构图
2. 直接跳到感兴趣的模块（如04-Agents）
3. 关注 **最佳实践** 和 **性能优化** 章节
4. 查看 **08-使用场景** 的生产部署建议

### 对于架构师

1. 深入阅读 **01-架构与Schema**
2. 关注各模块的 **设计原理** 章节
3. 研究 **模块对比** 和 **选择指南**
4. 参考 **扩展性** 章节了解如何定制

## 🔗 相关资源

### 官方资源

- 📦 **Go Packages**: https://pkg.go.dev/github.com/tmc/langchaingo
- 💻 **GitHub**: https://github.com/tmc/langchaingo
- 📖 **官方文档**: https://tmc.github.io/langchaingo/docs/
- 💬 **Discord社区**: https://discord.gg/t9UbBQs2rG

### 学习资源

- 🎓 **Examples目录**: [GitHub Examples](https://github.com/tmc/langchaingo/tree/main/examples)
- 📝 **博客文章**: 
  - [Using Gemini with LangChainGo](https://eli.thegreenplace.net/2024/using-gemini-models-in-go-with-langchaingo/)
  - [Using Ollama with LangChainGo](https://eli.thegreenplace.net/2023/using-ollama-with-langchaingo/)

### 生态工具

- **Chroma**: 向量数据库 https://www.trychroma.com/
- **Ollama**: 本地LLM https://ollama.ai/
- **LangSmith**: 调试和监控 https://smith.langchain.com/

## 🤝 贡献

发现文档错误或有改进建议？欢迎：

1. 提交 Issue
2. 发起 Pull Request
3. 在 Discord 讨论

## 📝 更新日志

- **2024-11-23**: 创建完整文档系列
  - 9篇深度技术文档
  - 50+架构图表
  - 100+代码示例
  - 覆盖所有核心模块

## ⭐ 开始学习

👉 **推荐从这里开始**: [00-概览总结](./00-overview.md)

---

**Happy Learning!** 🚀

如有疑问，欢迎加入 [Discord社区](https://discord.gg/t9UbBQs2rG) 讨论！

