const hre = require("hardhat");

async function main() {
  console.log("🚀 开始部署 CRE 架构的链上斗地主合约...\n");

  const [deployer] = await hre.ethers.getSigners();
  console.log("部署账户:", deployer.address);
  console.log("账户余额:", hre.ethers.formatEther(await hre.ethers.provider.getBalance(deployer.address)), "ETH\n");

  // 部署主合约
  console.log("📦 部署 CRELandlordGame 主合约...");
  const CRELandlordGame = await hre.ethers.getContractFactory("CRELandlordGame");
  const creLandlordGame = await CRELandlordGame.deploy();
  await creLandlordGame.waitForDeployment();

  const mainContractAddress = await creLandlordGame.getAddress();
  console.log("✅ CRELandlordGame 部署成功:", mainContractAddress);

  // 获取子合约地址
  const addresses = await creLandlordGame.getContractAddresses();
  console.log("\n📋 子合约地址:");
  console.log("  - CREPlayerManager:", addresses.playerManagerAddr);
  console.log("  - CREGameSettlement:", addresses.gameSettlementAddr);

  // 验证配置
  console.log("\n⚙️  游戏配置:");
  const config = await creLandlordGame.config();
  console.log("  - 最小下注:", hre.ethers.formatEther(config.minBetAmount), "ETH");
  console.log("  - 最大下注:", hre.ethers.formatEther(config.maxBetAmount), "ETH");
  console.log("  - 游戏状态:", config.isPaused ? "暂停" : "运行中");

  // 保存部署信息
  const deploymentInfo = {
    network: hre.network.name,
    deployer: deployer.address,
    timestamp: new Date().toISOString(),
    contracts: {
      CRELandlordGame: mainContractAddress,
      CREPlayerManager: addresses.playerManagerAddr,
      CREGameSettlement: addresses.gameSettlementAddr
    },
    config: {
      minBetAmount: config.minBetAmount.toString(),
      maxBetAmount: config.maxBetAmount.toString(),
      isPaused: config.isPaused
    }
  };

  console.log("\n📄 部署信息:");
  console.log(JSON.stringify(deploymentInfo, null, 2));

  // 重要提示
  console.log("\n" + "=".repeat(60));
  console.log("🎯 下一步操作:");
  console.log("=".repeat(60));
  console.log("\n1. 授权 CRE Workflow 地址:");
  console.log("   await creLandlordGame.authorizeWorkflow(WORKFLOW_ADDRESS)");
  console.log("\n2. 在 CRE Workflow 中配置合约地址:");
  console.log("   - PlayerManager:", addresses.playerManagerAddr);
  console.log("   - GameSettlement:", addresses.gameSettlementAddr);
  console.log("\n3. 测试流程:");
  console.log("   a. 玩家注册: registerPlayer(nickname)");
  console.log("   b. 充值: deposit() with ETH");
  console.log("   c. CRE Workflow 锁定下注: lockBets()");
  console.log("   d. 游戏进行（在 CRE Workflow 中）");
  console.log("   e. CRE Workflow 结算: settleGame()");
  console.log("   f. 玩家提现: withdraw(amount)");
  console.log("\n" + "=".repeat(60));

  // 如果在测试网，等待确认后验证合约
  if (hre.network.name !== "hardhat" && hre.network.name !== "localhost") {
    console.log("\n⏳ 等待区块确认...");
    await creLandlordGame.deploymentTransaction().wait(5);
    console.log("✅ 确认完成!");

    if (process.env.ETHERSCAN_API_KEY) {
      console.log("\n🔍 开始验证合约...");
      try {
        await hre.run("verify:verify", {
          address: mainContractAddress,
          constructorArguments: [],
        });
        console.log("✅ 合约验证成功!");
      } catch (error) {
        console.log("❌ 合约验证失败:", error.message);
      }
    }
  }

  return deploymentInfo;
}

main()
  .then((deploymentInfo) => {
    console.log("\n🎉 部署成功完成!");
    console.log("\n💡 提示: 保存部署信息到文件以便后续使用");
    process.exit(0);
  })
  .catch((error) => {
    console.error("\n❌ 部署失败:", error);
    process.exit(1);
  });
