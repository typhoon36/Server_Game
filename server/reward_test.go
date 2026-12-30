package main

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestCalculateMatchReward_CoinsAndTrophies(t *testing.T) {
	// 1) 6인 매치 1위, 3킬, 150초(5구간) 생존 -> 코인 100 + 45 + 25 = 170 / 트로피 +30 + 6 = +36
	coins, trophies := calculateMatchReward(1, 6, 3, 150.0)
	if coins != 170 || trophies != 36 {
		t.Fatalf("6p rank 1 mismatch: got coins=%d trophies=%d, want 170 / 36", coins, trophies)
	}

	// 2) 6인 매치 6위, 0킬, 25초(0구간) 생존 -> 코인 15 / 트로피 -18
	coins, trophies = calculateMatchReward(6, 6, 0, 25.0)
	if coins != 15 || trophies != -18 {
		t.Fatalf("6p rank 6 mismatch: got coins=%d trophies=%d, want 15 / -18", coins, trophies)
	}

	// 3) 2인 매치 2위, 1킬, 60초(2구간) 생존 -> 코인 70 + 15 + 10 = 95 / 트로피 -10 + 2 = -8
	coins, trophies = calculateMatchReward(2, 2, 1, 60.0)
	if coins != 95 || trophies != -8 {
		t.Fatalf("2p rank 2 mismatch: got coins=%d trophies=%d, want 95 / -8", coins, trophies)
	}

	// 4) 이상치 방어: 비정상적인 과다 킬/생존 시간 상한 클램핑 검증
	coins, trophies = calculateMatchReward(1, 6, 999, 9999.0)
	wantMaxCoins := rankBaseCoins[0] + int64(maxRewardKills)*killBonusCoins + maxSurviveBonusSteps*surviveBonusCoinsPerStep
	wantMaxTrophies := int64(30) + maxKillBonusTrophies
	if coins != wantMaxCoins || trophies != wantMaxTrophies {
		t.Fatalf("cap clamp mismatch: got coins=%d trophies=%d, want %d / %d", coins, trophies, wantMaxCoins, wantMaxTrophies)
	}
}

func TestClampTrophyUpdate_NeverBelowZero(t *testing.T) {
	// 1) 보유 트로피 5에서 -12 적용 -> 0 미만 하락 방지, 실제 변동 -5
	next, actual := clampTrophyUpdate(5, -12)
	if next != 0 || actual != -5 {
		t.Fatalf("expected next=0 actual=-5, got next=%d actual=%d", next, actual)
	}

	// 2) 보유 트로피 0에서 -18 적용 -> 여전히 0, 실제 변동 0
	next, actual = clampTrophyUpdate(0, -18)
	if next != 0 || actual != 0 {
		t.Fatalf("expected next=0 actual=0, got next=%d actual=%d", next, actual)
	}

	// 3) 보유 트로피 100에서 +30 적용 -> 130, 실제 변동 +30
	next, actual = clampTrophyUpdate(100, 30)
	if next != 130 || actual != 30 {
		t.Fatalf("expected next=130 actual=30, got next=%d actual=%d", next, actual)
	}
}

func TestCheckMatchEndPopulatesMatchIDAndRewards_AndBlocksDuplicateEnd(t *testing.T) {
	c1 := newMockClient(1001)
	c2 := newMockClient(1002)

	room := &Room{id: 77, members: map[int64]*Member{}, stop: make(chan struct{})}
	room.members[1001] = &Member{playerID: 1001, client: c1, spawnIndex: 0}
	room.members[1002] = &Member{playerID: 1002, client: c2, spawnIndex: 1}

	room.mu.Lock()
	room.startMatchLocked()
	room.matchTick = 1200 // 60초 생존 (2구간 = +10 코인)
	room.members[1001].kills = 2
	room.members[1002].eliminated = true
	room.members[1002].eliminatedAt = 40.0 // 40초 생존 (1구간 = +5 코인)
	room.checkMatchEndLocked()
	// 동일 매치에 대해 checkMatchEndLocked 를 한 번 더 호출해도 중복 MatchEnd 가 나가지 않아야 합니다.
	room.checkMatchEndLocked()
	room.mu.Unlock()

	msgs := drainMessages(t, c1)
	matchEndCount := 0
	var gotEnd *MatchEnd
	for _, msg := range msgs {
		if me := msg.GetMatchEnd(); me != nil {
			matchEndCount++
			gotEnd = me
		}
	}
	if matchEndCount != 1 {
		t.Fatalf("expected exactly 1 MatchEnd message, got %d", matchEndCount)
	}
	if !strings.HasPrefix(gotEnd.MatchId, "m_77_") {
		t.Fatalf("expected match_id prefix m_77_, got %q", gotEnd.MatchId)
	}
	if len(gotEnd.Rankings) != 2 {
		t.Fatalf("expected 2 rankings, got %d", len(gotEnd.Rankings))
	}
	// 1위(1001): 100 + 30(2킬) + 10(60초) = 140 코인, +30 + 4(2킬) = +34 트로피
	r1 := gotEnd.Rankings[0]
	if r1.PlayerId != 1001 || r1.CoinsDelta != 140 || r1.TrophiesDelta != 34 {
		t.Fatalf("rank 1 reward mismatch: %+v", r1)
	}
	// 2위(1002): 70 + 0 + 5(40초) = 75 코인, -10 트로피
	r2 := gotEnd.Rankings[1]
	if r2.PlayerId != 1002 || r2.CoinsDelta != 75 || r2.TrophiesDelta != -10 {
		t.Fatalf("rank 2 reward mismatch: %+v", r2)
	}
}

func TestMatchRewardResult_ProtobufRoundTrip(t *testing.T) {
	msg := &ServerMessage{
		Payload: &ServerMessage_MatchReward{
			MatchReward: &MatchRewardResult{
				MatchId:        "m_1_1700000000000_abcd1234",
				Rank:           1,
				CoinsDelta:     170,
				TrophiesDelta:  36,
				AlreadySettled: false,
				Profile: &UserProfile{
					Coins:             670,
					Gems:              20,
					Trophies:          136,
					UnlockedItems:     []string{defaultCharacterID, defaultSkinID},
					EquippedCharacter: defaultCharacterID,
					EquippedSkin:      defaultSkinID,
				},
			},
		},
	}

	raw, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}
	decoded := &ServerMessage{}
	if err := proto.Unmarshal(raw, decoded); err != nil {
		t.Fatalf("proto.Unmarshal failed: %v", err)
	}
	rew := decoded.GetMatchReward()
	if rew == nil || rew.Profile == nil {
		t.Fatalf("expected non-nil MatchReward and Profile")
	}
	if rew.MatchId != "m_1_1700000000000_abcd1234" || rew.CoinsDelta != 170 || rew.TrophiesDelta != 36 {
		t.Fatalf("unexpected decoded MatchReward: %+v", rew)
	}
	if rew.Profile.Coins != 670 || rew.Profile.Trophies != 136 {
		t.Fatalf("unexpected decoded Profile: %+v", rew.Profile)
	}
}
