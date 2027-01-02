package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestPurchaseItemProtobufRoundTrip(t *testing.T) {
	req := &PurchaseItemReq{ItemId: "char_mage"}
	rawReq, err := proto.Marshal(req)
	if err != nil {
		t.Fatalf("marshal PurchaseItemReq failed: %v", err)
	}
	var decodedReq PurchaseItemReq
	if err := proto.Unmarshal(rawReq, &decodedReq); err != nil {
		t.Fatalf("unmarshal PurchaseItemReq failed: %v", err)
	}
	if decodedReq.ItemId != "char_mage" {
		t.Fatalf("unexpected decoded item_id: %q", decodedReq.ItemId)
	}

	res := &PurchaseItemRes{
		Success:      true,
		Message:      "아스트랄 메이지 구매가 완료되었습니다!",
		ItemId:       "char_mage",
		Currency:     shopCurrencyCoins,
		PricePaid:    300,
		AlreadyOwned: false,
		Profile: &UserProfile{
			Coins:             200,
			Gems:              50,
			Trophies:          120,
			UnlockedItems:     []string{defaultCharacterID, starterCharacterID2, defaultSkinID, starterSkinID2, "char_mage"},
			EquippedCharacter: defaultCharacterID,
			EquippedSkin:      defaultSkinID,
		},
	}
	rawRes, err := proto.Marshal(res)
	if err != nil {
		t.Fatalf("marshal PurchaseItemRes failed: %v", err)
	}
	var decodedRes PurchaseItemRes
	if err := proto.Unmarshal(rawRes, &decodedRes); err != nil {
		t.Fatalf("unmarshal PurchaseItemRes failed: %v", err)
	}
	if !decodedRes.Success || decodedRes.ItemId != "char_mage" || decodedRes.Currency != shopCurrencyCoins || decodedRes.PricePaid != 300 {
		t.Fatalf("unexpected decoded PurchaseItemRes: %+v", &decodedRes)
	}
	if decodedRes.Profile == nil || decodedRes.Profile.Coins != 200 || len(decodedRes.Profile.UnlockedItems) != 5 {
		t.Fatalf("unexpected decoded profile: %+v", decodedRes.Profile)
	}
}

func TestValidatePurchaseRequest_CoinsGemsDuplicateAndInsufficient(t *testing.T) {
	baseProfile := &PlayerProfile{
		ID:                77,
		Coins:             500,
		Gems:              40,
		UnlockedItems:     []string{defaultCharacterID, starterCharacterID2, defaultSkinID, starterSkinID2},
		EquippedCharacter: defaultCharacterID,
		EquippedSkin:      defaultSkinID,
	}

	// 1) 코인 상품 정상 구매 (char_mage: 300 코인)
	item, coinCost, gemCost, nextUnlocked, owned, reject := validatePurchaseRequest(baseProfile, "char_mage")
	if reject != "" || owned || item.ItemID != "char_mage" || coinCost != 300 || gemCost != 0 {
		t.Fatalf("expected valid coin purchase, got item=%+v coin=%d gem=%d owned=%v reject=%q", item, coinCost, gemCost, owned, reject)
	}
	if !hasUnlockedItem(nextUnlocked, "char_mage") {
		t.Fatalf("expected char_mage in nextUnlocked, got %v", nextUnlocked)
	}

	// 2) 보석 상품 정상 구매 (skin_void_violet: 30 보석)
	item, coinCost, gemCost, nextUnlocked, owned, reject = validatePurchaseRequest(baseProfile, "skin_void_violet")
	if reject != "" || owned || item.ItemID != "skin_void_violet" || coinCost != 0 || gemCost != 30 {
		t.Fatalf("expected valid gem purchase, got item=%+v coin=%d gem=%d owned=%v reject=%q", item, coinCost, gemCost, owned, reject)
	}
	if !hasUnlockedItem(nextUnlocked, "skin_void_violet") {
		t.Fatalf("expected skin_void_violet in nextUnlocked, got %v", nextUnlocked)
	}

	// 3) 코인 부족 차단 (char_rogue: 600 코인 > 보유 500 코인)
	_, coinCost, gemCost, _, owned, reject = validatePurchaseRequest(baseProfile, "char_rogue")
	if reject == "" || owned || coinCost != 0 || gemCost != 0 {
		t.Fatalf("expected insufficient coins rejection, got reject=%q owned=%v coin=%d", reject, owned, coinCost)
	}

	// 4) 보석 부족 차단 (char_rogue_hooded: 50 보석 > 보유 40 보석)
	_, coinCost, gemCost, _, owned, reject = validatePurchaseRequest(baseProfile, "char_rogue_hooded")
	if reject == "" || owned || coinCost != 0 || gemCost != 0 {
		t.Fatalf("expected insufficient gems rejection, got reject=%q owned=%v gem=%d", reject, owned, gemCost)
	}

	// 5) 이미 보유 중인 기본/구매 아이템 중복 구매 차단 (alreadyOwned = true)
	_, coinCost, gemCost, _, owned, reject = validatePurchaseRequest(baseProfile, starterCharacterID2)
	if reject == "" || !owned || coinCost != 0 || gemCost != 0 {
		t.Fatalf("expected alreadyOwned rejection for starter char, got reject=%q owned=%v", reject, owned)
	}

	profileWithMage := &PlayerProfile{
		ID:            77,
		Coins:         999,
		Gems:          999,
		UnlockedItems: []string{defaultCharacterID, starterCharacterID2, defaultSkinID, starterSkinID2, "char_mage"},
	}
	_, coinCost, gemCost, _, owned, reject = validatePurchaseRequest(profileWithMage, "char_mage")
	if reject == "" || !owned || coinCost != 0 || gemCost != 0 {
		t.Fatalf("expected duplicate purchase block for owned char_mage, got reject=%q owned=%v", reject, owned)
	}

	// 6) 미등록/빈 상품 ID 차단
	_, _, _, _, owned, reject = validatePurchaseRequest(baseProfile, "char_unknown_999")
	if reject == "" || owned {
		t.Fatalf("expected unknown item rejection, got reject=%q owned=%v", reject, owned)
	}
	_, _, _, _, owned, reject = validatePurchaseRequest(baseProfile, "   ")
	if reject == "" || owned {
		t.Fatalf("expected empty item rejection, got reject=%q owned=%v", reject, owned)
	}
}

func TestLobbyPurchaseHandler_MethodAndAuthGuards(t *testing.T) {
	// 1) GET 요청은 405 Method Not Allowed 차단
	getReq := httptest.NewRequest(http.MethodGet, "/lobby/purchase", nil)
	getRec := httptest.NewRecorder()
	lobbyPurchaseHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET, got %d", getRec.Code)
	}

	// 2) 토큰 없는 POST 요청은 401 Unauthorized 차단
	postReq := httptest.NewRequest(http.MethodPost, "/lobby/purchase", nil)
	postRec := httptest.NewRecorder()
	lobbyPurchaseHandler(postRec, postReq)
	if postRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", postRec.Code)
	}
}
