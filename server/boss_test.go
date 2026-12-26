package main

import (
	"math"
	"testing"
)

func newTestRoom() *Room {
	return &Room{
		id:        1,
		members:   map[int64]*Member{},
		stop:      make(chan struct{}),
		started:   true,
		matchTick: phase1EndTick,
	}
}

func addTestMember(r *Room, id int64, x, z float32) *Member {
	m := &Member{
		playerID:     id,
		x:            x,
		z:            z,
		hp:           playerMaxHP,
		respawnsLeft: maxRespawns,
		level:        1,
		nextExp:      baseNextExp,
	}
	r.members[id] = m
	return m
}

func TestBossSpreadShot(t *testing.T) {
	// 일반 상태: 3발, 보스 ID 소유, hostile
	r := newTestRoom()
	addTestMember(r, 1, 5, 0)
	b := r.newMobLocked(mobBoss, 0, 0, bossHP, bossRadius)
	b.nextDash = r.matchTick + 9999
	b.nextMeteor = r.matchTick + 9999
	r.mobs = append(r.mobs, b)

	r.stepBossLocked(b)
	if len(r.projectiles) != bossSpreadCount {
		t.Fatalf("expected %d projectiles, got %d", bossSpreadCount, len(r.projectiles))
	}
	for _, p := range r.projectiles {
		if !p.hostile || p.ownerID != b.id {
			t.Fatalf("unexpected projectile flags: hostile=%v ownerID=%d (boss=%d)", p.hostile, p.ownerID, b.id)
		}
	}

	// 광폭화 상태: 5발
	r2 := newTestRoom()
	addTestMember(r2, 1, 5, 0)
	b2 := r2.newMobLocked(mobBoss, 0, 0, bossHP, bossRadius)
	b2.enraged = true
	b2.nextDash = r2.matchTick + 9999
	b2.nextMeteor = r2.matchTick + 9999
	r2.mobs = append(r2.mobs, b2)

	r2.stepBossLocked(b2)
	if len(r2.projectiles) != bossRageSpreadCount {
		t.Fatalf("expected %d enraged projectiles, got %d", bossRageSpreadCount, len(r2.projectiles))
	}
}

func TestBossBulletIgnoresMobs(t *testing.T) {
	r := newTestRoom()
	b := r.newMobLocked(mobBoss, 0, 0, bossHP, bossRadius)
	d := r.newMobLocked(mobDrone, 2, 0, droneHP, droneRadius)
	r.mobs = append(r.mobs, b, d)

	r.projectiles = append(r.projectiles, &projectile{
		id:         1,
		ownerID:    b.id,
		hostile:    true,
		x:          0,
		z:          0,
		dx:         1,
		dz:         0,
		step:       float32(bossBulletSpeed * fixedDeltaTime),
		maxRange:   bossBulletRange,
		radius:     bossBulletRadius,
		damage:     bossBulletDamage,
		pierceLeft: 1,
	})

	for i := 0; i < 10; i++ {
		r.stepProjectilesLocked()
	}
	if d.hp != droneHP || !d.alive {
		t.Fatalf("boss bullet damaged drone: hp=%v alive=%v", d.hp, d.alive)
	}
}

func TestBossTelegraphAndDash(t *testing.T) {
	r := newTestRoom()
	p := addTestMember(r, 1, 6, 0)
	b := r.newMobLocked(mobBoss, 0, 0, bossHP, bossRadius)
	b.nextSpread = r.matchTick + 9999
	b.nextMeteor = r.matchTick + 9999
	r.mobs = append(r.mobs, b)

	// 전조 진입
	r.stepBossLocked(b)
	if b.bossState != bossStateTelegraph {
		t.Fatalf("expected telegraph state, got %d", b.bossState)
	}
	startX, startZ := b.x, b.z

	// 정확히 19틱 더 진행하면 아직 전조 상태이고 위치 불변
	for i := 1; i < bossTelegraphTicks; i++ {
		r.matchTick++
		r.stepBossLocked(b)
		if b.bossState != bossStateTelegraph {
			t.Fatalf("left telegraph early at tick offset %d: state=%d", i, b.bossState)
		}
		if b.x != startX || b.z != startZ {
			t.Fatalf("boss moved during telegraph: (%v,%v) -> (%v,%v)", startX, startZ, b.x, b.z)
		}
	}

	// 20번째 틱에 돌진 시작
	r.matchTick++
	r.stepBossLocked(b)
	if b.bossState != bossStateDash {
		t.Fatalf("expected dash state at tick %d, got %d", bossTelegraphTicks, b.bossState)
	}

	// 돌진 완료까지 진행
	for i := 0; i < 40 && b.bossState == bossStateDash; i++ {
		r.matchTick++
		r.stepBossLocked(b)
	}
	if b.bossState != bossStateIdle {
		t.Fatalf("expected idle state after dash, got %d", b.bossState)
	}
	if p.hp >= playerMaxHP {
		t.Fatalf("expected player to take dash damage, hp=%v", p.hp)
	}
	if p.x <= 6 {
		t.Fatalf("expected player to be knocked back along +X, x=%v", p.x)
	}
}

func TestBossDashClamp(t *testing.T) {
	tx, tz := clampBossPoint(30, 20)
	if d := math.Hypot(float64(tx), float64(tz)); d > bossLeash+1e-3 {
		t.Fatalf("clamped boss point exceeds leash: (%v,%v) dist=%v", tx, tz, d)
	}
	if absF32(tx) > mapLimitXF32-bossRadius+1e-3 || absF32(tz) > mapLimitZF32-bossRadius+1e-3 {
		t.Fatalf("clamped boss point exceeds map bounds: (%v,%v)", tx, tz)
	}

	r := newTestRoom()
	edgePlayer := addTestMember(r, 1, mapLimitXF32-0.5, mapLimitZF32-0.5)
	knockbackPlayer(edgePlayer, mapLimitXF32-1.5, mapLimitZF32-1.5, 1, 1, bossDashKnockback)
	if absF32(edgePlayer.x) > mapLimitXF32 || absF32(edgePlayer.z) > mapLimitZF32 {
		t.Fatalf("knocked back player exceeds map bounds: (%v,%v)", edgePlayer.x, edgePlayer.z)
	}
}

func TestBossMeteorHostile(t *testing.T) {
	r := newTestRoom()
	p := addTestMember(r, 1, 3, 0)
	d := r.newMobLocked(mobDrone, 3, 0, droneHP, droneRadius)
	r.mobs = append(r.mobs, d)

	r.meteors = append(r.meteors, &meteor{
		x:       3,
		z:       0,
		at:      r.tick + 1,
		ownerID: mobIDBase + 99,
		damage:  bossMeteorDamage,
		radius:  bossMeteorRadius,
		hostile: true,
	})

	r.tick++
	r.stepSkillsLocked()
	if p.hp != playerMaxHP-bossMeteorDamage {
		t.Fatalf("expected player hp %v, got %v", playerMaxHP-bossMeteorDamage, p.hp)
	}
	if d.hp != droneHP || !d.alive {
		t.Fatalf("boss meteor damaged drone: hp=%v alive=%v", d.hp, d.alive)
	}
}
