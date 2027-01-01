package main

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestParseUnlockedItems_DefaultsAndDeduplication(t *testing.T) {
	// 1) 빈 값 / 손상된 JSONB 에서도 기본 지급 캐릭터(2종)와 스킨(2종)을 안전하게 복구해야 합니다.
	for _, raw := range [][]byte{nil, []byte(""), []byte("[]"), []byte("not-json")} {
		got := parseUnlockedItems(raw)
		if len(got) != 4 || got[0] != defaultCharacterID || got[1] != starterCharacterID2 || got[2] != defaultSkinID || got[3] != starterSkinID2 {
			t.Fatalf("expected default unlocked items for raw=%q, got=%v", string(raw), got)
		}
	}

	// 2) 공백/중복 항목 제거 + 기존 보유 아이템 유지 + 기본 아이템 누락 보완 검증
	got := parseUnlockedItems([]byte(`[" char_cyber ", "", "skin_neon", "char_cyber", "char_default"]`))
	want := []string{"char_cyber", "skin_neon", defaultCharacterID, starterCharacterID2, defaultSkinID, starterSkinID2}
	if len(got) != len(want) {
		t.Fatalf("unlocked length mismatch: got=%v, want=%v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("unlocked[%d] mismatch: got=%q, want=%q (all=%v)", i, got[i], want[i], got)
		}
	}
}

func TestNormalizePlayerProfile_BoundsAndDefaults(t *testing.T) {
	p := &PlayerProfile{
		ID:                42,
		Coins:             -10,
		Gems:              -5,
		Trophies:          -1,
		UnlockedItems:     []string{"skin_gold"},
		EquippedCharacter: "   ",
		EquippedSkin:      "",
	}
	normalizePlayerProfile(p)

	if p.Coins != 0 || p.Gems != 0 || p.Trophies != 0 {
		t.Fatalf("expected non-negative economy values, got coins=%d gems=%d trophies=%d", p.Coins, p.Gems, p.Trophies)
	}
	if p.EquippedCharacter != defaultCharacterID {
		t.Fatalf("expected default character %q, got %q", defaultCharacterID, p.EquippedCharacter)
	}
	if p.EquippedSkin != defaultSkinID {
		t.Fatalf("expected default skin %q, got %q", defaultSkinID, p.EquippedSkin)
	}
	if len(p.UnlockedItems) != 5 {
		t.Fatalf("expected 5 unlocked items (skin_gold + 4 starters), got %v", p.UnlockedItems)
	}
}

func TestLoginResponseWithUserProfile_ProtobufRoundTrip(t *testing.T) {
	src := &PlayerProfile{
		ID:                7,
		Coins:             1250,
		Gems:              80,
		Trophies:          340,
		UnlockedItems:     []string{defaultCharacterID, defaultSkinID, "char_ranger"},
		EquippedCharacter: "char_ranger",
		EquippedSkin:      defaultSkinID,
	}
	res := &LoginResponse{
		Success:      true,
		PlayerId:     src.ID,
		Message:      "로그인 성공",
		SessionToken: "test-token",
		Profile:      src.toProto(),
	}

	// toProto() 가 방어적 복사본을 만드는지 검증합니다.
	src.UnlockedItems[0] = "mutated"
	if res.Profile.UnlockedItems[0] != defaultCharacterID {
		t.Fatalf("expected defensive copy in toProto(), got %q", res.Profile.UnlockedItems[0])
	}

	raw, err := proto.Marshal(res)
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}

	decoded := &LoginResponse{}
	if err := proto.Unmarshal(raw, decoded); err != nil {
		t.Fatalf("proto.Unmarshal failed: %v", err)
	}
	if decoded.Profile == nil {
		t.Fatalf("expected decoded.Profile to be non-nil")
	}
	if decoded.Profile.Coins != 1250 || decoded.Profile.Gems != 80 || decoded.Profile.Trophies != 340 {
		t.Fatalf("unexpected decoded economy: %+v", decoded.Profile)
	}
	if decoded.Profile.EquippedCharacter != "char_ranger" || decoded.Profile.EquippedSkin != defaultSkinID {
		t.Fatalf("unexpected decoded equipped: %s / %s", decoded.Profile.EquippedCharacter, decoded.Profile.EquippedSkin)
	}
	if len(decoded.Profile.UnlockedItems) != 3 {
		t.Fatalf("unexpected decoded unlocked items: %v", decoded.Profile.UnlockedItems)
	}
}
