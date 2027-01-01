package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestEquipItemProtobufRoundTrip(t *testing.T) {
	req := &EquipItemReq{
		CharacterId: "char_knight",
		SkinId:      "skin_cyber_cyan",
	}
	rawReq, err := proto.Marshal(req)
	if err != nil {
		t.Fatalf("marshal EquipItemReq failed: %v", err)
	}
	var decodedReq EquipItemReq
	if err := proto.Unmarshal(rawReq, &decodedReq); err != nil {
		t.Fatalf("unmarshal EquipItemReq failed: %v", err)
	}
	if decodedReq.CharacterId != "char_knight" || decodedReq.SkinId != "skin_cyber_cyan" {
		t.Fatalf("unexpected decoded EquipItemReq: %+v", &decodedReq)
	}

	res := &EquipItemRes{
		Success: true,
		Message: "장착이 완료되었습니다",
		Profile: &UserProfile{
			Coins:             320,
			Gems:              15,
			Trophies:          140,
			UnlockedItems:     []string{defaultCharacterID, starterCharacterID2, defaultSkinID, starterSkinID2},
			EquippedCharacter: "char_knight",
			EquippedSkin:      "skin_cyber_cyan",
		},
	}
	rawRes, err := proto.Marshal(res)
	if err != nil {
		t.Fatalf("marshal EquipItemRes failed: %v", err)
	}
	var decodedRes EquipItemRes
	if err := proto.Unmarshal(rawRes, &decodedRes); err != nil {
		t.Fatalf("unmarshal EquipItemRes failed: %v", err)
	}
	if !decodedRes.Success || decodedRes.Profile == nil {
		t.Fatalf("unexpected decoded EquipItemRes: %+v", &decodedRes)
	}
	if decodedRes.Profile.EquippedCharacter != "char_knight" || decodedRes.Profile.EquippedSkin != "skin_cyber_cyan" {
		t.Fatalf("unexpected equipped state: %+v", decodedRes.Profile)
	}
}

func TestValidateEquipRequest_WhitelistAndUnlockRules(t *testing.T) {
	profile := &PlayerProfile{
		ID:                99,
		UnlockedItems:     []string{defaultCharacterID, starterCharacterID2, defaultSkinID, starterSkinID2},
		EquippedCharacter: defaultCharacterID,
		EquippedSkin:      defaultSkinID,
	}

	// 1) 보유 중인 캐릭터 + 스킨 동시 장착 성공
	nextChar, nextSkin, reject := validateEquipRequest(profile, "char_knight", "skin_cyber_cyan")
	if reject != "" || nextChar != "char_knight" || nextSkin != "skin_cyber_cyan" {
		t.Fatalf("expected valid equip, got char=%q skin=%q reject=%q", nextChar, nextSkin, reject)
	}

	// 2) 캐릭터만 단독 변경 시 기존 스킨 유지
	nextChar, nextSkin, reject = validateEquipRequest(profile, "char_knight", "")
	if reject != "" || nextChar != "char_knight" || nextSkin != defaultSkinID {
		t.Fatalf("expected skin preserved, got char=%q skin=%q reject=%q", nextChar, nextSkin, reject)
	}

	// 3) 미해금 캐릭터 장착 시도 차단
	_, _, reject = validateEquipRequest(profile, "char_mage", "")
	if reject == "" {
		t.Fatalf("expected locked character char_mage to be rejected")
	}

	// 4) 미해금 스킨 장착 시도 차단
	_, _, reject = validateEquipRequest(profile, "", "skin_solar_gold")
	if reject == "" {
		t.Fatalf("expected locked skin skin_solar_gold to be rejected")
	}

	// 5) 화이트리스트에 없는 임의 문자열 차단
	_, _, reject = validateEquipRequest(profile, "char_hacked_boss", "")
	if reject == "" {
		t.Fatalf("expected unknown character ID to be rejected")
	}
	_, _, reject = validateEquipRequest(profile, "", "skin_invalid")
	if reject == "" {
		t.Fatalf("expected unknown skin ID to be rejected")
	}

	// 6) 양쪽 모두 빈 요청 차단
	_, _, reject = validateEquipRequest(profile, "  ", "")
	if reject == "" {
		t.Fatalf("expected empty equip request to be rejected")
	}
}

func TestLobbyEquipHandler_MethodAndAuthGuards(t *testing.T) {
	// 1) GET 요청은 405 Method Not Allowed 차단
	getReq := httptest.NewRequest(http.MethodGet, "/lobby/equip", nil)
	getRec := httptest.NewRecorder()
	lobbyEquipHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET, got %d", getRec.Code)
	}

	// 2) 토큰 없는 POST 요청은 401 Unauthorized 차단
	postReq := httptest.NewRequest(http.MethodPost, "/lobby/equip", nil)
	postRec := httptest.NewRecorder()
	lobbyEquipHandler(postRec, postReq)
	if postRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", postRec.Code)
	}
}
