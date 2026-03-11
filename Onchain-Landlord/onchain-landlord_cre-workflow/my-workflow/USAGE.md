# 斗地主 CRE Workflow 使用指南

## 快速开始

### 1. 模拟运行

```bash
# 在项目根目录运行
cre workflow simulate my-workflow --target=staging-settings
```

### 2. 部署到测试网

```bash
# 首先请求部署权限
cre account access

# 部署到测试网
cre workflow deploy my-workflow --target=staging-settings
```

### 3. 部署到生产环境

```bash
cre workflow deploy my-workflow --target=production-settings
```

## 游戏 API 使用示例

### 创建游戏

```javascript
// 模拟 API 调用
const gameResult = await CreateGame("0x123...", "0.01");
console.log("游戏ID:", gameResult.GameID);
```

### 加入游戏

```javascript
const joinResult = await JoinGame("game_123", "0x456...");
console.log("加入结果:", joinResult.Success);
```

### 叫地主

```javascript
const bidResult = await MakeBid("game_123", "0x123...", true);
console.log("叫地主结果:", bidResult.Data);
```

### 出牌

```javascript
const cards = [
  {suit: 0, value: 3},  // 红桃3
  {suit: 1, value: 3}   // 黑桃3
];
const playResult = await PlayCards("game_123", "0x123...", cards);
console.log("出牌结果:", playResult.Success);
```

### 获取游戏状态

```javascript
const stateResult = await GetGameState("game_123");
console.log("游戏状态:", stateResult.Data);
```

## 游戏流程示例

```javascript
// 完整的游戏流程示例
async function playLandlordGame() {
  // 1. 创建游戏
  const game = await CreateGame("0x111...", "0.01");
  const gameId = game.GameID;
  
  // 2. 其他玩家加入
  await JoinGame(gameId, "0x222...");
  await JoinGame(gameId, "0x333...");
  
  // 3. 游戏会自动开始并发牌 (通过定时器检查)
  
  // 4. 叫地主阶段
  await MakeBid(gameId, "0x111...", true);  // 玩家1叫地主
  
  // 5. 出牌阶段
  const cards = [{suit: 0, value: 3}];
  await PlayCards(gameId, "0x111...", cards);
  
  // 6. 获取游戏状态
  const state = await GetGameState(gameId);
  console.log("当前游戏状态:", state.Data);
}
```

## 卡牌表示

### 花色 (Suit)
- 0: 红桃 ♥
- 1: 黑桃 ♠
- 2: 梅花 ♣
- 3: 方块 ♦
- -1: 王 (小王/大王)

### 点数 (Value)
- 3-13: 普通牌 (3, 4, 5, 6, 7, 8, 9, 10, J, Q, K)
- 14: A
- 15: 2
- 16: 小王
- 17: 大王

### 示例卡牌

```javascript
const cards = [
  {suit: 0, value: 3},   // 红桃3
  {suit: 1, value: 13},  // 黑桃K
  {suit: 2, value: 14},  // 梅花A
  {suit: 3, value: 15},  // 方块2
  {suit: -1, value: 16}, // 小王
  {suit: -1, value: 17}  // 大王
];
```

## 牌型识别

当前支持的基本牌型：
- 单牌: 1张牌
- 对子: 2张相同点数的牌
- 三张: 3张相同点数的牌
- 复杂牌型: 其他组合 (顺子、炸弹等)

## 游戏状态

### 游戏阶段 (Phase)
- `waiting`: 等待玩家加入
- `bidding`: 叫地主阶段
- `playing`: 出牌阶段
- `finished`: 游戏结束

### 游戏状态结构

```javascript
{
  "game_id": "game_1773154089_1234",
  "players": ["0x111...", "0x222...", "0x333..."],
  "phase": "playing",
  "current_turn": 0,
  "landlord": "0x111...",
  "player_cards": {
    "0x111...": [...], // 玩家手牌
    "0x222...": [...],
    "0x333...": [...]
  },
  "bottom_cards": [...], // 底牌
  "last_play": {
    "player": "0x111...",
    "cards": [...],
    "card_type": "单牌",
    "timestamp": 1773154089
  },
  "winner": "0x111...", // 获胜者 (游戏结束时)
  "bet_amount": "0.01",
  "created_at": 1773154089
}
```

## 错误处理

常见错误及处理：

```javascript
// 游戏不存在
{
  "success": false,
  "error": "游戏不存在"
}

// 游戏已满
{
  "success": false,
  "error": "游戏已满"
}

// 不是你的回合
{
  "success": false,
  "error": "不是你的回合"
}

// 手牌验证失败
{
  "success": false,
  "error": "手牌验证失败"
}
```

## 监控和调试

### 查看日志

Workflow 运行时会输出详细日志：

```
2026-03-10T22:48:09Z [USER LOG] msg=游戏定时检查
2026-03-10T22:48:09Z [USER LOG] msg=自动开始游戏 game_id=game_123
```

### 测试覆盖

运行完整测试套件：

```bash
cd my-workflow
go test -v -cover
```

## 下一步开发

1. **集成真实的 HTTP 触发器**: 替换 cron 触发器为 HTTP API
2. **添加 VRF 随机数**: 集成 Chainlink VRF 进行真正的随机发牌
3. **智能合约集成**: 连接实际的智能合约进行资产管理
4. **完善牌型识别**: 实现完整的斗地主牌型规则
5. **添加游戏超时**: 实现玩家操作超时机制
6. **持久化存储**: 使用数据库替代内存存储

## 技术支持

- [Chainlink CRE 文档](https://docs.chain.link/cre)
- [CRE SDK Go 文档](https://pkg.go.dev/github.com/smartcontractkit/cre-sdk-go)
- [斗地主游戏规则](https://zh.wikipedia.org/wiki/斗地主)