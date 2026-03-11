package main

import (
	"fmt"
	"math/rand"
	"time"
)

// 全局游戏存储 (在实际应用中应该使用数据库)
var gameStorage = make(map[string]*GameState)

// 创建游戏
func CreateGame(player, betAmount string) (*GameExecutionResult, error) {
	gameID := generateGameID()
	
	gameState := &GameState{
		GameID:      gameID,
		Players:     []string{player},
		Phase:       "waiting",
		CurrentTurn: 0,
		PlayerCards: make(map[string][]Card),
		BetAmount:   betAmount,
		CreatedAt:   time.Now().Unix(),
	}

	gameStorage[gameID] = gameState

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "create_game",
		Success:   true,
		Data:      gameState,
		Timestamp: time.Now().Unix(),
	}, nil
}

// 加入游戏
func JoinGame(gameID, player string) (*GameExecutionResult, error) {
	game, exists := gameStorage[gameID]
	if !exists {
		return errorResult(gameID, "join_game", "游戏不存在"), nil
	}

	if len(game.Players) >= 3 {
		return errorResult(gameID, "join_game", "游戏已满"), nil
	}

	// 检查玩家是否已在游戏中
	for _, p := range game.Players {
		if p == player {
			return errorResult(gameID, "join_game", "玩家已在游戏中"), nil
		}
	}

	game.Players = append(game.Players, player)

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "join_game",
		Success:   true,
		Data:      game,
		Timestamp: time.Now().Unix(),
	}, nil
}

// 使用 VRF 开始游戏 (简化版本)
func StartGameWithVRF(gameID string) (*GameExecutionResult, error) {
	game, exists := gameStorage[gameID]
	if !exists {
		return errorResult(gameID, "start_game", "游戏不存在"), nil
	}

	if len(game.Players) != 3 {
		return errorResult(gameID, "start_game", "需要3个玩家"), nil
	}

	if game.Phase != "waiting" {
		return errorResult(gameID, "start_game", "游戏状态错误"), nil
	}

	// 更新游戏状态为等待随机数
	game.Phase = "requesting_randomness"

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "start_game",
		Success:   true,
		Data:      map[string]interface{}{"status": "requesting_vrf_randomness"},
		Timestamp: time.Now().Unix(),
	}, nil
}

// 使用 VRF 随机数发牌
func startGameWithVRFRandomness(gameID string, randomness []byte) error {
	game, exists := gameStorage[gameID]
	if !exists {
		return fmt.Errorf("游戏不存在")
	}

	if len(game.Players) != 3 {
		return fmt.Errorf("需要3个玩家")
	}

	// 使用 VRF 随机数作为种子
	seed := int64(0)
	for i, b := range randomness {
		if i >= 8 { // 只使用前8个字节
			break
		}
		seed = seed<<8 + int64(b)
	}

	// 创建并洗牌
	deck := createDeck()
	shuffledDeck := shuffleDeckWithSeed(deck, seed)

	// 发牌：每人17张，剩余3张作为底牌
	game.PlayerCards = make(map[string][]Card)
	for i, player := range game.Players {
		startIdx := i * 17
		endIdx := startIdx + 17
		game.PlayerCards[player] = sortCards(shuffledDeck[startIdx:endIdx])
	}
	game.BottomCards = shuffledDeck[51:54]

	// 更新游戏状态
	game.Phase = "bidding"
	game.CurrentTurn = 0

	return nil
}

// 叫地主
func MakeBid(gameID, player string, isBid bool) (*GameExecutionResult, error) {
	game, exists := gameStorage[gameID]
	if !exists {
		return errorResult(gameID, "make_bid", "游戏不存在"), nil
	}

	if game.Phase != "bidding" {
		return errorResult(gameID, "make_bid", "不在叫地主阶段"), nil
	}

	result := map[string]interface{}{
		"player": player,
		"is_bid": isBid,
	}

	if isBid {
		// 设置地主
		game.Landlord = player
		
		// 地主获得底牌
		if playerCards, exists := game.PlayerCards[player]; exists {
			game.PlayerCards[player] = sortCards(append(playerCards, game.BottomCards...))
		}
		
		// 进入出牌阶段
		game.Phase = "playing"
		game.CurrentTurn = findPlayerIndex(game.Players, player)
		
		result["landlord"] = player
		result["phase"] = "playing"
	} else {
		// 下一个玩家
		game.CurrentTurn = (game.CurrentTurn + 1) % 3
	}

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "make_bid",
		Success:   true,
		Data:      result,
		Timestamp: time.Now().Unix(),
	}, nil
}

// 出牌
func PlayCards(gameID, player string, cards []Card) (*GameExecutionResult, error) {
	game, exists := gameStorage[gameID]
	if !exists {
		return errorResult(gameID, "play_cards", "游戏不存在"), nil
	}

	if game.Phase != "playing" {
		return errorResult(gameID, "play_cards", "不在出牌阶段"), nil
	}

	// 验证是否轮到该玩家
	currentPlayer := game.Players[game.CurrentTurn]
	if currentPlayer != player {
		return errorResult(gameID, "play_cards", "不是你的回合"), nil
	}

	// 验证手牌
	playerCards := game.PlayerCards[player]
	if !validatePlayerHasCards(playerCards, cards) {
		return errorResult(gameID, "play_cards", "手牌验证失败"), nil
	}

	// 从手牌中移除出的牌
	game.PlayerCards[player] = removeCardsFromHand(playerCards, cards)

	// 记录出牌
	game.LastPlay = &PlayAction{
		Player:    player,
		Cards:     cards,
		CardType:  analyzeCardType(cards),
		Timestamp: time.Now().Unix(),
	}

	// 检查是否获胜
	if len(game.PlayerCards[player]) == 0 {
		game.Phase = "finished"
		game.Winner = player
	} else {
		// 下一个玩家
		game.CurrentTurn = (game.CurrentTurn + 1) % 3
	}

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "play_cards",
		Success:   true,
		Data:      game,
		Timestamp: time.Now().Unix(),
	}, nil
}

// 获取游戏状态
func GetGameState(gameID string) (*GameExecutionResult, error) {
	game, exists := gameStorage[gameID]
	if !exists {
		return errorResult(gameID, "get_game_state", "游戏不存在"), nil
	}

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "get_game_state",
		Success:   true,
		Data:      game,
		Timestamp: time.Now().Unix(),
	}, nil
}

// 辅助函数

// 生成游戏ID
func generateGameID() string {
	return fmt.Sprintf("game_%d_%d", time.Now().Unix(), rand.Intn(10000))
}

// 查找玩家索引
func findPlayerIndex(players []string, player string) int {
	for i, p := range players {
		if p == player {
			return i
		}
	}
	return 0
}

// 过牌
func PassTurn(gameID, player string) (*GameExecutionResult, error) {
	game, exists := gameStorage[gameID]
	if !exists {
		return errorResult(gameID, "pass_turn", "游戏不存在"), nil
	}

	if game.Phase != "playing" {
		return errorResult(gameID, "pass_turn", "不在出牌阶段"), nil
	}

	// 验证是否轮到该玩家
	currentPlayer := game.Players[game.CurrentTurn]
	if currentPlayer != player {
		return errorResult(gameID, "pass_turn", "不是你的回合"), nil
	}

	// 验证是否可以过牌 (如果是第一次出牌或者是上次出牌的玩家，不能过牌)
	if game.LastPlay == nil || game.LastPlay.Player == player {
		return errorResult(gameID, "pass_turn", "无法过牌"), nil
	}

	// 记录过牌
	game.LastPlay = &PlayAction{
		Player:    player,
		Cards:     []Card{}, // 空牌表示过牌
		CardType:  "过牌",
		Timestamp: time.Now().Unix(),
	}

	// 下一个玩家
	game.CurrentTurn = (game.CurrentTurn + 1) % 3

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "pass_turn",
		Success:   true,
		Data:      game,
		Timestamp: time.Now().Unix(),
	}, nil
}

// 创建错误结果
func errorResult(gameID, action, errorMsg string) *GameExecutionResult {
	return &GameExecutionResult{
		GameID:    gameID,
		Action:    action,
		Success:   false,
		Error:     errorMsg,
		Timestamp: time.Now().Unix(),
	}
}