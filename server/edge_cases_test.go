package main

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

// 테스트용 모의 Client 를 생성합니다. (실제 웹소켓 없이 send 우편함으로 서버 패킷을 검사합니다)
func newMockClient(playerID int64) *Client {
	return &Client{
		playerID: playerID,
		send:     make(chan []byte, sendQueueSize),
		done:     make(chan struct{}),
	}
}

// 모의 Client 우편함에서 현재 쌓여 있는 ServerMessage 를 모두 꺼냅니다.
func drainMessages(t *testing.T, c *Client) []*ServerMessage {
	t.Helper()
	var out []*ServerMessage
	for {
		select {
		case raw := <-c.send:
			msg := &ServerMessage{}
			if err := proto.Unmarshal(raw, msg); err != nil {
				t.Fatalf("failed to unmarshal server message: %v", err)
			}
			out = append(out, msg)
		default:
			return out
		}
	}
}

// 테스트 전용 RoomManager 를 생성합니다. (전역 roomManager 와 격리)
func newTestRoomManager() *RoomManager {
	return &RoomManager{
		playerRooms: map[int64]*Room{},
		nextRoomID:  1,
	}
}

// 1. 2인 매치 중 1명이 이탈하면 즉시 조기 종료되고, 이탈자도 순위표에 보존되는지 검증합니다.
func TestLeaveDownToOneEndsMatchImmediatelyAndPreservesRanking(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(101)
	c2 := newMockClient(102)

	room := &Room{id: 1, members: map[int64]*Member{}, stop: make(chan struct{})}
	rm.rooms = []*Room{room}
	rm.playerRooms[101] = room
	rm.playerRooms[102] = room

	m1 := &Member{playerID: 101, client: c1, spawnIndex: 0, hp: playerMaxHP, respawnsLeft: maxRespawns, level: 1, nextExp: baseNextExp}
	m2 := &Member{playerID: 102, client: c2, spawnIndex: 1, hp: playerMaxHP, respawnsLeft: maxRespawns, level: 1, nextExp: baseNextExp}
	room.members[101] = m1
	room.members[102] = m2

	room.mu.Lock()
	room.startMatchLocked()
	room.matchTick = 400 // 20초 경과
	m1.kills = 2
	m2.kills = 1
	room.mu.Unlock()
	drainMessages(t, c1)

	// 플레이어 102 즉시 이탈
	rm.LeaveNow(room, c2)

	room.mu.Lock()
	ended := room.ended
	departedLen := len(room.departed)
	room.mu.Unlock()

	if !ended {
		t.Fatalf("expected match to end immediately when down to 1 player")
	}
	if departedLen != 1 {
		t.Fatalf("expected 1 departed player record, got %d", departedLen)
	}

	msgs := drainMessages(t, c1)
	var matchEnd *MatchEnd
	for _, msg := range msgs {
		if me := msg.GetMatchEnd(); me != nil {
			matchEnd = me
		}
	}
	if matchEnd == nil {
		t.Fatalf("expected remaining player to receive MatchEnd immediately")
	}
	if matchEnd.WinnerId != 101 {
		t.Fatalf("expected WinnerId=101, got %d", matchEnd.WinnerId)
	}
	if len(matchEnd.Rankings) != 2 {
		t.Fatalf("expected 2 ranking entries (including departed player), got %d", len(matchEnd.Rankings))
	}
	if matchEnd.Rankings[0].PlayerId != 101 || matchEnd.Rankings[1].PlayerId != 102 {
		t.Fatalf("unexpected ranking order: 1st=%d, 2nd=%d", matchEnd.Rankings[0].PlayerId, matchEnd.Rankings[1].PlayerId)
	}
}

// 2. 인게임 매치 중 접속 유저가 전원 이탈하면 방과 장부가 즉시 정리되는지 검증합니다.
func TestAllPlayersLeaveClosesRoomImmediately(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(201)
	c2 := newMockClient(202)

	room := &Room{id: 1, members: map[int64]*Member{}, stop: make(chan struct{})}
	rm.rooms = []*Room{room}
	rm.playerRooms[201] = room
	rm.playerRooms[202] = room
	room.members[201] = &Member{playerID: 201, client: c1, hp: playerMaxHP, level: 1, nextExp: baseNextExp}
	room.members[202] = &Member{playerID: 202, client: c2, hp: playerMaxHP, level: 1, nextExp: baseNextExp}

	room.mu.Lock()
	room.startMatchLocked()
	room.mu.Unlock()

	rm.LeaveNow(room, c1)
	rm.LeaveNow(room, c2)

	rm.mu.Lock()
	roomsLeft := len(rm.rooms)
	mappedLeft := len(rm.playerRooms)
	rm.mu.Unlock()

	room.mu.Lock()
	closed := room.closed
	room.mu.Unlock()

	if !closed || roomsLeft != 0 || mappedLeft != 0 {
		t.Fatalf("expected room closed and cleaned up, got closed=%v rooms=%d mapped=%d", closed, roomsLeft, mappedLeft)
	}
}

// 3. 이미 종료된 방에서 마지막 접속자가 Detach(비정상 종료)해도 10초/15초 대기 없이 즉시 정리되는지 검증합니다.
func TestEndedRoomClosesImmediatelyWhenAllDisconnect(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(301)

	room := &Room{id: 1, members: map[int64]*Member{}, stop: make(chan struct{}), started: true, ended: true}
	rm.rooms = []*Room{room}
	rm.playerRooms[301] = room
	room.members[301] = &Member{playerID: 301, client: c1, hp: playerMaxHP}

	rm.Detach(room, c1)

	rm.mu.Lock()
	roomsLeft := len(rm.rooms)
	rm.mu.Unlock()
	room.mu.Lock()
	closed := room.closed
	room.mu.Unlock()

	if !closed || roomsLeft != 0 {
		t.Fatalf("expected ended room with 0 connected clients to close immediately, closed=%v rooms=%d", closed, roomsLeft)
	}
}

// 4. 대기실(!started)에서 비정상 단절(Detach) 시 유령 인원이 즉시 제거되어 1인 매치 시작을 막는지 검증합니다.
func TestLobbyDetachRemovesGhostAndPreventsSoloStart(t *testing.T) {
	rm := newTestRoomManager()
	c1 := newMockClient(401)
	c2 := newMockClient(402)

	room := &Room{id: 1, members: map[int64]*Member{}, stop: make(chan struct{})}
	rm.rooms = []*Room{room}
	rm.playerRooms[401] = room
	rm.playerRooms[402] = room
	room.members[401] = &Member{playerID: 401, client: c1, hp: playerMaxHP}
	room.members[402] = &Member{playerID: 402, client: c2, hp: playerMaxHP}

	// 대기 중 c2 연결 끊김 -> 유예 없이 즉시 제거되어야 함
	rm.Detach(room, c2)

	room.mu.Lock()
	for i := 0; i < lobbyWaitTicks+20; i++ {
		room.stepLocked()
	}
	started := room.started
	count := len(room.members)
	room.mu.Unlock()

	if count != 1 {
		t.Fatalf("expected 1 remaining lobby member after detach, got %d", count)
	}
	if started {
		t.Fatalf("lobby must not start a match with only 1 connected player")
	}
}

// 5. 영구 탈락 시 대기 중인 레벨업 카드 선택지와 대기열이 즉시 정리되고 SelectCard 가 차단되는지 검증합니다.
func TestEliminatedPlayerClearsPendingCardsAndRejectsSelect(t *testing.T) {
	c1 := newMockClient(501)
	r := newTestRoom() // matchTick = phase1EndTick (Phase 2 -> 사망 시 영구 탈락)
	m1 := addTestMember(r, 501, 0, 0)
	m1.client = c1
	m1.pending = []int{0, 1, 2}
	m1.pendingUntil = r.matchTick + choiceTimeout
	m1.levelUpQueue = 2

	r.applyDamageLocked(m1, playerMaxHP+50, 0)

	if !m1.eliminated || !m1.isDead {
		t.Fatalf("expected player to be permanently eliminated in Phase 2")
	}
	if len(m1.pending) != 0 || m1.levelUpQueue != 0 {
		t.Fatalf("expected pending cards and levelUpQueue cleared on elimination, got pending=%v queue=%d", m1.pending, m1.levelUpQueue)
	}

	// 설령 수동으로 SelectCard 패킷이 들어와도 무시되어야 합니다.
	r.SelectCard(c1, 0)
	if m1.cards[0] != 0 {
		t.Fatalf("eliminated player must not receive card upgrades")
	}
}

// 6. Phase 1 임시 사망 중에는 카드 선택/자동 선택이 유예되고, 부활 시 팝업이 다시 전송되는지 검증합니다.
func TestPhase1DeathPausesAutoPickAndResendsOnRespawn(t *testing.T) {
	c1 := newMockClient(601)
	r := &Room{
		id:        1,
		members:   map[int64]*Member{},
		stop:      make(chan struct{}),
		started:   true,
		matchTick: 100, // Phase 1
	}
	m1 := addTestMember(r, 601, 0, 0)
	m1.client = c1
	m1.pending = []int{0, 1, 2}
	m1.pendingUntil = 110 // 10틱 후 만료 예정

	// Phase 1 사망 (3초 = 60틱 뒤 부활 예정)
	r.applyDamageLocked(m1, playerMaxHP+10, 0)
	if !m1.isDead || m1.eliminated {
		t.Fatalf("expected temporary death in Phase 1, dead=%v elim=%v", m1.isDead, m1.eliminated)
	}

	// 사망 중 카드 선택 요청은 차단
	r.SelectCard(c1, 1)
	if m1.cards[1] != 0 {
		t.Fatalf("dead player must not pick card while dead")
	}

	// 원래 만료 시각(110)을 지나도 사망 중에는 자동 선택되지 않고 유지됨
	r.matchTick = 140
	r.stepAutoPickLocked()
	if len(m1.pending) != 3 || m1.cards[0] != 0 {
		t.Fatalf("expected pending cards preserved during temporary death, pending=%v c01=%d", m1.pending, m1.cards[0])
	}
	drainMessages(t, c1)

	// 부활 시각 도달 -> 부활 + 선택지 재전송 + 타이머 갱신
	r.matchTick = m1.respawnAtTick
	r.stepRespawnLocked()
	if m1.isDead {
		t.Fatalf("expected player respawned")
	}
	if m1.pendingUntil != r.matchTick+choiceTimeout {
		t.Fatalf("expected pendingUntil refreshed to %d, got %d", r.matchTick+choiceTimeout, m1.pendingUntil)
	}
	msgs := drainMessages(t, c1)
	foundChoices := false
	for _, msg := range msgs {
		if lc := msg.GetLevelUpChoices(); lc != nil && lc.TargetPlayerId == 601 && len(lc.CardIds) == 3 {
			foundChoices = true
		}
	}
	if !foundChoices {
		t.Fatalf("expected LevelUpChoices to be resent upon Phase 1 respawn")
	}
}

// 7. 이미 종료된 방에 기록이 남은 플레이어가 재접속(Join)하면 종료된 방에 갇히지 않고 새 방으로 배정되는지 검증합니다.
func TestReconnectToEndedRoomAssignsFreshRoom(t *testing.T) {
	rm := newTestRoomManager()
	endedRoom := &Room{id: 1, members: map[int64]*Member{}, stop: make(chan struct{}), started: true, ended: true}
	endedRoom.members[701] = &Member{playerID: 701}
	rm.rooms = []*Room{endedRoom}
	rm.playerRooms[701] = endedRoom

	c1 := newMockClient(701)
	joinedRoom, resumed := rm.Join(c1)
	defer func() {
		rm.closeRoom(joinedRoom)
	}()

	if resumed {
		t.Fatalf("must not resume into an already ended room")
	}
	if joinedRoom == endedRoom {
		t.Fatalf("expected a fresh room instead of endedRoom")
	}
}
