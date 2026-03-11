package main

// 游戏执行结果
type GameExecutionResult struct {
	GameID    string      `json:"game_id"`
	Action    string      `json:"action"`
	Success   bool        `json:"success"`
	Data      interface{} `json:"data"`
	Error     string      `json:"error,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// 斗地主游戏配置
type Config struct {
	ContractAddress string `json:"contract_address"`
	VRFConfig       struct {
		Coordinator    string `json:"coordinator"`
		KeyHash        string `json:"key_hash"`
		SubscriptionID uint64 `json:"subscription_id"`
	} `json:"vrf_config"`
	GameSettings struct {
		MaxPlayers     int `json:"max_players"`
		TimeoutSeconds int `json:"timeout_seconds"`
	} `json:"game_settings"`
}

// 卡牌定义
type Card struct {
	Suit  int `json:"suit"`  // 0=红桃, 1=黑桃, 2=梅花, 3=方块
	Value int `json:"value"` // 3-15 (3-K=3-13, A=14, 2=15), 小王=16, 大王=17
}

// 游戏状态
type GameState struct {
	GameID       string            `json:"game_id"`
	Players      []string          `json:"players"`
	Phase        string            `json:"phase"` // "waiting", "bidding", "playing", "finished"
	CurrentTurn  int               `json:"current_turn"`
	Landlord     string            `json:"landlord,omitempty"`
	PlayerCards  map[string][]Card `json:"player_cards"`
	BottomCards  []Card            `json:"bottom_cards"`
	LastPlay     *PlayAction       `json:"last_play,omitempty"`
	Winner       string            `json:"winner,omitempty"`
	BetAmount    string            `json:"bet_amount"`
	CreatedAt    int64             `json:"created_at"`
}

// 出牌动作
type PlayAction struct {
	Player    string `json:"player"`
	Cards     []Card `json:"cards"`
	CardType  string `json:"card_type"`
	Timestamp int64  `json:"timestamp"`
}

// 游戏请求数据
type GameRequest struct {
	Action    string      `json:"action"`
	GameID    string      `json:"game_id"`
	Player    string      `json:"player"`
	Data      interface{} `json:"data"`
	BetAmount string      `json:"bet_amount,omitempty"`
}