// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/**
 * @title CREGameSettlement
 * @dev 为 CRE Workflow 设计的游戏结算合约
 * 
 * 设计理念：
 * - 只负责最终结算，不管理游戏过程
 * - 接收 CRE Workflow 的结算请求
 * - 管理奖池和奖励分发
 * - 支持多种结算模式
 */
contract CREGameSettlement {
    // 结算记录结构体
    struct Settlement {
        string gameId;           // CRE Workflow 中的游戏 ID
        address[3] players;      // 玩家地址
        address winner;          // 获胜者
        uint256 betAmount;       // 每人下注金额
        uint256 totalPot;        // 总奖池
        uint256 winnerReward;    // 获胜者奖励
        uint256 timestamp;       // 结算时间
        bool settled;            // 是否已结算
    }
    
    // 玩家余额
    mapping(address => uint256) public balances;
    
    // 游戏结算记录
    mapping(string => Settlement) public settlements;
    
    // 已结算的游戏 ID 列表
    string[] public settledGames;
    
    // 授权的 CRE Workflow 地址
    mapping(address => bool) public authorizedWorkflows;
    address public owner;
    
    // 配置
    uint256 public platformFeePercent = 5; // 5% 平台费
    uint256 public winnerRewardPercent = 90; // 90% 给获胜者
    
    // 事件
    event GameSettled(
        string indexed gameId,
        address indexed winner,
        uint256 totalPot,
        uint256 winnerReward,
        uint256 platformFee
    );
    event BalanceDeposited(address indexed player, uint256 amount);
    event BalanceWithdrawn(address indexed player, uint256 amount);
    event WorkflowAuthorized(address indexed workflow);
    event ConfigUpdated(uint256 platformFeePercent, uint256 winnerRewardPercent);
    
    // 修饰符
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner");
        _;
    }
    
    modifier onlyAuthorizedWorkflow() {
        require(authorizedWorkflows[msg.sender], "Only authorized workflow");
        _;
    }
    
    constructor() {
        owner = msg.sender;
    }
    
    /**
     * @dev 授权 CRE Workflow 地址
     */
    function authorizeWorkflow(address _workflow) external onlyOwner {
        authorizedWorkflows[_workflow] = true;
        emit WorkflowAuthorized(_workflow);
    }
    
    /**
     * @dev 撤销 Workflow 授权
     */
    function revokeWorkflow(address _workflow) external onlyOwner {
        authorizedWorkflows[_workflow] = false;
    }
    
    /**
     * @dev 更新配置
     */
    function updateConfig(
        uint256 _platformFeePercent,
        uint256 _winnerRewardPercent
    ) external onlyOwner {
        require(_platformFeePercent + _winnerRewardPercent <= 100, "Invalid percentages");
        platformFeePercent = _platformFeePercent;
        winnerRewardPercent = _winnerRewardPercent;
        emit ConfigUpdated(_platformFeePercent, _winnerRewardPercent);
    }
    
    /**
     * @dev 玩家充值（用于下注）
     */
    function deposit() external payable {
        require(msg.value > 0, "Must deposit something");
        balances[msg.sender] += msg.value;
        emit BalanceDeposited(msg.sender, msg.value);
    }
    
    /**
     * @dev 玩家提现
     * @param _amount 提现金额
     */
    function withdraw(uint256 _amount) external {
        require(balances[msg.sender] >= _amount, "Insufficient balance");
        
        balances[msg.sender] -= _amount;
        payable(msg.sender).transfer(_amount);
        
        emit BalanceWithdrawn(msg.sender, _amount);
    }
    
    /**
     * @dev 锁定玩家下注金额（游戏开始时由 Workflow 调用）
     * @param _gameId 游戏 ID
     * @param _players 玩家地址数组
     * @param _betAmount 每人下注金额
     */
    function lockBets(
        string memory _gameId,
        address[3] memory _players,
        uint256 _betAmount
    ) external onlyAuthorizedWorkflow {
        require(!settlements[_gameId].settled, "Game already settled");
        
        // 检查并锁定每个玩家的下注金额
        for (uint256 i = 0; i < 3; i++) {
            require(balances[_players[i]] >= _betAmount, "Insufficient balance");
            balances[_players[i]] -= _betAmount;
        }
        
        // 创建结算记录（待结算状态）
        settlements[_gameId] = Settlement({
            gameId: _gameId,
            players: _players,
            winner: address(0),
            betAmount: _betAmount,
            totalPot: _betAmount * 3,
            winnerReward: 0,
            timestamp: 0,
            settled: false
        });
    }
    
    /**
     * @dev 结算游戏（由 CRE Workflow 调用）
     * @param _gameId 游戏 ID（来自 CRE Workflow）
     * @param _winner 获胜者地址
     */
    function settleGame(
        string memory _gameId,
        address _winner
    ) external onlyAuthorizedWorkflow {
        Settlement storage settlement = settlements[_gameId];
        require(!settlement.settled, "Already settled");
        require(settlement.totalPot > 0, "Game not initialized");
        
        // 验证获胜者是游戏玩家之一
        bool isValidWinner = false;
        for (uint256 i = 0; i < 3; i++) {
            if (settlement.players[i] == _winner) {
                isValidWinner = true;
                break;
            }
        }
        require(isValidWinner, "Invalid winner");
        
        // 计算奖励分配
        uint256 platformFee = (settlement.totalPot * platformFeePercent) / 100;
        uint256 winnerReward = (settlement.totalPot * winnerRewardPercent) / 100;
        uint256 participationReward = settlement.totalPot - platformFee - winnerReward;
        
        // 分发奖励
        balances[_winner] += winnerReward;
        
        // 给失败者分配参与奖励
        uint256 rewardPerLoser = participationReward / 2;
        for (uint256 i = 0; i < 3; i++) {
            if (settlement.players[i] != _winner) {
                balances[settlement.players[i]] += rewardPerLoser;
            }
        }
        
        // 平台费留在合约中
        balances[owner] += platformFee;
        
        // 更新结算记录
        settlement.winner = _winner;
        settlement.winnerReward = winnerReward;
        settlement.timestamp = block.timestamp;
        settlement.settled = true;
        
        settledGames.push(_gameId);
        
        emit GameSettled(_gameId, _winner, settlement.totalPot, winnerReward, platformFee);
    }
    
    /**
     * @dev 取消游戏并退款（游戏异常时）
     * @param _gameId 游戏 ID
     */
    function cancelGameAndRefund(string memory _gameId) external onlyAuthorizedWorkflow {
        Settlement storage settlement = settlements[_gameId];
        require(!settlement.settled, "Already settled");
        require(settlement.totalPot > 0, "Game not initialized");
        
        // 退还所有玩家的下注金额
        for (uint256 i = 0; i < 3; i++) {
            balances[settlement.players[i]] += settlement.betAmount;
        }
        
        // 标记为已结算（避免重复退款）
        settlement.settled = true;
        settlement.timestamp = block.timestamp;
    }
    
    /**
     * @dev 获取玩家余额
     * @param _player 玩家地址
     */
    function getBalance(address _player) external view returns (uint256) {
        return balances[_player];
    }
    
    /**
     * @dev 获取结算记录
     * @param _gameId 游戏 ID
     */
    function getSettlement(string memory _gameId) external view returns (
        address[3] memory players,
        address winner,
        uint256 totalPot,
        uint256 winnerReward,
        uint256 timestamp,
        bool settled
    ) {
        Settlement storage settlement = settlements[_gameId];
        return (
            settlement.players,
            settlement.winner,
            settlement.totalPot,
            settlement.winnerReward,
            settlement.timestamp,
            settlement.settled
        );
    }
    
    /**
     * @dev 获取已结算游戏总数
     */
    function getTotalSettledGames() external view returns (uint256) {
        return settledGames.length;
    }
    
    /**
     * @dev 获取最近的结算记录
     * @param _count 返回数量
     */
    function getRecentSettlements(uint256 _count) external view returns (string[] memory) {
        uint256 total = settledGames.length;
        uint256 count = _count > total ? total : _count;
        
        string[] memory recent = new string[](count);
        for (uint256 i = 0; i < count; i++) {
            recent[i] = settledGames[total - 1 - i];
        }
        
        return recent;
    }
    
    // 接收 ETH
    receive() external payable {
        balances[msg.sender] += msg.value;
        emit BalanceDeposited(msg.sender, msg.value);
    }
}
