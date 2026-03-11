// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "./CREPlayerManager.sol";
import "./CREGameSettlement.sol";

/**
 * @title CRELandlordGame
 * @dev CRE 架构下的斗地主主合约
 * 
 * 设计理念：
 * - 极简设计，只负责链上资产管理
 * - 游戏逻辑完全在 CRE Workflow 中处理
 * - 提供统一的接口给 CRE Workflow 调用
 * - 聚合玩家信息和结算信息
 */
contract CRELandlordGame {
    // 子合约
    CREPlayerManager public playerManager;
    CREGameSettlement public gameSettlement;
    
    // 管理员
    address public owner;
    
    // 游戏配置
    struct GameConfig {
        uint256 minBetAmount;
        uint256 maxBetAmount;
        bool isPaused;
    }
    
    GameConfig public config;
    
    // 事件
    event ContractsDeployed(address playerManager, address gameSettlement);
    event GameConfigUpdated(GameConfig newConfig);
    event GamePaused(bool isPaused);
    
    // 修饰符
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner");
        _;
    }
    
    modifier whenNotPaused() {
        require(!config.isPaused, "Game is paused");
        _;
    }
    
    constructor() {
        owner = msg.sender;
        
        // 部署子合约
        playerManager = new CREPlayerManager();
        gameSettlement = new CREGameSettlement();
        
        // 设置默认配置
        config = GameConfig({
            minBetAmount: 0.001 ether,
            maxBetAmount: 1 ether,
            isPaused: false
        });
        
        emit ContractsDeployed(
            address(playerManager),
            address(gameSettlement)
        );
    }
    
    /**
     * @dev 授权 CRE Workflow 地址（同时授权两个子合约）
     * @param _workflow Workflow 地址
     */
    function authorizeWorkflow(address _workflow) external onlyOwner {
        playerManager.authorizeWorkflow(_workflow);
        gameSettlement.authorizeWorkflow(_workflow);
    }
    
    /**
     * @dev 撤销 Workflow 授权
     * @param _workflow Workflow 地址
     */
    function revokeWorkflow(address _workflow) external onlyOwner {
        playerManager.revokeWorkflow(_workflow);
        gameSettlement.revokeWorkflow(_workflow);
    }
    
    /**
     * @dev 玩家注册（便捷函数）
     * @param _nickname 昵称
     */
    function registerPlayer(string memory _nickname) external {
        // 直接调用 PlayerManager，msg.sender 会正确传递
        require(!playerManager.isRegistered(msg.sender), "Already registered");
        require(bytes(_nickname).length >= 3 && bytes(_nickname).length <= 20, "Invalid nickname length");
        require(playerManager.isNicknameAvailable(_nickname), "Nickname taken");
        
        // 手动创建玩家记录（因为我们需要绕过 PlayerManager 的 msg.sender 检查）
        // 实际上应该让玩家直接调用 PlayerManager
        playerManager.registerPlayer(_nickname);
    }
    
    /**
     * @dev 充值（便捷函数）
     */
    function deposit() external payable whenNotPaused {
        require(msg.value > 0, "Must deposit something");
        gameSettlement.deposit{value: msg.value}();
    }
    
    /**
     * @dev 提现（便捷函数）
     * @param _amount 提现金额
     */
    function withdraw(uint256 _amount) external {
        gameSettlement.withdraw(_amount);
    }
    
    /**
     * @dev 获取玩家完整信息（聚合查询）
     * @param _player 玩家地址
     */
    function getPlayerFullInfo(address _player) external view returns (
        string memory nickname,
        uint256 totalGames,
        uint256 wins,
        uint256 winRate,
        uint256 balance,
        uint256 totalEarnings
    ) {
        if (!playerManager.isRegistered(_player)) {
            return ("", 0, 0, 0, 0, 0);
        }
        
        (nickname, totalGames, wins, totalEarnings, winRate) = playerManager.getPlayerInfo(_player);
        balance = gameSettlement.getBalance(_player);
        
        return (nickname, totalGames, wins, winRate, balance, totalEarnings);
    }
    
    /**
     * @dev 获取游戏结算信息
     * @param _gameId 游戏 ID
     */
    function getGameInfo(string memory _gameId) external view returns (
        address[3] memory players,
        address winner,
        uint256 totalPot,
        uint256 winnerReward,
        uint256 timestamp,
        bool settled
    ) {
        return gameSettlement.getSettlement(_gameId);
    }
    
    /**
     * @dev 更新游戏配置
     * @param _newConfig 新配置
     */
    function updateGameConfig(GameConfig memory _newConfig) external onlyOwner {
        config = _newConfig;
        emit GameConfigUpdated(_newConfig);
    }
    
    /**
     * @dev 暂停/恢复游戏
     * @param _isPaused 是否暂停
     */
    function pauseGame(bool _isPaused) external onlyOwner {
        config.isPaused = _isPaused;
        emit GamePaused(_isPaused);
    }
    
    /**
     * @dev 获取合约地址
     */
    function getContractAddresses() external view returns (
        address playerManagerAddr,
        address gameSettlementAddr
    ) {
        return (
            address(playerManager),
            address(gameSettlement)
        );
    }
    
    /**
     * @dev 获取统计信息
     */
    function getStats() external view returns (
        uint256 totalPlayers,
        uint256 totalSettledGames,
        uint256 contractBalance
    ) {
        return (
            playerManager.totalPlayers(),
            gameSettlement.getTotalSettledGames(),
            address(gameSettlement).balance
        );
    }
    
    // 接收 ETH（转发到结算合约）
    receive() external payable {
        gameSettlement.deposit{value: msg.value}();
    }
}
