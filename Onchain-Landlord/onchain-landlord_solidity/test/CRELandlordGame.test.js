const { expect } = require("chai");
const { ethers } = require("hardhat");

describe("CRE 架构 - 链上斗地主合约测试", function () {
  let creLandlordGame, playerManager, gameSettlement;
  let owner, player1, player2, player3, workflow;
  let betAmount;

  beforeEach(async function () {
    [owner, player1, player2, player3, workflow] = await ethers.getSigners();
    betAmount = ethers.parseEther("0.01");

    // 部署主合约
    const CRELandlordGame = await ethers.getContractFactory("CRELandlordGame");
    creLandlordGame = await CRELandlordGame.deploy();
    await creLandlordGame.waitForDeployment();

    // 获取子合约
    const addresses = await creLandlordGame.getContractAddresses();
    playerManager = await ethers.getContractAt("CREPlayerManager", addresses.playerManagerAddr);
    gameSettlement = await ethers.getContractAt("CREGameSettlement", addresses.gameSettlementAddr);

    // 授权 workflow 地址
    await creLandlordGame.authorizeWorkflow(workflow.address);
  });

  describe("合约部署", function () {
    it("应该正确部署所有合约", async function () {
      expect(await creLandlordGame.owner()).to.equal(owner.address);

      const addresses = await creLandlordGame.getContractAddresses();
      expect(addresses.playerManagerAddr).to.not.equal(ethers.ZeroAddress);
      expect(addresses.gameSettlementAddr).to.not.equal(ethers.ZeroAddress);
    });

    it("应该正确授权 workflow", async function () {
      expect(await playerManager.authorizedWorkflows(workflow.address)).to.be.true;
      expect(await gameSettlement.authorizedWorkflows(workflow.address)).to.be.true;
    });
  });

  describe("玩家管理", function () {
    it("应该允许玩家注册", async function () {
      // 直接调用 PlayerManager
      await playerManager.connect(player1).registerPlayer("Player1");

      expect(await playerManager.isRegistered(player1.address)).to.be.true;

      const info = await creLandlordGame.getPlayerFullInfo(player1.address);
      expect(info.nickname).to.equal("Player1");
    });

    it("不应该允许重复昵称", async function () {
      await playerManager.connect(player1).registerPlayer("Player1");

      await expect(
        playerManager.connect(player2).registerPlayer("Player1")
      ).to.be.revertedWith("Nickname taken");
    });

    it("应该正确更新玩家统计（通过 workflow）", async function () {
      await playerManager.connect(player1).registerPlayer("Player1");

      // Workflow 更新统计
      await playerManager.connect(workflow).updatePlayerStats(
        player1.address,
        true, // 获胜
        ethers.parseEther("0.03") // 收益
      );

      const info = await creLandlordGame.getPlayerFullInfo(player1.address);
      expect(info.totalGames).to.equal(1);
      expect(info.wins).to.equal(1);
      expect(info.winRate).to.equal(100);
    });
  });

  describe("充值和提现", function () {
    beforeEach(async function () {
      await playerManager.connect(player1).registerPlayer("Player1");
    });

    it("应该允许玩家充值", async function () {
      const depositAmount = ethers.parseEther("0.1");

      // 直接调用 gameSettlement
      await gameSettlement.connect(player1).deposit({ value: depositAmount });

      const balance = await gameSettlement.getBalance(player1.address);
      expect(balance).to.equal(depositAmount);
    });

    it("应该允许玩家提现", async function () {
      const depositAmount = ethers.parseEther("0.1");
      const withdrawAmount = ethers.parseEther("0.05");

      await gameSettlement.connect(player1).deposit({ value: depositAmount });
      await gameSettlement.connect(player1).withdraw(withdrawAmount);

      const balance = await gameSettlement.getBalance(player1.address);
      expect(balance).to.equal(depositAmount - withdrawAmount);
    });

    it("不应该允许提现超过余额", async function () {
      const depositAmount = ethers.parseEther("0.1");
      const withdrawAmount = ethers.parseEther("0.2");

      await gameSettlement.connect(player1).deposit({ value: depositAmount });

      await expect(
        gameSettlement.connect(player1).withdraw(withdrawAmount)
      ).to.be.revertedWith("Insufficient balance");
    });
  });

  describe("游戏结算流程", function () {
    beforeEach(async function () {
      // 注册三个玩家
      await playerManager.connect(player1).registerPlayer("Player1");
      await playerManager.connect(player2).registerPlayer("Player2");
      await playerManager.connect(player3).registerPlayer("Player3");

      // 每个玩家充值
      await gameSettlement.connect(player1).deposit({ value: betAmount });
      await gameSettlement.connect(player2).deposit({ value: betAmount });
      await gameSettlement.connect(player3).deposit({ value: betAmount });
    });

    it("应该正确锁定下注金额", async function () {
      const gameId = "game-001";
      const players = [player1.address, player2.address, player3.address];

      // Workflow 锁定下注
      await gameSettlement.connect(workflow).lockBets(gameId, players, betAmount);

      // 检查余额被扣除
      expect(await gameSettlement.getBalance(player1.address)).to.equal(0);
      expect(await gameSettlement.getBalance(player2.address)).to.equal(0);
      expect(await gameSettlement.getBalance(player3.address)).to.equal(0);
    });

    it("应该正确结算游戏", async function () {
      const gameId = "game-001";
      const players = [player1.address, player2.address, player3.address];

      // 锁定下注
      await gameSettlement.connect(workflow).lockBets(gameId, players, betAmount);

      // 结算游戏（player1 获胜）
      await gameSettlement.connect(workflow).settleGame(gameId, player1.address);

      // 检查结算记录
      const settlement = await creLandlordGame.getGameInfo(gameId);
      expect(settlement.winner).to.equal(player1.address);
      expect(settlement.settled).to.be.true;

      // 检查获胜者余额增加
      const winnerBalance = await gameSettlement.getBalance(player1.address);
      expect(winnerBalance).to.be.gt(0);
    });

    it("应该正确分配奖励", async function () {
      const gameId = "game-001";
      const players = [player1.address, player2.address, player3.address];

      await gameSettlement.connect(workflow).lockBets(gameId, players, betAmount);
      await gameSettlement.connect(workflow).settleGame(gameId, player1.address);

      const totalPot = betAmount * 3n;
      const winnerBalance = await gameSettlement.getBalance(player1.address);

      // 获胜者应该得到 90% 的奖池
      const expectedWinnerReward = (totalPot * 90n) / 100n;
      expect(winnerBalance).to.equal(expectedWinnerReward);

      // 失败者应该得到参与奖励
      const loserBalance = await gameSettlement.getBalance(player2.address);
      expect(loserBalance).to.be.gt(0);
    });

    it("应该正确取消游戏并退款", async function () {
      const gameId = "game-001";
      const players = [player1.address, player2.address, player3.address];

      await gameSettlement.connect(workflow).lockBets(gameId, players, betAmount);

      // 取消游戏
      await gameSettlement.connect(workflow).cancelGameAndRefund(gameId);

      // 检查所有玩家都收到退款
      expect(await gameSettlement.getBalance(player1.address)).to.equal(betAmount);
      expect(await gameSettlement.getBalance(player2.address)).to.equal(betAmount);
      expect(await gameSettlement.getBalance(player3.address)).to.equal(betAmount);
    });

    it("不应该允许重复结算", async function () {
      const gameId = "game-001";
      const players = [player1.address, player2.address, player3.address];

      await gameSettlement.connect(workflow).lockBets(gameId, players, betAmount);
      await gameSettlement.connect(workflow).settleGame(gameId, player1.address);

      await expect(
        gameSettlement.connect(workflow).settleGame(gameId, player1.address)
      ).to.be.revertedWith("Already settled");
    });
  });

  describe("统计信息", function () {
    it("应该正确返回统计信息", async function () {
      await playerManager.connect(player1).registerPlayer("Player1");
      await playerManager.connect(player2).registerPlayer("Player2");

      const stats = await creLandlordGame.getStats();
      expect(stats.totalPlayers).to.equal(2);
      expect(stats.totalSettledGames).to.equal(0);
    });

    it("应该正确聚合玩家信息", async function () {
      await playerManager.connect(player1).registerPlayer("Player1");
      await gameSettlement.connect(player1).deposit({ value: betAmount });

      const info = await creLandlordGame.getPlayerFullInfo(player1.address);
      expect(info.nickname).to.equal("Player1");
      expect(info.balance).to.equal(betAmount);
      expect(info.totalGames).to.equal(0);
    });
  });

  describe("权限控制", function () {
    it("只有 workflow 可以锁定下注", async function () {
      const gameId = "game-001";
      const players = [player1.address, player2.address, player3.address];

      await expect(
        gameSettlement.connect(player1).lockBets(gameId, players, betAmount)
      ).to.be.revertedWith("Only authorized workflow");
    });

    it("只有 workflow 可以结算游戏", async function () {
      const gameId = "game-001";

      await expect(
        gameSettlement.connect(player1).settleGame(gameId, player1.address)
      ).to.be.revertedWith("Only authorized workflow");
    });

    it("只有 owner 可以授权 workflow", async function () {
      await expect(
        creLandlordGame.connect(player1).authorizeWorkflow(player2.address)
      ).to.be.revertedWith("Only owner");
    });
  });
});
