# 测试网 VRF 免费使用指南

## 🆓 完全免费！

**好消息**: CRE VRF 在所有测试网上都是**完全免费**的！

## 📋 免费获取测试币

### 1. 获取测试 ETH (Sepolia)

**官方 Faucet**:
- [Chainlink Faucet](https://faucets.chain.link/) - 推荐
- [Sepolia Faucet](https://sepoliafaucet.com/)
- [Alchemy Faucet](https://sepoliafaucet.com/)

**使用方法**:
```
1. 访问 https://faucets.chain.link/
2. 连接钱包
3. 选择 Sepolia 网络
4. 点击 "Send request"
5. 等待 1-2 分钟到账
```

### 2. 获取测试 LINK (免费)

**同一个 Faucet**:
```
1. 在 Chainlink Faucet 页面
2. 选择 "LINK" 代币
3. 选择 Sepolia 网络  
4. 点击 "Send request"
5. 获得 20 LINK (足够数百次 VRF 请求)
```

### 3. 获取测试 MATIC (Polygon Mumbai)

**Polygon Faucet**:
```
1. 访问 https://faucet.polygon.technology/
2. 选择 Mumbai 网络
3. 输入钱包地址
4. 获得免费 MATIC
```

## 🔧 VRF 测试网配置

### Sepolia 测试网配置

```javascript
// hardhat.config.js
const VRF_CONFIG_SEPOLIA = {
    coordinator: "0x8103B0A8A00be2DDC778e6e7eaa21791Cd364625",
    gasLane: "0x474e34a077df58807dbe9c96d3c009b23b3c6d0cce433e59bbf5b34f823bc56c", 
    subscriptionId: 0, // 需要创建
    callbackGasLimit: 500000,
    requestConfirmations: 3,
    numWords: 1
};
```

### Polygon Mumbai 配置

```javascript
const VRF_CONFIG_MUMBAI = {
    coordinator: "0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed",
    gasLane: "0x4b09e658ed251bcafeebbc69400383d49f344ace09b9576fe248bb02c003fe9f",
    subscriptionId: 0, // 需要创建
    callbackGasLimit: 500000,
    requestConfirmations: 3,
    numWords: 1
};
```

## 🚀 快速开始 (5分钟设置)

### 步骤 1: 获取测试币

```bash
# 1. 访问 https://faucets.chain.link/
# 2. 连接钱包到 Sepolia
# 3. 获取 ETH 和 LINK
```

### 步骤 2: 创建 VRF 订阅

```bash
# 1. 访问 https://vrf.chain.link/
# 2. 连接钱包到 Sepolia
# 3. 点击 "Create Subscription"
# 4. 记录 Subscription ID
```

### 步骤 3: 充值订阅

```bash
# 在 VRF 管理页面:
# 1. 选择你的订阅
# 2. 点击 "Add funds"  
# 3. 充值 5-10 LINK (足够测试)
```

### 步骤 4: 部署合约

```bash
# 更新 scripts/deployVRF.js 中的 subscriptionId
const subscriptionId = "YOUR_SUBSCRIPTION_ID";

# 部署到 Sepolia
npm run deploy:vrf:sepolia
```

### 步骤 5: 添加消费者

```bash
# 在 VRF 管理页面:
# 1. 选择你的订阅
# 2. 点击 "Add consumer"
# 3. 输入合约地址
```

## 💰 成本对比

### 测试网 (完全免费)

| 操作 | Sepolia | Mumbai | 成本 |
|------|---------|---------|------|
| VRF 请求 | 0.25 测试 LINK | 0.0001 测试 LINK | **$0** |
| Gas 费用 | ~300k 测试 gas | ~300k 测试 gas | **$0** |
| 总计 | **免费** | **免费** | **$0** |

### 主网 (实际成本)

| 操作 | Ethereum | Polygon | 成本 |
|------|----------|---------|------|
| VRF 请求 | ~2 LINK | ~0.0001 LINK | $2-20 |
| Gas 费用 | ~$10-50 | ~$0.01 | $0.01-50 |
| 总计 | **$12-70** | **$2-20** | 实际费用 |

## 🧪 测试 VRF 功能

### 创建测试脚本

```javascript
// scripts/testVRF.js
async function main() {
    const [deployer] = await ethers.getSigners();
    
    // 连接到已部署的合约
    const vrfGame = await ethers.getContractAt(
        "VRFCardGame", 
        "YOUR_CONTRACT_ADDRESS"
    );
    
    console.log("🎲 测试 VRF 随机数生成...");
    
    // 请求随机数
    const tx = await vrfGame.initializeGame(1, [
        deployer.address,
        deployer.address, 
        deployer.address
    ]);
    
    console.log("📤 VRF 请求已发送:", tx.hash);
    
    // 等待回调
    console.log("⏳ 等待 Chainlink 节点响应...");
    
    // 监听事件
    vrfGame.on("RandomnessReceived", (roomId, randomness) => {
        console.log("✅ 收到随机数!");
        console.log("房间 ID:", roomId.toString());
        console.log("随机数:", randomness.toString());
    });
}

main().catch(console.error);
```

### 运行测试

```bash
# 运行 VRF 测试
npx hardhat run scripts/testVRF.js --network sepolia

# 预期输出:
# 🎲 测试 VRF 随机数生成...
# 📤 VRF 请求已发送: 0x...
# ⏳ 等待 Chainlink 节点响应...
# ✅ 收到随机数!
# 房间 ID: 1
# 随机数: 12345678901234567890
```

## 🔍 监控和调试

### 检查订阅状态

```javascript
// scripts/checkSubscription.js
async function checkSubscription() {
    const coordinator = await ethers.getContractAt(
        "VRFCoordinatorV2Interface",
        "0x8103B0A8A00be2DDC778e6e7eaa21791Cd364625" // Sepolia
    );
    
    const subscriptionId = "YOUR_SUBSCRIPTION_ID";
    
    try {
        const subscription = await coordinator.getSubscription(subscriptionId);
        
        console.log("📊 订阅状态:");
        console.log("余额:", ethers.formatEther(subscription.balance), "LINK");
        console.log("消费者数量:", subscription.consumers.length);
        console.log("消费者地址:", subscription.consumers);
        
    } catch (error) {
        console.error("❌ 订阅不存在或无权限");
    }
}
```

### 常见问题排查

```bash
# 问题 1: VRF 回调未执行
# 解决: 检查订阅余额和消费者列表

# 问题 2: Gas 不足错误  
# 解决: 增加 callbackGasLimit 到 500000

# 问题 3: 请求超时
# 解决: 检查网络连接和节点状态
```

## 📈 性能优化

### 批量请求优化

```solidity
// ✅ 一次请求多个随机数
function initMultipleGames(uint256[] memory roomIds) external {
    uint256 requestId = requestRandomWords(
        gasLane,
        subscriptionId, 
        requestConfirmations,
        callbackGasLimit,
        uint32(roomIds.length) // 请求多个随机数
    );
    
    // 保存房间 ID 映射
    for (uint i = 0; i < roomIds.length; i++) {
        vrfRequests[requestId][i] = roomIds[i];
    }
}
```

### 使用种子派生

```solidity
// ✅ 从一个随机数派生多个值
function _dealCards(uint256 _seed) internal {
    uint256 randomness = _seed;
    
    for (uint i = 0; i < 54; i++) {
        randomness = uint256(keccak256(abi.encode(randomness, i)));
        // 使用 randomness 进行发牌
    }
}
```

## 🎯 最佳实践

### 1. 异步处理

```solidity
enum GamePhase {
    Waiting,      // 等待玩家
    Initializing, // 等待 VRF 随机数
    Bidding,      // 叫地主阶段  
    Playing,      // 出牌阶段
    Finished      // 游戏结束
}
```

### 2. 超时保护

```solidity
uint256 constant VRF_TIMEOUT = 10 minutes;

function cancelStuckGame(uint256 roomId) external {
    GameState storage game = games[roomId];
    require(game.phase == GamePhase.Initializing);
    require(block.timestamp > game.lastUpdate + VRF_TIMEOUT);
    
    // 退款并重置游戏
    _refundAndReset(roomId);
}
```

### 3. 事件监听

```solidity
event VRFRequested(uint256 indexed roomId, uint256 indexed requestId);
event VRFFulfilled(uint256 indexed roomId, uint256 randomness);
event VRFTimeout(uint256 indexed roomId);
```

## 🔗 有用链接

### 官方资源
- [Chainlink VRF 文档](https://docs.chain.link/vrf/v2/introduction)
- [VRF 订阅管理](https://vrf.chain.link/)
- [测试网 Faucet](https://faucets.chain.link/)

### 网络配置
- [Sepolia 网络信息](https://chainlist.org/chain/11155111)
- [Mumbai 网络信息](https://chainlist.org/chain/80001)

### 工具
- [VRF 成本计算器](https://docs.chain.link/vrf/v2/estimating-costs)
- [Gas 追踪器](https://etherscan.io/gastracker)

## 🎉 总结

### ✅ 测试网优势
- **完全免费** - 无任何实际成本
- **快速获取** - 5分钟即可开始测试
- **真实环境** - 与主网完全相同的 VRF 功能
- **无限测试** - 可以无限次测试和调试

### 🚀 开发建议
1. **先在测试网完成所有开发和测试**
2. **确保功能完全正常后再部署主网**
3. **使用测试网进行压力测试和边界测试**
4. **在测试网上验证 Gas 优化效果**

**开始免费测试 VRF 功能吧！** 🎲