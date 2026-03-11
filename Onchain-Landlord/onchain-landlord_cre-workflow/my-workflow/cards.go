package main

import (
	"math/rand"
	"sort"
)

// 创建一副牌
func createDeck() []Card {
	var deck []Card
	
	// 普通牌 3-K (每种花色11张)
	for suit := 0; suit < 4; suit++ {
		for value := 3; value <= 13; value++ {
			deck = append(deck, Card{Suit: suit, Value: value})
		}
	}
	
	// A (每种花色1张，值为14)
	for suit := 0; suit < 4; suit++ {
		deck = append(deck, Card{Suit: suit, Value: 14})
	}
	
	// 2 (每种花色1张，值为15)
	for suit := 0; suit < 4; suit++ {
		deck = append(deck, Card{Suit: suit, Value: 15})
	}
	
	// 小王和大王
	deck = append(deck, Card{Suit: -1, Value: 16}) // 小王
	deck = append(deck, Card{Suit: -1, Value: 17}) // 大王
	
	return deck
}

// 洗牌 (使用 uint64 种子)
func shuffleDeck(deck []Card, randomSeed uint64) []Card {
	return shuffleDeckWithSeed(deck, int64(randomSeed))
}

// 洗牌 (使用 int64 种子)
func shuffleDeckWithSeed(deck []Card, seed int64) []Card {
	r := rand.New(rand.NewSource(seed))
	shuffled := make([]Card, len(deck))
	copy(shuffled, deck)
	
	// Fisher-Yates 洗牌算法
	for i := len(shuffled) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}
	
	return shuffled
}

// 排序手牌
func sortCards(cards []Card) []Card {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Value != sorted[j].Value {
			return sorted[i].Value < sorted[j].Value
		}
		return sorted[i].Suit < sorted[j].Suit
	})
	
	return sorted
}

// 验证玩家是否有这些牌
func validatePlayerHasCards(playerCards, cards []Card) bool {
	cardCount := make(map[Card]int)
	for _, card := range playerCards {
		cardCount[card]++
	}
	
	for _, card := range cards {
		if cardCount[card] <= 0 {
			return false
		}
		cardCount[card]--
	}
	
	return true
}

// 从手牌中移除指定的牌
func removeCardsFromHand(playerCards, cardsToRemove []Card) []Card {
	cardCount := make(map[Card]int)
	for _, card := range playerCards {
		cardCount[card]++
	}
	
	for _, card := range cardsToRemove {
		cardCount[card]--
	}
	
	var result []Card
	for card, count := range cardCount {
		for i := 0; i < count; i++ {
			result = append(result, card)
		}
	}
	
	return sortCards(result)
}

// 分析牌型 (简化版本)
func analyzeCardType(cards []Card) string {
	switch len(cards) {
	case 1:
		return "单牌"
	case 2:
		if cards[0].Value == cards[1].Value {
			return "对子"
		}
		return "无效牌型"
	case 3:
		if cards[0].Value == cards[1].Value && cards[1].Value == cards[2].Value {
			return "三张"
		}
		return "无效牌型"
	default:
		return "复杂牌型"
	}
}