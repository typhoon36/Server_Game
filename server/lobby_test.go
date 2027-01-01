package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestSanitizeAndDisplayNickname(t *testing.T) {
	// 1) 앞뒤 공백·제어문자 제거 및 한글 UTF-8 글자(룬) 32자 제한 검증
	got := sanitizeNickname("  아레나\x00스타즈\t영웅  ")
	if got != "아레나스타즈영웅" {
		t.Fatalf("unexpected sanitized nickname: %q", got)
	}

	longNick := strings.Repeat("가", 40)
	trimmed := sanitizeNickname(longNick)
	if len([]rune(trimmed)) != maxNicknameLength {
		t.Fatalf("expected %d runes, got %d (%q)", maxNicknameLength, len([]rune(trimmed)), trimmed)
	}

	// 2) 빈 닉네임은 STAR #<ID> 폴백 반환
	if fb := displayNickname(42, "   "); fb != "STAR #42" {
		t.Fatalf("expected fallback STAR #42, got %q", fb)
	}
	if custom := displayNickname(42, "NovaPilot"); custom != "NovaPilot" {
		t.Fatalf("expected NovaPilot, got %q", custom)
	}
}

func TestClampQueryLimit(t *testing.T) {
	if got := clampQueryLimit(0, defaultHistoryLimit, maxHistoryLimit); got != defaultHistoryLimit {
		t.Fatalf("expected default %d, got %d", defaultHistoryLimit, got)
	}
	if got := clampQueryLimit(-5, defaultLeaderboardLimit, maxLeaderboardLimit); got != defaultLeaderboardLimit {
		t.Fatalf("expected default %d, got %d", defaultLeaderboardLimit, got)
	}
	if got := clampQueryLimit(999, defaultLeaderboardLimit, maxLeaderboardLimit); got != maxLeaderboardLimit {
		t.Fatalf("expected max %d, got %d", maxLeaderboardLimit, got)
	}
	if got := clampQueryLimit(7, defaultHistoryLimit, maxHistoryLimit); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
}

func TestGetLobbyProfileProtobufRoundTrip(t *testing.T) {
	req := &GetLobbyProfileReq{
		HistoryLimit:     10,
		LeaderboardLimit: 10,
	}
	rawReq, err := proto.Marshal(req)
	if err != nil {
		t.Fatalf("marshal req failed: %v", err)
	}
	var decodedReq GetLobbyProfileReq
	if err := proto.Unmarshal(rawReq, &decodedReq); err != nil {
		t.Fatalf("unmarshal req failed: %v", err)
	}
	if decodedReq.HistoryLimit != 10 || decodedReq.LeaderboardLimit != 10 {
		t.Fatalf("unexpected decoded req: %+v", &decodedReq)
	}

	res := &GetLobbyProfileRes{
		Success: true,
		Message: "조회 성공",
		Profile: &UserProfile{
			Coins:             480,
			Gems:              25,
			Trophies:          190,
			UnlockedItems:     []string{defaultCharacterID, defaultSkinID},
			EquippedCharacter: defaultCharacterID,
			EquippedSkin:      defaultSkinID,
		},
		RecentMatches: []*MatchHistoryEntry{
			{
				MatchId:        "m_1_1000_abcd",
				Rank:           1,
				Kills:          4,
				SurviveSeconds: 182.5,
				CoinsDelta:     190,
				TrophiesDelta:  38,
				SettledAtUnix:  1767225600,
			},
			{
				MatchId:        "m_2_1001_efgh",
				Rank:           5,
				Kills:          0,
				SurviveSeconds: 54.0,
				CoinsDelta:     30,
				TrophiesDelta:  -12,
				SettledAtUnix:  1767225200,
			},
		},
		Leaderboard: []*LeaderboardEntry{
			{
				Rank:              1,
				PlayerId:          10,
				Nickname:          "StarKing",
				Trophies:          920,
				EquippedCharacter: defaultCharacterID,
			},
			{
				Rank:              2,
				PlayerId:          7,
				Nickname:          "STAR #7",
				Trophies:          190,
				EquippedCharacter: defaultCharacterID,
			},
		},
		MyGlobalRank: 2,
	}

	rawRes, err := proto.Marshal(res)
	if err != nil {
		t.Fatalf("marshal res failed: %v", err)
	}
	var decodedRes GetLobbyProfileRes
	if err := proto.Unmarshal(rawRes, &decodedRes); err != nil {
		t.Fatalf("unmarshal res failed: %v", err)
	}
	if !decodedRes.Success || decodedRes.MyGlobalRank != 2 {
		t.Fatalf("unexpected decoded status/rank: success=%v rank=%d", decodedRes.Success, decodedRes.MyGlobalRank)
	}
	if len(decodedRes.RecentMatches) != 2 || decodedRes.RecentMatches[0].Rank != 1 || decodedRes.RecentMatches[1].TrophiesDelta != -12 {
		t.Fatalf("unexpected recent matches: %+v", decodedRes.RecentMatches)
	}
	if len(decodedRes.Leaderboard) != 2 || decodedRes.Leaderboard[0].Nickname != "StarKing" || decodedRes.Leaderboard[1].PlayerId != 7 {
		t.Fatalf("unexpected leaderboard: %+v", decodedRes.Leaderboard)
	}
}

func TestLobbyProfileHandler_MethodAndAuthGuards(t *testing.T) {
	// 1) GET 요청은 405 Method Not Allowed 차단
	getReq := httptest.NewRequest(http.MethodGet, "/lobby/profile", nil)
	getRec := httptest.NewRecorder()
	lobbyProfileHandler(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET, got %d", getRec.Code)
	}

	// 2) Authorization 토큰 없는 POST 요청은 401 Unauthorized 차단
	postReq := httptest.NewRequest(http.MethodPost, "/lobby/profile", nil)
	postRec := httptest.NewRecorder()
	lobbyProfileHandler(postRec, postReq)
	if postRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", postRec.Code)
	}
}
