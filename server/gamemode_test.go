package main

import (
	"math"
	"testing"

	"google.golang.org/protobuf/proto"
)

// 1. 모드 문자열 파싱 및 3종 게임 모드 규칙표 검증
func TestParseGameModeAndSpecs(t *testing.T) {
	if got := parseGameModeParam(""); got != GameMode_GAME_MODE_BATTLE_ROYALE {
		t.Fatalf("empty mode should default to BATTLE_ROYALE, got %v", got)
	}
	if got := parseGameModeParam("bot_practice"); got != GameMode_GAME_MODE_BOT_PRACTICE {
		t.Fatalf("expected BOT_PRACTICE, got %v", got)
	}
	if got := parseGameModeParam("SPEED_DUEL"); got != GameMode_GAME_MODE_SPEED_DUEL {
		t.Fatalf("expected SPEED_DUEL, got %v", got)
	}
	if got := parseGameModeParam("unknown_mode"); got != GameMode_GAME_MODE_BATTLE_ROYALE {
		t.Fatalf("unknown mode should fall back to BATTLE_ROYALE, got %v", got)
	}

	br := getGameModeSpec(GameMode_GAME_MODE_BATTLE_ROYALE)
	if br.maxPlayers != 6 || br.soloBotFillTicks != 300 || br.coinMult != 1.0 || br.trophyMult != 1.0 {
		t.Fatalf("unexpected BattleRoyale spec: %+v", br)
	}
	bp := getGameModeSpec(GameMode_GAME_MODE_BOT_PRACTICE)
	if bp.maxPlayers != 6 || !bp.instantBotStart || bp.coinMult != 0.3 || bp.trophyMult != 0.0 {
		t.Fatalf("unexpected BotPractice spec: %+v", bp)
	}
	sd := getGameModeSpec(GameMode_GAME_MODE_SPEED_DUEL)
	if sd.maxPlayers != 2 || sd.maxRespawns != 0 || sd.initBoundX != 26.0 || sd.initBoundZ != 13.0 || sd.durationTicks != 1800 {
		t.Fatalf("unexpected SpeedDuel spec: %+v", sd)
	}
}

// 2. JoinQueueReq 및 RoomSnapshot(game_mode, max_players) Protobuf 왕복 직렬화 검증
func TestGameModeProtobufRoundTrip(t *testing.T) {
	cm := &ClientMessage{
		Payload: &ClientMessage_JoinQueue{
			JoinQueue: &JoinQueueReq{GameMode: GameMode_GAME_MODE_SPEED_DUEL},
		},
	}
	raw, err := proto.Marshal(cm)
	if err != nil {
		t.Fatalf("marshal ClientMessage failed: %v", err)
	}
	decoded := &ClientMessage{}
	if err := proto.Unmarshal(raw, decoded); err != nil {
		t.Fatalf("unmarshal ClientMessage failed: %v", err)
	}
	if decoded.GetJoinQueue().GetGameMode() != GameMode_GAME_MODE_SPEED_DUEL {
		t.Fatalf("expected SPEED_DUEL, got %v", decoded.GetJoinQueue().GetGameMode())
	}

	sm := &ServerMessage{
		Payload: &ServerMessage_Snapshot{
			Snapshot: &RoomSnapshot{
				GameMode:   GameMode_GAME_MODE_BOT_PRACTICE,
				MaxPlayers: 6,
				SafeBoundX: 50,
				SafeBoundZ: 25,
			},
		},
	}
	sRaw, err := proto.Marshal(sm)
	if err != nil {
		t.Fatalf("marshal ServerMessage failed: %v", err)
	}
	sDec := &ServerMessage{}
	if err := proto.Unmarshal(sRaw, sDec); err != nil {
		t.Fatalf("unmarshal ServerMessage failed: %v", err)
	}
	if sDec.GetSnapshot().GetGameMode() != GameMode_GAME_MODE_BOT_PRACTICE || sDec.GetSnapshot().GetMaxPlayers() != 6 {
		t.Fatalf("unexpected decoded snapshot metadata: mode=%v max=%d", sDec.GetSnapshot().GetGameMode(), sDec.GetSnapshot().GetMaxPlayers())
	}
}

// 3. 모드별 매칭 큐 완전 분리 및 SwitchMode 대기실 전환 검증
func TestGameModeQueueIsolationAndSwitchMode(t *testing.T) {
	rm := newTestRoomManager()
	cBR := newMockClient(1001)
	cSD := newMockClient(1002)
	cBR2 := newMockClient(1003)

	rBR, _ := rm.JoinWithMode(cBR, GameMode_GAME_MODE_BATTLE_ROYALE)
	rSD, _ := rm.JoinWithMode(cSD, GameMode_GAME_MODE_SPEED_DUEL)
	rBR2, _ := rm.JoinWithMode(cBR2, GameMode_GAME_MODE_BATTLE_ROYALE)
	defer func() {
		rm.closeRoom(rBR)
		rm.closeRoom(rSD)
	}()

	if rBR == rSD {
		t.Fatalf("BATTLE_ROYALE and SPEED_DUEL players must never share a room")
	}
	if rBR != rBR2 {
		t.Fatalf("two BATTLE_ROYALE players should be matched into the same waiting room")
	}

	// 대기 중인 cBR2 가 스피드 듀얼 큐로 전환하면 cSD 와 같은 스피드 듀얼 방에 합류해야 합니다.
	switched := rm.SwitchMode(rBR2, cBR2, GameMode_GAME_MODE_SPEED_DUEL)
	if switched != rSD {
		t.Fatalf("expected SwitchMode to move player into waiting SPEED_DUEL room")
	}
	if rBR.Count() != 1 || rSD.Count() != 2 {
		t.Fatalf("unexpected room counts after SwitchMode: BR=%d SD=%d", rBR.Count(), rSD.Count())
	}
}

// 4. 봇 연습전: 1인 입장 즉시 AI 봇 5기(음수 ID) 충원 + 매치 즉시 시작 + 이탈 시 좀비 방 즉시 정리 검증
func TestBotPracticeInstantStartAndZombieCleanup(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(2001)
	c2 := newMockClient(2002)

	r1, resumed := rm.JoinWithMode(c1, GameMode_GAME_MODE_BOT_PRACTICE)
	if resumed {
		t.Fatalf("expected fresh room for bot practice")
	}
	// 두 번째 봇 연습전 유저는 별도의 1인 전용 방으로 배정되어야 합니다.
	r2, _ := rm.JoinWithMode(c2, GameMode_GAME_MODE_BOT_PRACTICE)
	defer rm.closeRoom(r2)
	if r1 == r2 {
		t.Fatalf("BOT_PRACTICE rooms must be isolated per solo player")
	}

	r1.mu.Lock()
	started := r1.started
	totalMembers := len(r1.members)
	humanConnected := r1.connectedCountLocked()
	botCount := 0
	for id, m := range r1.members {
		if m.isBot {
			botCount++
			if id >= 0 {
				t.Fatalf("AI bot must use negative player_id, got %d", id)
			}
		}
	}
	r1.mu.Unlock()

	if !started || totalMembers != 6 || humanConnected != 1 || botCount != 5 {
		t.Fatalf("expected instant 1 human + 5 bots started, got started=%v total=%d human=%d bots=%d",
			started, totalMembers, humanConnected, botCount)
	}

	// 클라이언트가 받은 첫 스냅샷에 GameMode=BOT_PRACTICE, MaxPlayers=6, Phase=1 이 포함되어 있는지 확인합니다.
	msgs := drainMessages(t, c1)
	var snap *RoomSnapshot
	for _, msg := range msgs {
		if s := msg.GetSnapshot(); s != nil {
			snap = s
		}
	}
	if snap == nil || snap.GetGameMode() != GameMode_GAME_MODE_BOT_PRACTICE || snap.GetMaxPlayers() != 6 || snap.GetPhase() != 1 {
		t.Fatalf("expected initial bot practice snapshot with mode=BOT_PRACTICE max=6 phase=1, got %+v", snap)
	}

	// 실유저가 정상 이탈하면 5명의 AI 봇이 남아 있더라도 좀비 방이 즉시 삭제되어야 합니다.
	rm.LeaveNow(r1, c1)
	r1.mu.Lock()
	closed := r1.closed
	r1.mu.Unlock()
	if !closed {
		t.Fatalf("expected bot practice room to close immediately when sole human player leaves")
	}
}

// 5. 스피드 듀얼: 축소 자기장(±26x±13), 1인 대기 8초(160틱) 초과 시 AI 봇 1기 충원 및 0회 부활 검증
func TestSpeedDuelBoundsSoloBotFillAndNoRespawn(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(3001)
	r, _ := rm.JoinWithMode(c1, GameMode_GAME_MODE_SPEED_DUEL)
	defer rm.closeRoom(r)

	spec := getGameModeSpec(GameMode_GAME_MODE_SPEED_DUEL)
	bx0, bz0 := safeBoundsForModeTick(spec, 0)
	if bx0 != 26.0 || bz0 != 13.0 {
		t.Fatalf("expected SpeedDuel initial bounds 26x13, got %.1fx%.1f", bx0, bz0)
	}

	// 160틱(8초) 단독 대기 후 AI 봇 1기가 충원되며 즉시 시작되어야 합니다.
	r.mu.Lock()
	for i := 0; i < int(spec.soloBotFillTicks); i++ {
		r.stepLocked()
	}
	started := r.started
	count := len(r.members)
	respawns := r.members[3001].respawnsLeft
	// 몇 틱 더 진행해 AI 봇이 오류 없이 이동·교전하는지 확인합니다.
	for i := 0; i < 40; i++ {
		r.stepLocked()
	}
	r.mu.Unlock()

	if !started || count != 2 {
		t.Fatalf("expected SpeedDuel to start with 1 human + 1 bot after %d ticks, got started=%v count=%d",
			spec.soloBotFillTicks, started, count)
	}
	if respawns != 0 {
		t.Fatalf("expected SpeedDuel maxRespawns=0, got %d", respawns)
	}
}

// 6. 배틀로얄: 1인 단독 대기 15초(300틱) 초과 시 AI 봇 5기 충원 후 정상 시작 검증
func TestBattleRoyaleSoloBotFillAfterTimeout(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(4001)
	r, _ := rm.JoinWithMode(c1, GameMode_GAME_MODE_BATTLE_ROYALE)
	defer rm.closeRoom(r)

	spec := getGameModeSpec(GameMode_GAME_MODE_BATTLE_ROYALE)
	r.mu.Lock()
	for i := 0; i < int(spec.soloBotFillTicks)-1; i++ {
		r.stepLocked()
	}
	if r.started {
		r.mu.Unlock()
		t.Fatalf("should not start before soloBotFillTicks(%d)", spec.soloBotFillTicks)
	}
	r.stepLocked() // 300번째 틱
	started := r.started
	count := len(r.members)
	r.mu.Unlock()

	if !started || count != 6 {
		t.Fatalf("expected BattleRoyale to fill 5 bots and start at tick %d, got started=%v count=%d",
			spec.soloBotFillTicks, started, count)
	}
}

// 7. 모드별 보상 배율(배틀로얄 100%/100%, 봇 연습전 30%/0, 스피드 듀얼 60%/50%) 및 AI 봇 보상 0 검증
func TestModeMatchRewardMultipliers(t *testing.T) {
	baseCoins, baseTrophies := calculateMatchReward(1, 6, 3, 120.0)

	brCoins, brTrophies := calculateModeMatchReward(GameMode_GAME_MODE_BATTLE_ROYALE, 101, 1, 6, 3, 120.0)
	if brCoins != baseCoins || brTrophies != baseTrophies {
		t.Fatalf("BattleRoyale reward mismatch: got (%d,%d), want (%d,%d)", brCoins, brTrophies, baseCoins, baseTrophies)
	}

	bpCoins, bpTrophies := calculateModeMatchReward(GameMode_GAME_MODE_BOT_PRACTICE, 101, 1, 6, 3, 120.0)
	wantBpCoins := int64(math.Round(float64(baseCoins) * 0.3))
	if bpCoins != wantBpCoins || bpTrophies != 0 {
		t.Fatalf("BotPractice reward mismatch: got (%d,%d), want (%d,0)", bpCoins, bpTrophies, wantBpCoins)
	}

	sdCoins, sdTrophies := calculateModeMatchReward(GameMode_GAME_MODE_SPEED_DUEL, 101, 1, 2, 1, 60.0)
	sdBaseC, sdBaseT := calculateMatchReward(1, 2, 1, 60.0)
	if sdCoins != int64(math.Round(float64(sdBaseC)*0.6)) || sdTrophies != int64(math.Round(float64(sdBaseT)*0.5)) {
		t.Fatalf("SpeedDuel reward mismatch: got (%d,%d)", sdCoins, sdTrophies)
	}

	// 음수 ID AI 봇은 어떤 모드에서도 항상 코인 0, 트로피 0 이어야 합니다.
	botC, botT := calculateModeMatchReward(GameMode_GAME_MODE_BATTLE_ROYALE, -1, 1, 6, 5, 180.0)
	if botC != 0 || botT != 0 {
		t.Fatalf("AI bot must receive (0, 0) reward, got (%d, %d)", botC, botT)
	}
}
