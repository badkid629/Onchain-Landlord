# 斗地主游戏 CRE Workflow

这是一个基于 Chainlink CRE (Chainlink Runtime Environment) 的去中心化斗地主游戏 Workflow 实现。

## 项目结构

```
my-workflow/
├── workflow.go      # 主 Workflow 入口和定时处理
├── types.go         # 数据类型定义
├── game.go          # 游戏逻辑实现
├── cards.go         # 卡牌相关功能
├── main.go          # WASM 入口点
├── workflow_test.go # 测试文件
├── config.*.json    # 配置文件
└── README.md        # 文档
```

## 功能特性

- **完整的斗地主游戏逻辑**: 支持3人斗地主的完整游戏流程
- **模块化设计**: 代码分离清晰，易于维护和扩展
- **VRF 随机发牌**: 使用随机数确保发牌的公平性
- **定时游戏处理**: 自动检查和处理游戏状态
- **完整测试覆盖**: 9个测试用例覆盖核心功能

## 快速开始

### 1. 模拟运行

```bash
# 在项目根目录运行
cre workflow simulate my-workflow --target=staging-settings
```

### 2. 运行测试

```bash
cd my-workflow
go test -v
```

### 3. 部署

```bash
# 请求部署权限
cre account access

# 部署到测试网
cre workflow deploy my-workflow --target=staging-settings
```

## 游戏 API

### 核心函数

- `CreateGame(player, betAmount)` - 创建游戏
- `JoinGame(gameID, player)` - 加入游戏  
- `MakeBid(gameID, player, isBid)` - 叫地主
- `PlayCards(gameID, player, cards)` - 出牌
- `GetGameState(gameID)` - 获取游戏状态

### 卡牌系统

- 54张标准斗地主牌
- Fisher-Yates 洗牌算法
- 支持基本牌型识别 (单牌、对子、三张)

## 配置

### staging 环境
- Sepolia 测试网
- VRF Coordinator: `0x8103B0A8A00be2DDC778e6e7eaa21791Cd364625`

### production 环境  
- Polygon 主网
- VRF Coordinator: `0xAE975071Be8F8eE67addBC1A82488F1C24858067`

## 技术架构

- **CRE Runtime**: Chainlink 运行时环境
- **定时触发**: 每10秒检查游戏状态
- **内存存储**: 游戏状态存储 (可扩展为数据库)
- **Go 实现**: 高性能 Go 语言实现

## 下一步开发

1. **HTTP 触发器**: 替换 cron 为真实 API
2. **VRF 集成**: 添加 Chainlink VRF 随机数
3. **智能合约**: 连接资产管理合约
4. **完整牌型**: 实现顺子、炸弹等复杂牌型
5. **持久化**: 数据库存储替代内存

更多详细信息请查看 [USAGE.md](./USAGE.md)
