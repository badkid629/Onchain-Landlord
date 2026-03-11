package main

import (
	"log/slog"
	"time"

	"github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/cron"
	"github.com/smartcontractkit/cre-sdk-go/cre"
)

// Workflow 实现
func InitWorkflow(config *Config, logger *slog.Logger, secretsProvider cre.SecretsProvider) (cre.Workflow[*Config], error) {
	// 使用 cron 触发器处理游戏请求
	// 在实际部署时，CRE 会提供 HTTP 和 VRF capabilities
	cronTrigger := cron.Trigger(&cron.Config{Schedule: "*/5 * * * * *"}) // 每5秒检查一次

	return cre.Workflow[*Config]{
		cre.Handler(cronTrigger, onGameTick),
	}, nil
}

// 模拟处理游戏请求 (在实际环境中会是 HTTP 触发器)
func processGameRequest(request GameRequest) (*GameExecutionResult, error) {
	// 根据动作类型处理
	switch request.Action {
	case "create_game":
		return CreateGame(request.Player, request.BetAmount)
	case "join_game":
		return JoinGame(request.GameID, request.Player)
	case "start_game":
		return StartGameWithVRF(request.GameID)
	case "make_bid":
		bidData, ok := request.Data.(map[string]interface{})
		if !ok {
			return errorResult(request.GameID, "make_bid", "无效的叫地主数据"), nil
		}
		isBid, ok := bidData["is_bid"].(bool)
		if !ok {
			return errorResult(request.GameID, "make_bid", "缺少叫地主标志"), nil
		}
		return MakeBid(request.GameID, request.Player, isBid)
	case "play_cards":
		cardData, ok := request.Data.(map[string]interface{})
		if !ok {
			return errorResult(request.GameID, "play_cards", "无效的出牌数据"), nil
		}
		cardsInterface, ok := cardData["cards"].([]interface{})
		if !ok {
			return errorResult(request.GameID, "play_cards", "无效的卡牌数据"), nil
		}
		
		// 转换卡牌数据
		var cards []Card
		for _, cardInterface := range cardsInterface {
			cardMap, ok := cardInterface.(map[string]interface{})
			if !ok {
				continue
			}
			suit, suitOk := cardMap["suit"].(float64)
			value, valueOk := cardMap["value"].(float64)
			if suitOk && valueOk {
				cards = append(cards, Card{Suit: int(suit), Value: int(value)})
			}
		}
		return PlayCards(request.GameID, request.Player, cards)
	case "pass_turn":
		return PassTurn(request.GameID, request.Player)
	case "get_game_state":
		return GetGameState(request.GameID)
	default:
		return errorResult("", request.Action, "未知的游戏动作: "+request.Action), nil
	}
}

// 模拟 VRF 随机数响应 (在实际环境中会是 VRF 触发器)
func processVRFResponse(gameID string, randomness []byte) (*GameExecutionResult, error) {
	if err := startGameWithVRFRandomness(gameID, randomness); err != nil {
		return &GameExecutionResult{
			GameID:    gameID,
			Action:    "vrf_deal_cards",
			Success:   false,
			Error:     "发牌失败: " + err.Error(),
			Timestamp: time.Now().Unix(),
		}, nil
	}

	return &GameExecutionResult{
		GameID:    gameID,
		Action:    "vrf_deal_cards",
		Success:   true,
		Data:      map[string]interface{}{"message": "发牌完成"},
		Timestamp: time.Now().Unix(),
	}, nil
}

// 游戏定时处理
func onGameTick(config *Config, runtime cre.Runtime, trigger *cron.Payload) (*GameExecutionResult, error) {
	logger := runtime.Logger()
	logger.Info("游戏定时检查", "time", trigger.ScheduledExecutionTime.AsTime())

	// 检查游戏超时、处理待处理的游戏等
	processedGames := 0
	
	for gameID, game := range gameStorage {
		if game.Phase == "waiting" && len(game.Players) == 3 {
			// 自动开始游戏 (模拟 VRF 请求)
			if _, err := StartGameWithVRF(gameID); err != nil {
				logger.Error("自动开始游戏失败", "game_id", gameID, "error", err)
			} else {
				logger.Info("自动开始游戏", "game_id", gameID)
				
				// 模拟 VRF 响应 (在实际环境中会由 VRF 触发器处理)
				mockRandomness := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
				if _, err := processVRFResponse(gameID, mockRandomness); err != nil {
					logger.Error("VRF 发牌失败", "game_id", gameID, "error", err)
				} else {
					logger.Info("VRF 发牌成功", "game_id", gameID)
				}
				
				processedGames++
			}
		}
	}

	return &GameExecutionResult{
		Action:    "game_tick",
		Success:   true,
		Data:      map[string]interface{}{"processed_games": processedGames},
		Timestamp: time.Now().Unix(),
	}, nil
}