// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

/**
 * @title CREPlayerManager
 * @dev 为 CRE Workflow 设计的玩家管理合约
 * 
 * 设计理念：
 * - 极简设计，只存储必要的链上数据
 * - 游戏逻辑在 CRE Workflow 中处理
 * - 只负责玩家身份和统计数据
 */
contract CREPlayerManager {
    // 玩家信息结构体（精简版）
    struct Player {
        address playerAddress;
        string nickname;
        uint256 totalGames;
        uint256 wins;
        uint256 totalEarnings;
        uint256 registeredAt;
        bool isActive;
    }
    
    // 状态变量
    mapping(address => Player) public players;
    mapping(string => address) public nicknameToAddress;
    mapping(address => bool) public isRegistered;
    
    uint256 public totalPlayers;
    
    // 授权的 CRE Workflow 地址
    mapping(address => bool) public authorizedWorkflows;
    address public owner;
    
    // 事件
    event PlayerRegistered(address indexed player, string nickname);
    event NicknameChanged(address indexed player, string oldNickname, string newNickname);
    event StatsUpdated(address indexed player, uint256 totalGames, uint256 wins, uint256 earnings);
    event WorkflowAuthorized(address indexed workflow);
    event WorkflowRevoked(address indexed workflow);
    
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
     * @param _workflow Workflow 地址
     */
    function authorizeWorkflow(address _workflow) external onlyOwner {
        authorizedWorkflows[_workflow] = true;
        emit WorkflowAuthorized(_workflow);
    }
    
    /**
     * @dev 撤销 Workflow 授权
     * @param _workflow Workflow 地址
     */
    function revokeWorkflow(address _workflow) external onlyOwner {
        authorizedWorkflows[_workflow] = false;
        emit WorkflowRevoked(_workflow);
    }
    
    /**
     * @dev 玩家注册（可以由玩家直接调用或通过 Workflow）
     * @param _nickname 昵称
     */
    function registerPlayer(string memory _nickname) external {
        require(!isRegistered[msg.sender], "Already registered");
        require(bytes(_nickname).length >= 3 && bytes(_nickname).length <= 20, "Invalid nickname length");
        require(nicknameToAddress[_nickname] == address(0), "Nickname taken");
        
        players[msg.sender] = Player({
            playerAddress: msg.sender,
            nickname: _nickname,
            totalGames: 0,
            wins: 0,
            totalEarnings: 0,
            registeredAt: block.timestamp,
            isActive: true
        });
        
        nicknameToAddress[_nickname] = msg.sender;
        isRegistered[msg.sender] = true;
        totalPlayers++;
        
        emit PlayerRegistered(msg.sender, _nickname);
    }
    
    /**
     * @dev 更新玩家统计（只能由授权的 Workflow 调用）
     * @param _player 玩家地址
     * @param _won 是否获胜
     * @param _earnings 收益金额
     */
    function updatePlayerStats(
        address _player,
        bool _won,
        uint256 _earnings
    ) external onlyAuthorizedWorkflow {
        require(isRegistered[_player], "Player not registered");
        
        Player storage player = players[_player];
        player.totalGames++;
        
        if (_won) {
            player.wins++;
            player.totalEarnings += _earnings;
        }
        
        emit StatsUpdated(_player, player.totalGames, player.wins, player.totalEarnings);
    }
    
    /**
     * @dev 批量更新玩家统计（游戏结束时）
     * @param _players 玩家地址数组
     * @param _winner 获胜者地址
     * @param _earnings 收益金额
     */
    function batchUpdateStats(
        address[] memory _players,
        address _winner,
        uint256 _earnings
    ) external onlyAuthorizedWorkflow {
        for (uint256 i = 0; i < _players.length; i++) {
            require(isRegistered[_players[i]], "Player not registered");
            
            bool won = (_players[i] == _winner);
            Player storage player = players[_players[i]];
            player.totalGames++;
            
            if (won) {
                player.wins++;
                player.totalEarnings += _earnings;
            }
            
            emit StatsUpdated(_players[i], player.totalGames, player.wins, player.totalEarnings);
        }
    }
    
    /**
     * @dev 获取玩家信息
     * @param _player 玩家地址
     */
    function getPlayerInfo(address _player) external view returns (
        string memory nickname,
        uint256 totalGames,
        uint256 wins,
        uint256 totalEarnings,
        uint256 winRate
    ) {
        require(isRegistered[_player], "Player not registered");
        Player storage player = players[_player];
        
        uint256 rate = player.totalGames > 0 ? (player.wins * 100) / player.totalGames : 0;
        
        return (
            player.nickname,
            player.totalGames,
            player.wins,
            player.totalEarnings,
            rate
        );
    }
    
    /**
     * @dev 检查昵称是否可用
     * @param _nickname 昵称
     */
    function isNicknameAvailable(string memory _nickname) external view returns (bool) {
        return nicknameToAddress[_nickname] == address(0);
    }
    
    /**
     * @dev 通过昵称获取玩家地址
     * @param _nickname 昵称
     */
    function getPlayerByNickname(string memory _nickname) external view returns (address) {
        return nicknameToAddress[_nickname];
    }
}
