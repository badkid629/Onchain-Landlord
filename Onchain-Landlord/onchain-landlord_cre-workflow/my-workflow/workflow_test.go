package main

import (
	"strings"
	"testing"
	"time"

	"github.com/smartcontractkit/cre-sdk-go/capabilities/scheduler/cron"
	"github.com/smartcontractkit/cre-sdk-go/cre/testutils"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var anyExecutionTime = time.Date(2025, 7, 14, 17, 41, 57, 0, time.UTC)

func TestInitWorkflow(t *testing.T) {
	config := &Config{
		ContractAddress: "0x123...",
		VRFConfig: struct {
			Coordinator    string `json:"coordinator"`
			KeyHash        string `json:"key_hash"`
			SubscriptionID uint64 `json:"subscription_id"`
		}{
			Coordinator:    "0x456...",
			KeyHash:        "0x789...",
			SubscriptionID: 1,
		},
		GameSettings: struct {
			MaxPlayers     int `json:"max_players"`
			TimeoutSeconds int `json:"timeout_seconds"`
		}{
			MaxPlayers:     3,
			TimeoutSeconds: 300,
		},
	}
	runtime := testutils.NewRuntime(t, testutils.Secrets{})

	workflow, err := InitWorkflow(config, runtime.Logger(), nil)
	require.NoError(t, err)
	require.Len(t, workflow, 1) // 只有 Cron 触发器
}

func TestOnGameTick(t *testing.T) {
	config := &Config{}
	runtime := testutils.NewRuntime(t, testutils.Secrets{})

	payload := &cron.Payload{
		ScheduledExecutionTime: timestamppb.New(anyExecutionTime),
	}

	result, err := onGameTick(config, runtime, payload)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.True(t, result.Success)
	require.Equal(t, "game_tick", result.Action)
}

func TestCreateGame(t *testing.T) {
	gameStorage = make(map[string]*GameState)

	result, err := CreateGame("0x123...", "0.01")
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "create_game", result.Action)
	require.NotEmpty(t, result.GameID)
}

func TestJoinGame(t *testing.T) {
	gameStorage = make(map[string]*GameState)

	createResult, _ := CreateGame("0x123...", "0.01")
	gameID := createResult.GameID

	result, err := JoinGame(gameID, "0x456...")
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "join_game", result.Action)
}

func TestMakeBid(t *testing.T) {
	gameStorage = make(map[string]*GameState)

	gameID := "test_game"
	gameStorage[gameID] = &GameState{
		GameID:      gameID,
		Players:     []string{"0x111...", "0x222...", "0x333..."},
		Phase:       "bidding",
		CurrentTurn: 0,
		PlayerCards: map[string][]Card{
			"0x111...": {{Suit: 0, Value: 3}},
		},
		BottomCards: []Card{{Suit: 0, Value: 9}},
	}

	result, err := MakeBid(gameID, "0x111...", true)
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "make_bid", result.Action)
}

func TestPlayCards(t *testing.T) {
	gameStorage = make(map[string]*GameState)

	gameID := "test_game"
	cards := []Card{{Suit: 0, Value: 3}}
	gameStorage[gameID] = &GameState{
		GameID:      gameID,
		Players:     []string{"0x111..."},
		Phase:       "playing",
		CurrentTurn: 0,
		PlayerCards: map[string][]Card{
			"0x111...": cards,
		},
	}

	result, err := PlayCards(gameID, "0x111...", cards)
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "play_cards", result.Action)
}

func TestCreateDeck(t *testing.T) {
	deck := createDeck()
	require.Len(t, deck, 54)
}

func TestShuffleDeck(t *testing.T) {
	deck := createDeck()
	shuffled1 := shuffleDeck(deck, 12345)
	shuffled2 := shuffleDeck(deck, 12345)
	require.Equal(t, shuffled1, shuffled2)
	require.Len(t, shuffled1, 54)
}

func TestAnalyzeCardType(t *testing.T) {
	single := []Card{{Suit: 0, Value: 3}}
	require.Equal(t, "单牌", analyzeCardType(single))

	pair := []Card{{Suit: 0, Value: 3}, {Suit: 1, Value: 3}}
	require.Equal(t, "对子", analyzeCardType(pair))
}

func assertLogContains(t *testing.T, logs [][]byte, substr string) {
	t.Helper()
	for _, line := range logs {
		if strings.Contains(string(line), substr) {
			return
		}
	}
	t.Fatalf("Expected logs to contain substring %q", substr)
}
func TestPassTurn(t *testing.T) {
	gameStorage = make(map[string]*GameState)

	gameID := "test_game"
	gameStorage[gameID] = &GameState{
		GameID:      gameID,
		Players:     []string{"0x111...", "0x222...", "0x333..."},
		Phase:       "playing",
		CurrentTurn: 1, // 玩家2的回合
		LastPlay: &PlayAction{
			Player:   "0x111...", // 玩家1上次出牌
			Cards:    []Card{{Suit: 0, Value: 3}},
			CardType: "单牌",
		},
	}

	result, err := PassTurn(gameID, "0x222...")
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "pass_turn", result.Action)

	// 验证轮次切换
	game := gameStorage[gameID]
	require.Equal(t, 2, game.CurrentTurn)
	require.Equal(t, "过牌", game.LastPlay.CardType)
}

func TestStartGameWithVRFRandomness(t *testing.T) {
	gameStorage = make(map[string]*GameState)

	gameID := "test_game"
	gameStorage[gameID] = &GameState{
		GameID:  gameID,
		Players: []string{"0x111...", "0x222...", "0x333..."},
		Phase:   "requesting_randomness",
	}

	// 模拟 VRF 随机数
	randomness := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	
	err := startGameWithVRFRandomness(gameID, randomness)
	require.NoError(t, err)

	// 验证游戏状态
	game := gameStorage[gameID]
	require.Equal(t, "bidding", game.Phase)
	require.Len(t, game.PlayerCards, 3)
	require.Len(t, game.BottomCards, 3)

	// 验证每个玩家有17张牌
	for _, player := range game.Players {
		require.Len(t, game.PlayerCards[player], 17)
	}
}