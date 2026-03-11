# Chainlink VRF 集成指南

## 什么是 Chainlink VRF？

**VRF (Verifiable Random Function)** 是一个可验证的随机数生成服务，专为区块链智能合约设计。

## 为什么需要 VRF？

### 问题：区块链上的随机数困境

在区块链上生成真正的随机数非常困难：

```solidity
// ❌ 不安全的随机数生成
uint256 random = uint256(keccak256(abi.encodePacked(
    block.timestamp,    // 可预测
    block.prevrandao,   // 矿工可影响
    msg.sender
)));
```

**存在的问题：**

1. **可预测性** 
   - `block.timestamp` 可以被预测
   - 攻击者可以在交易前计算结果

2. **可操纵性**
   - 矿工可以选择性地不打包对自己不利的交易
   - 矿工可以影响 `block.prevrandao`

3. **重放攻击**
   - 玩家可以多次尝试，直到获得有利结果
   - 可以通过模拟交易来预测结果

### 解决方案：Chainlink VRF

```
✅ 可验证    - 使用密码学证明验证随机数
✅ 不可预测  - 在请求时无法预知结果
✅ 防篡改    - 任何人都无法操纵
✅ 公平性    - 所有参与者机会均等
```

## VRF 工作流程

```
┌─────────────┐
│  1. 请求    │  合约调用 requestRandomWords()
│  随机数     │  
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  2. 链下    │  Chainlink 节点生成随机数
│  生成       │  使用私钥创建密码学证明
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  3. 返回    │  节点调用 fulfillRandomWords()
│  + 验证     │  合约验证证明的有效性
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  4. 使用    │  合约使用验证过的随机数
│  随机数     │  进行游戏逻辑（发牌等）
└─────────────┘
```

## 代码对比

### 旧方式（不安全）

```solidity
function _dealCards(uint256 _roomId) internal {
    // ❌ 使用可预测的伪随机数
    uint256 randomIndex = uint256(keccak256(abi.encodePacked(
        block.timestamp,
        block.prevrandao,
        _roomId
    ))) % 54;
    
    // 发牌逻辑...
}
```

### 新方式（使用 VRF）

```solidity
// 1. 请求随机数
function initializeGame(uint256 _roomId, address[3] memory _players) external {
    // 请求随机数
    uint256 requestId = i_vrfCoordinator.requestRandomWords(
        i_gasLane,              // Gas lane
        i_subscriptionId,       // 订阅 ID
        REQUEST_CONFIRMATIONS,  // 确认数
        i_callbackGasLimit,     // 回调 gas 限制
        NUM_WORDS               // 随机数数量
    );
    
    vrfRequests[requestId] = _roomId;
    emit GameInitializing(_roomId, _players, requestId);
}

// 2. 接收随机数（自动回调）
function fulfillRandomWords(
    uint256 requestId,
    uint256[] memory randomWords
) internal override {
    uint256 roomId = vrfRequests[requestId];
    
    // ✅ 使用真随机数发牌
    _dealCards(roomId, randomWords[0]);
    
    emit RandomnessReceived(roomId, randomWords[0]);
}
```

## 如何使用

### 1. 安装依赖

```bash
npm install @chainlink/contracts
```

### 2. 获取 VRF 配置

访问 [Chainlink VRF](https://vrf.chain.link/) 获取：

- **VRF Coordinator 地址** - 不同网络有不同地址
- **订阅 ID** - 创建订阅并充值 LINK
- **Gas Lane (Key Hash)** - 选择合适的 gas lane
- **Callback Gas Limit** - 设置回调函数的 gas 限制

### 3. 网络配置

#### Sepolia 测试网

```javascript
const VRF_CONFIG = {
    coordinator: "0x8103B0A8A00be2DDC778e6e7eaa21791Cd364625",
    gasLane: "0x474e34a077df58807dbe9c96d3c009b23b3c6d0cce433e59bbf5b34f823bc56c",
    subscriptionId: "YOUR_SUBSCRIPTION_ID", // 需要创建
    callbackGasLimit: 500000
};
```

#### Polygon Mainnet

```javascript
const VRF_CONFIG = {
    coordinator: "0xAE975071Be8F8eE67addBC1A82488F1C24858067",
    gasLane: "0xcc294a196eeeb44da2888d17c0625cc88d70d9760a69d58d853ba6581a9ab0cd",
    subscriptionId: "YOUR_SUBSCRIPTION_ID",
    callbackGasLimit: 500000
};
```

### 4. 部署合约

```javascript
const VRFCardGame = await ethers.getContractFactory("VRFCardGame");
const vrfCardGame = await VRFCardGame.deploy(
    VRF_CONFIG.coordinator,
    VRF_CONFIG.subscriptionId,
    VRF_CONFIG.gasLane,
    VRF_CONFIG.callbackGasLimit
);
```

### 5. 创建并充值订阅

1. 访问 [VRF Subscription Manager](https://vrf.chain.link/)
2. 创建新订阅
3. 充值 LINK 代币（测试网可以从 [Faucet](https://faucets.chain.link/) 获取）
4. 添加合约地址为消费者

## 成本分析

### Gas 成本

- **请求随机数**: ~100,000 gas
- **接收回调**: ~200,000 - 500,000 gas（取决于回调逻辑）
- **总计**: ~300,000 - 600,000 gas

### LINK 代币成本

每次请求需要支付 LINK：
- **Sepolia 测试网**: ~0.25 LINK
- **Polygon 主网**: ~0.0001 LINK
- **Ethereum 主网**: ~2 LINK

## 优化建议

### 1. 批量处理

```solidity
// ❌ 每个游戏请求一次
function initGame1() { requestRandomWords(); }
function initGame2() { requestRandomWords(); }

// ✅ 一次请求多个随机数
function initMultipleGames() {
    requestRandomWords(NUM_WORDS = 10); // 一次获取10个随机数
}
```

### 2. 使用单个随机数作为种子

```solidity
// ✅ 只请求一个随机数，然后派生更多
function _dealCards(uint256 _randomSeed) internal {
    uint256 randomness = _randomSeed;
    
    for (uint8 i = 0; i < 54; i++) {
        // 从种子派生新的随机数
        randomness = uint256(keccak256(abi.encode(randomness, i)));
        uint256 randomIndex = randomness % (i + 1);
        // 使用 randomIndex...
    }
}
```

### 3. 异步处理

```solidity
// 游戏状态：Initializing → Bidding → Playing
enum GamePhase {
    Initializing,  // 等待随机数
    Bidding,       // 可以开始游戏
    Playing,
    Finished
}
```

## 安全注意事项

### ✅ 正确做法

1. **验证请求来源**
```solidity
function fulfillRandomWords(uint256 requestId, uint256[] memory randomWords) 
    internal override {
    require(vrfRequests[requestId] != 0, "Invalid request");
    // 处理随机数...
}
```

2. **保存随机数种子**
```solidity
game.randomSeed = randomWords[0]; // 保存以便审计
```

3. **设置合理的确认数**
```solidity
uint16 constant REQUEST_CONFIRMATIONS = 3; // 3个区块确认
```

### ❌ 错误做法

1. **不要在回调中执行复杂逻辑**
```solidity
// ❌ 可能超出 gas 限制
function fulfillRandomWords(...) internal override {
    _dealCards();
    _startGame();
    _processAllPlayers();
    _calculateRewards();
}
```

2. **不要忽略失败情况**
```solidity
// ❌ 没有超时处理
// 如果 VRF 失败，游戏会永远卡在 Initializing 状态
```

## 测试

### 本地测试（使用 Mock）

```javascript
// 部署 Mock VRF Coordinator
const VRFCoordinatorV2Mock = await ethers.getContractFactory(
    "VRFCoordinatorV2Mock"
);
const vrfCoordinator = await VRFCoordinatorV2Mock.deploy(
    100000000000000000, // base fee
    1000000000          // gas price
);

// 创建订阅
const tx = await vrfCoordinator.createSubscription();
const receipt = await tx.wait();
const subscriptionId = receipt.events[0].args.subId;

// 充值订阅
await vrfCoordinator.fundSubscription(
    subscriptionId,
    ethers.parseEther("100")
);
```

### 手动触发回调（测试用）

```javascript
// 请求随机数
await vrfCardGame.initializeGame(roomId, players);

// 手动触发回调（仅测试网）
await vrfCoordinator.fulfillRandomWords(requestId, vrfCardGame.address);
```

## 故障排除

### 问题 1: 回调未被调用

**原因：**
- 订阅余额不足
- 合约未添加为消费者
- Gas limit 设置过低

**解决：**
```bash
# 检查订阅状态
npx hardhat run scripts/checkSubscription.js

# 充值订阅
npx hardhat run scripts/fundSubscription.js

# 添加消费者
npx hardhat run scripts/addConsumer.js
```

### 问题 2: Gas 不足

**解决：**
```solidity
// 增加 callback gas limit
uint32 constant CALLBACK_GAS_LIMIT = 500000; // 从 200000 增加到 500000
```

### 问题 3: 请求超时

**解决：**
```solidity
// 添加超时机制
uint256 constant REQUEST_TIMEOUT = 10 minutes;

function cancelStuckGame(uint256 _roomId) external {
    GameState storage game = games[_roomId];
    require(game.phase == GamePhase.Initializing, "Not initializing");
    require(
        block.timestamp > game.lastPlayTime + REQUEST_TIMEOUT,
        "Not timed out yet"
    );
    
    // 退款并取消游戏
    _refundPlayers(_roomId);
}
```

## 总结

### VRF 的优势
✅ 真正的随机性
✅ 可验证和透明
✅ 防止作弊
✅ 行业标准

### VRF 的成本
💰 需要 LINK 代币
⏱️ 异步处理（需要等待）
⛽ 额外的 Gas 成本

### 适用场景
- 🎲 游戏发牌、抽奖
- 🎁 NFT 随机属性
- 🏆 公平的奖励分配
- 🎯 任何需要随机性的场景

## 参考资源

- [Chainlink VRF 官方文档](https://docs.chain.link/vrf/v2/introduction)
- [VRF 订阅管理](https://vrf.chain.link/)
- [测试网 LINK Faucet](https://faucets.chain.link/)
- [VRF 最佳实践](https://docs.chain.link/vrf/v2/best-practices)