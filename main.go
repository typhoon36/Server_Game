// 이 파일은 실행 가능한 프로그램(main)의 코드라는 선언입니다.
package main

// 이 코드에서 가져다 쓸 도구(라이브러리) 목록입니다.
import (
	"context"       // 작업에 "제한시간"을 걸어 주는 도구입니다. (Go 기본 내장)
	"crypto/rand"   // 예측 불가능한 진짜 무작위 값을 만드는 도구입니다. (토큰 생성용, Go 기본 내장)
	"database/sql"  // 데이터베이스를 다루는 Go 표준 도구입니다. (Go 기본 내장)
	"encoding/hex"  // 바이트 데이터를 16진수 글자로 바꾸는 도구입니다. (Go 기본 내장)
	"errors"        // 오류의 종류를 비교하는 도구입니다. (Go 기본 내장)
	"io"            // 데이터를 읽는 기본 도구입니다.
	"log"           // 화면(터미널)에 기록을 남기는 도구입니다.
	"math"          // 수학 도구입니다. (정규화, 거리 계산용, Go 기본 내장)
	mrand "math/rand" // 부활 위치를 무작위로 고르는 도구입니다. (토큰용 crypto/rand 와 이름이 겹쳐 mrand 라고 부릅니다, Go 기본 내장)
	"net"           // IP 주소를 해석하는 도구입니다. (Go 기본 내장)
	"net/http"      // 웹 서버(HTTP)를 만드는 기본 도구입니다.
	"os"            // 운영체제 환경변수를 읽는 도구입니다.
	"sort"          // 최종 순위를 정렬하는 도구입니다. (Go 기본 내장)
	"strconv"       // 숫자와 글자를 서로 바꾸는 도구입니다. (Go 기본 내장)
	"strings"       // 글자를 다듬고 비교하는 도구입니다. (Go 기본 내장)
	"sync"          // 여러 접속이 같은 데이터를 건드릴 때 줄 세우는 도구입니다.
	"time"          // 시간(타이머, 제한시간 등)을 다루는 도구입니다.

	"github.com/gorilla/websocket"     // 실시간 통신(WebSocket) 외부 라이브러리입니다.
	_ "github.com/lib/pq"              // PostgreSQL 연결 드라이버입니다. (_ 는 "등록만 한다"는 뜻입니다)
	"github.com/redis/go-redis/v9"     // Redis 연결 외부 라이브러리입니다.
	"google.golang.org/protobuf/proto" // 패킷 포장/개봉 외부 라이브러리입니다.
)

// ===================== 설정 상수(바뀌지 않는 값) =====================

// 네트워크·보안 관련 설정값 묶음입니다.
const (
	maxRoomPlayers    = 6                     // [13단계] 방 하나의 최대 인원입니다. (6인 개인전. 재접속 대기 중인 사람도 자리를 차지합니다)
	writeTimeout      = 3 * time.Second       // 한 명에게 패킷을 보낼 때 기다려 주는 최대 시간입니다.
	maxPacketSize     = 4096                  // 웹소켓으로 받을 수 있는 패킷 1개의 최대 크기(바이트)입니다.
	maxDeviceIDLength = 128                   // 기기 ID의 최대 글자 수입니다.
	graceDuration     = 15 * time.Second      // 연결이 끊긴 유저의 자리를 비워 두고 기다려 주는 시간입니다.
	pingInterval      = 15 * time.Second      // 서버가 "살아 있나요?" 확인 신호를 보내는 간격입니다.
	pongWait          = 45 * time.Second      // 이 시간 동안 응답이 없으면 연결이 죽은 것으로 판단합니다.
	sendQueueSize     = 64                    // 접속자 한 명당 보낼 패킷을 쌓아 두는 대기열 크기입니다.
)

// 고정 틱 관련 설정값 묶음입니다. (클라이언트도 반드시 같은 값을 써야 합니다)
const (
	fixedDeltaTime  = 0.05                  // [고정 틱] 한 틱이 나타내는 게임 속 시간(초)입니다. 20Hz = 0.05초.
	tickInterval    = 50 * time.Millisecond // [고정 틱] 서버 틱의 실제 간격입니다. (fixedDeltaTime 과 같은 값)
	serverMoveSpeed = 5.0                   // [고정 틱] 이동 속도(m/초)입니다. 클라이언트와 반드시 같아야 합니다.
	mapLimit        = 30.0                  // [13단계] 맵 경계입니다. 60m x 60m 아레나이므로 x, z 는 -30 ~ +30 입니다.
	maxCatchUpTicks = 3                     // [고정 틱] 서버가 밀렸을 때 한 번에 따라잡을 수 있는 최대 틱 수입니다.
	maxInputQueue   = 16                    // [고정 틱] 유저 한 명당 처리 대기 입력의 최대 개수입니다.

	maxInputsPerSec   = 120       // [안티치트] 초당 허용하는 패킷 수입니다. 넘는 패킷은 무시합니다. (이동 20개 + 공격 몇 개가 정상)
	inputFloodKick    = 600       // [안티치트] 초당 이 수를 넘게 보내면 도배 공격으로 보고 접속을 끊습니다.
	maxInputMagnitude = 1000000.0 // [안티치트] 입력값 한 개의 절댓값이 이보다 크면 비정상으로 보고 버립니다.
)

// 전투 관련 설정값 묶음입니다. (GDD v1.0 확정 수치)
const (
	playerMaxHP  = 100.0 // [13단계] 플레이어 최대 체력입니다.
	playerRadius = 0.5   // [13단계] 플레이어 피격 반경(m)입니다.

	attackCooldownTicks = 10   // [전투] 공격 쿨타임입니다. 10틱 = 0.5초.
	autoAimRange        = 15.0 // [전투] 오토에임이 적을 찾는 반경(m)입니다.

	projectileSpeed  = 18.0  // [전투] 투사체 속도(m/초)입니다.
	projectileRange  = 15.0  // [전투] 투사체 최대 사거리(m)입니다.
	projectileRadius = 0.4   // [전투] 투사체 충돌 반경(m)입니다.
	projectileDamage = 25.0  // [전투] 투사체 1발의 공격력입니다.
	maxProjectiles   = 200   // [안전장치] 방 하나에 동시에 존재할 수 있는 투사체의 최대 개수입니다.
)

// 매치 진행 관련 설정값 묶음입니다. (모든 시간은 "틱" 단위이며 1초 = 20틱입니다)
const (
	minPlayersToStart = 2    // [매치] 매치를 시작하기 위한 최소 인원입니다.
	lobbyWaitTicks    = 200  // [매치] 최소 인원이 모인 뒤 시작까지 기다리는 시간입니다. 200틱 = 10초. (6명이 차면 즉시 시작)
	phase1EndTick     = 1200 // [매치] Phase 1(파밍기)이 끝나는 틱입니다. 1:00 = 1200틱.
	phase2EndTick     = 3000 // [매치] Phase 2(압박기)가 끝나는 틱입니다. 2:30 = 3000틱.
	matchDurationTicks = 4200 // [매치] 매치 전체 길이입니다. 3:30 = 4200틱. 이때 시간 종료입니다.
	phase2EndBound    = 10.0 // [자기장] Phase 2 종료 시점의 안전 구역 반변 길이(m)입니다. (30 -> 10)
	phase3EndBound    = 3.0  // [자기장] Phase 3 종료 시점의 안전 구역 반변 길이(m)입니다. (10 -> 3)
	zoneDamageIntervalTicks = 20   // [자기장] 장외 피해를 주는 간격입니다. 20틱 = 1초.
	zoneDamagePhase12 = 10.0 // [자기장] Phase 1~2 의 장외 피해(최대 체력의 10%)입니다.
	zoneDamagePhase3  = 20.0 // [자기장] Phase 3 의 장외 피해(최대 체력의 20%)입니다.
	respawnDelayTicks = 60   // [부활] 사망 후 부활까지의 시간입니다. 60틱 = 3초.
	maxRespawns       = 1    // [부활] Phase 1 에서 부활할 수 있는 횟수입니다. (1회 한정)
	endLingerTicks    = 200  // [매치] 매치 종료 후 방을 닫기까지 기다리는 시간입니다. 200틱 = 10초.
	baseNextExp       = 100  // [성장] 14단계 전까지 쓰는 임시 "다음 레벨 필요 경험치"입니다.
)

// 보안·DB 관련 설정값 묶음입니다.
const (
	tokenTTL          = 1 * time.Hour // [보안] 세션 토큰의 유효 시간입니다. Redis 가 이 시간이 지나면 토큰을 지웁니다.
	defaultListenAddr = ":8080"       // 서버가 접속을 기다릴 기본 주소입니다.

	loginRatePerSec      = 2.0              // [보안] 한 IP 가 1초에 보낼 수 있는 평균 로그인 요청 수입니다.
	loginBurst           = 5.0              // [보안] 한 IP 가 한꺼번에 몰아서 보낼 수 있는 최대 로그인 요청 수입니다.
	limiterCleanInterval = 1 * time.Minute  // [보안] 오래된 IP 기록을 청소하는 간격입니다.
	limiterIdleTTL       = 10 * time.Minute // [보안] 이 시간 동안 요청이 없던 IP 기록은 지웁니다.
	headerReadTimeout    = 10 * time.Second // [보안] 요청 헤더를 이 시간 안에 못 받으면 연결을 끊습니다.

	dbTimeout    = 3 * time.Second  // [DB] DB/Redis 작업 1번에 기다려 주는 최대 시간입니다.
	startupWait  = 30 * time.Second // [DB] 서버 시작 때 DB/Redis 가 준비되기를 기다려 주는 최대 시간입니다.
	startupRetry = 2 * time.Second  // [DB] 시작 때 연결에 실패하면 다시 시도하는 간격입니다.

	defaultRedisAddr = "127.0.0.1:6379" // [DB] Redis 접속 주소 기본값입니다. (도커에서는 compose 가 redis:6379 를 지정합니다)
)

// [고정 틱 핵심] 한 틱에 움직이는 거리입니다. 속도 5.0 × 0.05 = 0.25m 입니다. (컴파일 때 정확히 계산됩니다)
const moveStepPerTick float32 = serverMoveSpeed * fixedDeltaTime

// [전투] 투사체가 한 틱에 날아가는 거리입니다. 속도 18.0 × 0.05 = 0.9m 입니다.
const projectileStepPerTick float32 = projectileSpeed * fixedDeltaTime

// 맵 경계를 float32 로 바꿔 둔 값입니다. (좌표가 float32 이므로 같은 형태로 비교하기 위함)
const mapLimitF32 float32 = mapLimit

// [보안] 쿼리 토큰(?token=...) 허용 여부입니다. 기본 false 이며 환경변수 ALLOW_QUERY_TOKEN=true 일 때만 켭니다.
var allowQueryToken = false

// [13단계] 6인 스폰 포인트입니다. 반경 24m 의 정육각형 꼭짓점 6개입니다. (x, z 순서, 높이 y 는 0)
// 24 × cos/sin(0°, 60°, 120°, 180°, 240°, 300°) 로 계산한 값입니다. (24 × 0.866 = 20.785)
var spawnPoints = [maxRoomPlayers][2]float32{
	{24, 0},        // 0° 꼭짓점입니다.
	{12, 20.785},   // 60° 꼭짓점입니다.
	{-12, 20.785},  // 120° 꼭짓점입니다.
	{-24, 0},       // 180° 꼭짓점입니다.
	{-12, -20.785}, // 240° 꼭짓점입니다.
	{12, -20.785},  // 300° 꼭짓점입니다.
}

// ===================== 실제 접속자 IP 추출 =====================

// 이 IP 가 "우리가 믿는 프록시(Caddy)"의 주소인지 판단하는 함수입니다.
func isTrustedProxy(ip net.IP) bool {
	// 루프백, 사설망, 링크로컬 중 하나라면 프록시로 믿습니다.
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

// 요청을 보낸 "진짜 사용자"의 IP 를 알아내는 함수입니다.
func getClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr) // "주소:포트" 에서 주소 부분만 떼어 냅니다.
	// 떼어 내지 못했다면
	if err != nil {
		host = r.RemoteAddr // 받은 값을 그대로 주소로 씁니다.
	}
	peer := net.ParseIP(host) // 서버에 직접 연결한 쪽의 주소를 IP 형태로 해석합니다.
	// 해석할 수 없는 값이라면
	if peer == nil {
		return host // 받은 글자를 그대로 돌려줍니다.
	}
	// 직접 연결한 쪽이 우리 프록시일 때만 전달 헤더를 읽습니다. (인터넷에서 직접 온 요청의 헤더는 위조일 수 있습니다)
	if isTrustedProxy(peer) {
		forwarded := r.Header.Get("X-Forwarded-For") // Caddy 가 붙여 준 "원래 접속자 IP 목록" 헤더입니다.
		// 헤더 값이 있다면
		if forwarded != "" {
			parts := strings.Split(forwarded, ",") // 쉼표로 나뉜 목록을 쪼갭니다.
			// 오른쪽(우리 프록시가 붙인 값)부터 왼쪽으로 훑어봅니다. (왼쪽 값은 사용자가 위조할 수 있습니다)
			for i := len(parts) - 1; i >= 0; i-- {
				candidate := net.ParseIP(strings.TrimSpace(parts[i])) // 공백을 지우고 IP 로 해석합니다.
				// 올바른 IP 라면
				if candidate != nil {
					return candidate.String() // 그 값을 진짜 접속자 IP 로 돌려줍니다.
				}
			}
		}
		realIP := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))) // 보조 헤더도 확인합니다.
		// 올바른 IP 라면
		if realIP != nil {
			return realIP.String() // 그 값을 돌려줍니다.
		}
	}
	return peer.String() // 헤더가 없거나 프록시가 아니라면 직접 연결한 주소를 돌려줍니다.
}

// ===================== 로그인 횟수 제한 (Rate Limiter) =====================

// IP 한 곳의 "요청 통장" 기록 양식입니다. (토큰 버킷 방식)
type ipBucket struct {
	tokens float64   // 지금 남아 있는 요청 가능 횟수입니다. 1 이상이면 요청 1번을 허용합니다.
	last   time.Time // 마지막으로 통장을 계산한 시각입니다.
}

// IP 별 요청 통장들을 관리하는 제한기 양식입니다.
type rateLimiter struct {
	mu      sync.Mutex           // 통장 목록을 한 번에 한 명씩만 고치게 하는 열쇠입니다.
	rate    float64              // 1초에 입금되는 횟수입니다.
	burst   float64              // 통장에 쌓일 수 있는 최대 횟수입니다.
	buckets map[string]*ipBucket // IP -> 그 IP 의 통장입니다.
}

// 새 제한기를 만들어 돌려주는 함수입니다.
func newRateLimiter(rate, burst float64) *rateLimiter {
	return &rateLimiter{
		rate:    rate,                   // 초당 입금 횟수를 기록합니다.
		burst:   burst,                  // 최대 잔액을 기록합니다.
		buckets: map[string]*ipBucket{}, // 빈 통장 목록을 만듭니다.
	}
}

// IPv6 는 앞 64비트(/64)가 한 사용자의 영역이므로 그 단위로 묶어서 셉니다. IPv4 는 그대로 씁니다.
func limiterKey(ip string) string {
	parsed := net.ParseIP(ip) // 글자를 IP 로 해석합니다.
	// 해석할 수 없거나 IPv4 라면
	if parsed == nil || parsed.To4() != nil {
		return ip // 받은 값을 그대로 열쇠로 씁니다.
	}
	return parsed.Mask(net.CIDRMask(64, 128)).String() // IPv6 는 앞 64비트만 남긴 값을 열쇠로 씁니다.
}

// 이 IP 의 요청을 허용할지 판단하는 함수입니다. true 면 허용, false 면 차단(429)입니다.
func (l *rateLimiter) Allow(ip string) bool {
	key := limiterKey(ip) // 통장을 찾을 열쇠를 정합니다.
	now := time.Now()     // 지금 시각입니다.

	l.mu.Lock()         // 통장 목록을 고치기 위해 열쇠를 잠급니다.
	defer l.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	b, ok := l.buckets[key] // 이 IP 의 통장을 찾습니다.
	// 처음 보는 IP 라면
	if !ok {
		b = &ipBucket{tokens: l.burst, last: now} // 통장을 가득 채워서 새로 만듭니다.
		l.buckets[key] = b                        // 통장 목록에 등록합니다.
	}

	elapsed := now.Sub(b.last).Seconds() // 마지막 계산 이후 흐른 시간(초)입니다.
	b.last = now                         // 계산 시각을 지금으로 갱신합니다.
	b.tokens += elapsed * l.rate         // 흐른 시간만큼 입금합니다.
	// 잔액이 최대치를 넘었다면
	if b.tokens > l.burst {
		b.tokens = l.burst // 최대치까지만 인정합니다.
	}
	// 잔액이 1회분 미만이라면
	if b.tokens < 1 {
		return false // 차단합니다.
	}
	b.tokens-- // 요청 1회분을 출금합니다.
	return true // 허용합니다.
}

// 오래 요청이 없던 IP 기록을 주기적으로 지우는 청소 고루틴입니다.
func (l *rateLimiter) janitor() {
	ticker := time.NewTicker(limiterCleanInterval) // 청소 시간마다 울리는 알람을 만듭니다.
	defer ticker.Stop()                            // 함수가 끝나면 알람을 끕니다.
	// 영원히 반복합니다.
	for range ticker.C {
		cutoff := time.Now().Add(-limiterIdleTTL) // 이 시각보다 오래된 기록은 지웁니다.
		removed := 0                              // 지운 개수를 셉니다.
		l.mu.Lock()                               // 통장 목록을 고치기 위해 열쇠를 잠급니다.
		// 모든 통장을 살펴봅니다.
		for key, b := range l.buckets {
			// 마지막 사용이 기준 시각보다 오래전이라면
			if b.last.Before(cutoff) {
				delete(l.buckets, key) // 통장을 지웁니다.
				removed++              // 지운 개수를 올립니다.
			}
		}
		l.mu.Unlock() // 열쇠를 풉니다.
		// 지운 것이 있다면
		if removed > 0 {
			log.Printf("[보안] 오래된 로그인 제한 기록 %d 개를 정리했습니다.", removed) // 기록을 남깁니다.
		}
	}
}

// 서버 전체에서 하나만 쓰는 로그인 횟수 제한기입니다. (초당 2회, 버스트 5회)
var loginLimiter = newRateLimiter(loginRatePerSec, loginBurst)

// ===================== 저장소(PostgreSQL, Redis) =====================

// 서버 전체에서 공유하는 저장소 연결입니다. (서버 시작 때 initStorage 가 채웁니다)
var (
	db  *sql.DB       // PostgreSQL 연결 통로입니다. (유저 영구 저장용)
	rdb *redis.Client // Redis 연결 통로입니다. (세션 토큰 저장용)
)

// 환경변수 값을 읽고, 비어 있으면 기본값을 돌려주는 도우미 함수입니다. (비밀이 아닌 설정에만 사용합니다)
func getEnv(name, fallback string) string {
	value := os.Getenv(name) // 환경변수 값을 읽습니다.
	// 비어 있다면
	if value == "" {
		return fallback // 기본값을 돌려줍니다.
	}
	return value // 설정된 값을 돌려줍니다.
}

// [보안] 반드시 있어야 하는 환경변수를 읽는 함수입니다. 비어 있으면 안내 문구를 남기고 서버를 즉시 중단합니다. (Fail-Fast)
func mustGetEnv(name, hint string) string {
	value := strings.TrimSpace(os.Getenv(name)) // 환경변수 값을 읽고 앞뒤 공백을 지웁니다.
	// 비어 있다면
	if value == "" {
		log.Fatalf("필수 환경변수 %s 가 비어 있습니다. %s (개발용 기본 비밀번호는 제거되었으므로, 값 없이는 서버를 시작하지 않습니다)", name, hint) // 이유를 알리고 종료합니다.
	}
	return value // 설정된 값을 돌려줍니다.
}

// Redis 에서 "토큰 -> 플레이어 번호"를 저장하는 열쇠 이름을 만듭니다.
func tokenKey(token string) string {
	return "token:" + token // 접두어 token: 을 붙입니다.
}

// Redis 에서 "플레이어 번호 -> 현재 토큰"을 저장하는 열쇠 이름을 만듭니다.
func playerTokenKey(playerID int64) string {
	return "player_token:" + strconv.FormatInt(playerID, 10) // 숫자를 글자로 바꿔 접두어 뒤에 붙입니다.
}

// PostgreSQL 과 Redis 에 연결하고, 유저 테이블을 자동으로 만드는 함수입니다. (서버 시작 때 1번 실행)
func initStorage() {
	// ---------- 0) [보안] 필수 설정 검사 (Fail-Fast) ----------
	databaseURL := mustGetEnv("DATABASE_URL", "예: postgres://사용자:비밀번호@postgres:5432/DB이름?sslmode=disable (docker-compose.yml 과 .env 를 확인하세요)")
	redisPassword := mustGetEnv("REDIS_PASSWORD", ".env 파일에 REDIS_PASSWORD 를 적었는지, compose 가 gameserver 에 전달하는지 확인하세요")
	redisAddr := getEnv("REDIS_ADDR", defaultRedisAddr) // Redis 주소는 비밀이 아니므로 기본값을 허용합니다.

	// ---------- 1) PostgreSQL 연결 ----------
	var err error                               // 오류를 담을 변수입니다.
	db, err = sql.Open("postgres", databaseURL) // 연결 통로를 만듭니다. (아직 실제로 접속하지 않습니다)
	// 통로 만들기부터 실패했다면
	if err != nil {
		log.Fatal("PostgreSQL 설정 오류: ", err) // 이유를 기록하고 서버를 종료합니다.
	}
	db.SetMaxOpenConns(20)                  // 동시에 열어 둘 수 있는 DB 연결의 최대 개수입니다.
	db.SetMaxIdleConns(5)                   // 놀고 있어도 유지해 둘 연결 개수입니다.
	db.SetConnMaxLifetime(30 * time.Minute) // 연결 하나를 최대 30분까지만 쓰고 새로 만듭니다.

	deadline := time.Now().Add(startupWait) // "여기까지만 기다린다"는 마감 시각입니다.
	// 마감 전까지 반복해서 접속을 시도합니다.
	for {
		ctx, cancel := context.WithTimeout(context.Background(), dbTimeout) // 이번 시도의 제한시간을 정합니다.
		err = db.PingContext(ctx)                                           // "접속 가능한가요?" 하고 한 번 두드려 봅니다.
		cancel()                                                            // 제한시간 장치를 정리합니다.
		// 접속에 성공했다면
		if err == nil {
			break // 반복을 끝냅니다.
		}
		// 마감 시각이 지났다면
		if time.Now().After(deadline) {
			log.Fatal("PostgreSQL 에 연결할 수 없습니다. DB 컨테이너 상태와 DATABASE_URL 을 확인하세요: ", err) // 안내하고 종료합니다.
		}
		log.Println("PostgreSQL 준비를 기다리는 중...") // 기다린다고 알립니다.
		time.Sleep(startupRetry)                        // 잠시 쉬었다가 다시 시도합니다.
	}
	log.Println("PostgreSQL 연결 성공") // 성공을 알립니다.

	// ---------- 2) 유저 테이블 자동 생성 (Auto-Migration) ----------
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // 테이블 생성에 줄 제한시간입니다.
	defer cancel()                                                           // 함수가 끝나면 제한시간 장치를 정리합니다.
	// 테이블이 없을 때만 만드는 SQL 입니다. (이미 있으면 아무 일도 하지 않습니다)
	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS players (
			id            BIGSERIAL    PRIMARY KEY,
			device_id     VARCHAR(128) NOT NULL UNIQUE,
			created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			last_login_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
		)`)
	// 테이블 생성에 실패했다면
	if err != nil {
		log.Fatal("players 테이블 생성 실패: ", err) // 이유를 기록하고 종료합니다.
	}
	log.Println("players 테이블 준비 완료") // 성공을 알립니다.

	// ---------- 3) Redis 연결 ----------
	rdb = redis.NewClient(&redis.Options{
		Addr:     redisAddr,     // Redis 주소입니다.
		Password: redisPassword, // Redis 비밀번호입니다. (위에서 비어 있지 않음을 확인했습니다)
	})
	deadline = time.Now().Add(startupWait) // Redis 용 마감 시각을 새로 정합니다.
	// 마감 전까지 반복해서 접속을 시도합니다.
	for {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), dbTimeout) // 이번 시도의 제한시간입니다.
		err = rdb.Ping(pingCtx).Err()                                               // 두드려 봅니다.
		pingCancel()                                                                // 제한시간 장치를 정리합니다.
		// 성공했다면
		if err == nil {
			break // 반복을 끝냅니다.
		}
		// 마감이 지났다면
		if time.Now().After(deadline) {
			log.Fatal("Redis 에 연결할 수 없습니다. Redis 컨테이너 상태와 REDIS_ADDR, REDIS_PASSWORD 를 확인하세요: ", err) // 안내하고 종료합니다.
		}
		log.Println("Redis 준비를 기다리는 중...") // 기다린다고 알립니다.
		time.Sleep(startupRetry)                  // 잠시 쉽니다.
	}
	log.Println("Redis 연결 성공") // 성공을 알립니다.
}

// 기기 ID 로 유저를 찾고, 없으면 새로 가입시켜서 플레이어 번호를 돌려주는 함수입니다.
func getOrCreatePlayer(ctx context.Context, deviceID string) (int64, error) {
	var playerID int64 // 결과 번호를 담을 변수입니다.
	// INSERT 를 시도하되, 이미 같은 기기 ID 가 있으면 마지막 로그인 시각만 갱신하고 두 경우 모두 번호를 돌려받습니다.
	err := db.QueryRowContext(ctx,
		`INSERT INTO players (device_id) VALUES ($1)
		 ON CONFLICT (device_id) DO UPDATE SET last_login_at = NOW()
		 RETURNING id`,
		deviceID, // $1 자리에 들어갈 값입니다. (SQL 주입 공격을 막기 위해 글자에 직접 붙이지 않습니다)
	).Scan(&playerID) // 돌려받은 번호를 변수에 담습니다.
	return playerID, err // 번호와 오류를 돌려줍니다.
}

// 추측이 불가능한 무작위 세션 토큰(입장 팔찌)을 만드는 함수입니다.
func generateToken() (string, error) {
	buf := make([]byte, 16) // 16바이트(128비트)짜리 빈 상자를 준비합니다.
	// 운영체제가 제공하는 안전한 무작위 값으로 상자를 채웁니다.
	if _, err := rand.Read(buf); err != nil {
		return "", err // 실패하면 오류를 돌려줍니다.
	}
	return hex.EncodeToString(buf), nil // 32글자 16진수 문자열로 바꿔 돌려줍니다.
}

// 새 토큰을 Redis 에 저장하고(만료시간 포함), 이 유저의 옛 토큰은 지우는 함수입니다.
func issueToken(ctx context.Context, playerID int64) (string, error) {
	token, err := generateToken() // 새 토큰을 만듭니다.
	// 토큰 생성에 실패했다면
	if err != nil {
		return "", err // 오류를 돌려줍니다.
	}
	// 이 유저에게 이미 발급된 옛 토큰이 있는지 Redis 에서 찾아봅니다.
	oldToken, err := rdb.Get(ctx, playerTokenKey(playerID)).Result()
	// 오류가 났는데 "없음(redis.Nil)"이 아니라 진짜 오류라면
	if err != nil && !errors.Is(err, redis.Nil) {
		return "", err // 오류를 돌려줍니다.
	}
	pipe := rdb.TxPipeline() // 여러 명령을 "한 묶음"으로 보내는 트랜잭션 파이프라인을 준비합니다.
	// 옛 토큰이 있었다면
	if oldToken != "" {
		pipe.Del(ctx, tokenKey(oldToken)) // 옛 팔찌를 즉시 무효로 만듭니다.
	}
	pipe.Set(ctx, tokenKey(token), playerID, tokenTTL)       // SET token:<토큰> <번호> EX <만료초> 와 같습니다.
	pipe.Set(ctx, playerTokenKey(playerID), token, tokenTTL) // 역방향 기록도 같은 만료시간으로 저장합니다.
	// 묶음을 한 번에 실행합니다.
	if _, err := pipe.Exec(ctx); err != nil {
		return "", err // 실패하면 오류를 돌려줍니다.
	}
	return token, nil // 새 토큰을 돌려줍니다.
}

// [보안] 토큰이 Redis 에 있는지(= 만료되지 않았는지) 확인하고 주인의 플레이어 번호를 돌려주는 함수입니다.
// 돌려주는 값: (플레이어 번호, 유효 여부, 저장소 오류). 오류가 있으면 "유효/무효"를 판단할 수 없다는 뜻입니다.
func validateToken(ctx context.Context, token string) (int64, bool, error) {
	playerID, err := rdb.Get(ctx, tokenKey(token)).Int64() // Redis 에서 토큰에 적힌 플레이어 번호를 읽어 옵니다.
	// 키가 없다면 (가짜 토큰이거나 이미 만료되어 지워진 경우)
	if errors.Is(err, redis.Nil) {
		return 0, false, nil // 무효입니다. (오류는 아닙니다)
	}
	// 그 밖의 오류라면 (Redis 가 꺼져 있는 경우 등)
	if err != nil {
		return 0, false, err // 판단 불가이므로 오류를 돌려줍니다.
	}
	return playerID, true, nil // 유효합니다.
}

// ===================== 접속자(Client) =====================

// 웹소켓으로 연결된 접속자 한 명의 정보 양식입니다.
type Client struct {
	conn      *websocket.Conn // 이 접속자와 연결된 실시간 통로입니다.
	playerID  int64           // 토큰 검증으로 확인된, 이 접속자의 진짜 플레이어 번호입니다.
	send      chan []byte     // 이 접속자에게 보낼 패킷을 쌓아 두는 "우편함(대기열)"입니다.
	done      chan struct{}   // 이 접속자가 끝났다는 신호를 알리는 통로입니다.
	closeOnce sync.Once       // 종료 처리를 딱 한 번만 실행하게 보장하는 도구입니다.
}

// 새 접속자 정보를 만들어 돌려주는 함수입니다.
func newClient(conn *websocket.Conn, playerID int64) *Client {
	return &Client{
		conn:     conn,                             // 실시간 통로를 담습니다.
		playerID: playerID,                         // 플레이어 번호를 담습니다.
		send:     make(chan []byte, sendQueueSize), // 우편함을 만듭니다.
		done:     make(chan struct{}),              // 종료 신호 통로를 만듭니다.
	}
}

// 이 접속자에게 패킷을 "우편함에 넣는" 함수입니다. 절대 기다리지 않습니다. (방 전체가 멈추는 것 방지)
func (c *Client) Enqueue(data []byte) {
	// 이미 종료된 접속자라면
	select {
	case <-c.done: // 종료 신호가 와 있으면
		return // 보내지 않고 끝냅니다.
	default: // 아직 종료되지 않았다면 계속 진행합니다.
	}
	// 우편함에 넣어 봅니다.
	select {
	case c.send <- data: // 우편함에 자리가 있으면 넣습니다.
	default: // 우편함이 가득 찼다면 (이 사람의 네트워크가 너무 느린 경우)
		log.Printf("플레이어 %d 의 대기열이 가득 차서 패킷 1개를 버립니다.", c.playerID) // 버렸다고 기록합니다.
	}
}

// 이 접속자를 완전히 종료하는 함수입니다. 여러 번 호출해도 한 번만 실행됩니다.
func (c *Client) Close() {
	c.closeOnce.Do(func() { // 딱 한 번만 실행합니다.
		close(c.done)  // 종료 신호를 보냅니다.
		c.conn.Close() // 실제 연결을 닫습니다.
	})
}

// 우편함에 쌓인 패킷을 실제로 배달하는 전용 고루틴입니다. 접속자마다 하나씩 돌아갑니다.
// 웹소켓은 "동시에 두 명이 쓰기"를 금지하므로, 쓰기는 반드시 이 고루틴 한 곳에서만 합니다.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingInterval) // 15초마다 울리는 알람을 만듭니다. (살아 있는지 확인용)
	defer ticker.Stop()                    // 함수가 끝나면 알람을 끕니다.
	// 끝날 때까지 계속 반복합니다.
	for {
		select {
		case data := <-c.send: // 우편함에 배달할 패킷이 들어왔다면
			c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)) // 배달 제한시간을 정합니다.
			// 패킷을 실제로 보냅니다.
			if err := c.conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
				c.Close() // 보내지 못하면 연결이 죽은 것이므로 종료합니다.
				return    // 배달 고루틴을 끝냅니다.
			}
		case <-ticker.C: // 확인 신호를 보낼 시간이 되었다면
			c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)) // 제한시간을 정합니다.
			// "살아 있나요?" 신호(Ping)를 보냅니다.
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.Close() // 실패하면 종료합니다.
				return    // 배달 고루틴을 끝냅니다.
			}
		case <-c.done: // 종료 신호가 왔다면
			return // 배달 고루틴을 끝냅니다.
		}
	}
}

// ===================== 방(Room) 과 칠판(State) =====================

// 처리 대기 줄(큐)에 서 있는 이동 입력 1개의 양식입니다. (이 입력 1개가 정확히 1틱의 이동이 됩니다)
type queuedInput struct {
	seq  uint32  // 이 입력의 순서 번호입니다. (클라이언트가 붙인 sequence_id 와 같습니다)
	x, z float32 // 정규화가 끝난 입력 방향입니다. (길이 1 이하)
}

// [전투] 날아가고 있는 투사체 1개의 양식입니다.
type projectile struct {
	id       int64   // 투사체 고유 번호입니다.
	ownerID  int64   // 이 투사체를 쏜 플레이어 번호입니다.
	x, z     float32 // 투사체의 현재 위치입니다. (높이는 쓰지 않습니다)
	dx, dz   float32 // 날아가는 방향입니다. (길이 1로 정규화된 값)
	traveled float32 // 지금까지 날아간 거리(m)입니다. (최대 사거리 판정용)
	radius   float32 // 충돌 반경(m)입니다.
	damage   float32 // 명중 시 주는 피해량입니다.
}

// 방 안에 있는 플레이어 한 명의 "칠판 기록" 양식입니다.
type Member struct {
	playerID   int64       // 이 사람의 플레이어 번호입니다.
	x, y, z    float32     // 이 사람의 현재 확정 위치입니다. (서버가 직접 계산하며 클라이언트는 바꿀 수 없습니다)
	client     *Client     // 현재 연결된 접속자입니다. 연결이 끊겨 재접속을 기다리는 중이면 nil 입니다.
	graceTimer *time.Timer // 재접속을 기다리는 동안 돌아가는 유예 타이머입니다. (정상 연결 중에는 nil)

	inputQueue   []queuedInput // 아직 처리하지 않은 이동 입력들의 줄입니다. 틱마다 맨 앞 1개를 꺼내 적용합니다.
	receivedSeq  uint32        // 서버가 "줄에 세워 준" 마지막 입력 순서 번호입니다.
	processedSeq uint32        // 서버가 "실제로 처리한" 마지막 입력 번호입니다. 위치와 항상 한 쌍으로 갱신됩니다.
	windowStart  time.Time     // [안티치트] 패킷 빈도를 세기 시작한 시각입니다. (1초 단위)
	windowCount  int           // [안티치트] 현재 1초 구간에서 받은 패킷 수입니다.
	lastDropLog  time.Time     // 줄이 넘쳐 입력을 버렸다는 로그를 마지막으로 남긴 시각입니다. (로그 도배 방지)

	spawnIndex      int     // [13단계] 이 사람이 배정받은 스폰 포인트 번호(0~5)입니다.
	hp              float32 // [13단계] 현재 체력입니다.
	isDead          bool    // [13단계] 사망(관전 또는 부활 대기) 상태인지 나타냅니다.
	eliminated      bool    // [13단계] 영구 탈락했는지 나타냅니다. (부활 불가 상태로 죽은 경우)
	respawnsLeft    int     // [13단계] 남은 부활 횟수입니다.
	respawnAtTick   uint32  // [13단계] 부활 예정 틱입니다. (사망 틱 + 60)
	eliminatedAt    float32 // [13단계] 영구 탈락한 매치 시각(초)입니다. (순위의 생존 시간 계산용)
	kills           int32   // [13단계] 쓰러뜨린 적의 수입니다.
	attackReadyTick uint32  // [13단계] 이 틱 이후부터 다시 공격할 수 있습니다. (쿨타임 계산용)
}

// 방 하나의 정보 양식입니다.
type Room struct {
	id      int               // 방 번호입니다. (로그 확인용)
	mu      sync.Mutex        // 이 방의 칠판을 한 번에 한 명씩만 고치게 하는 "방 전용 열쇠"입니다.
	members map[int64]*Member // 방에 속한 사람들의 칠판입니다. (플레이어 번호 -> 기록)
	dirty   bool              // "마지막 방송 이후 칠판이 바뀌었나요?" 표시입니다.
	tick    uint32            // 이 방에서 지금까지 흐른 서버 틱 횟수입니다. (대기 시간 포함)
	stop    chan struct{}     // 방이 없어질 때 틱 고루틴에게 "그만해"라고 알리는 통로입니다.

	projectiles []*projectile // [13단계] 지금 날아가고 있는 투사체 목록입니다.
	nextProjID  int64         // [13단계] 다음 투사체에 붙일 고유 번호입니다.
	started     bool          // [13단계] 매치가 시작되었는지 나타냅니다.
	ended       bool          // [13단계] 매치가 끝났는지 나타냅니다.
	matchTick   uint32        // [13단계] 매치 시작 후 흐른 틱 수입니다. (match_time = matchTick × 0.05초)
	lobbyTicks  uint32        // [13단계] 최소 인원이 모인 뒤 흐른 대기 틱 수입니다.
	startPlayers int          // [13단계] 매치 시작 시점의 인원 수입니다.
	endTicks    uint32        // [13단계] 매치 종료 후 흐른 틱 수입니다.
	closeRequested bool       // [13단계] 종료 후 방을 닫아야 한다는 표시입니다.
	closing     bool          // [13단계] 방 닫기 작업을 이미 시작했는지 나타냅니다. (중복 방지)
	closed      bool          // [13단계] stop 통로를 이미 닫았는지 나타냅니다. (두 번 닫으면 오류가 나므로 방지)
}

// 방들을 관리하는 관리자(Room Manager) 양식입니다.
type RoomManager struct {
	mu          sync.Mutex      // 방 목록 자체를 고칠 때 쓰는 "관리자 열쇠"입니다. (열쇠 순서: 관리자 열쇠 -> 방 열쇠)
	rooms       []*Room         // 현재 존재하는 모든 방의 목록입니다.
	playerRooms map[int64]*Room // 플레이어 번호 -> 그 사람이 속한 방입니다. (재접속 때 원래 방을 찾는 용도)
	nextRoomID  int             // 다음에 만들 방에 붙일 번호입니다.
}

// 서버 전체에서 하나만 쓰는 룸 관리자입니다.
var roomManager = &RoomManager{
	playerRooms: map[int64]*Room{}, // 빈 장부를 만들어 둡니다.
	nextRoomID:  1,                 // 방 번호는 1부터 시작합니다.
}

// 현재 연결 중인 접속자를 플레이어 번호별로 기억해 두는 변수 묶음입니다. (중복 접속 차단용)
var (
	activeMutex   sync.Mutex            // 이 명단을 고칠 때 쓰는 열쇠입니다.
	activeClients = map[int64]*Client{} // 플레이어 번호 -> 현재 연결된 접속자입니다.
)

// 서버 패킷(ServerMessage)을 전송 가능한 바이너리로 "포장"하는 도우미 함수입니다.
func marshalServerMessage(msg *ServerMessage) []byte {
	out, err := proto.Marshal(msg) // 포장을 시도합니다.
	// 포장에 실패했다면
	if err != nil {
		log.Println("서버 패킷 포장 실패:", err) // 오류를 기록합니다.
		return nil                          // 빈 값을 돌려줍니다.
	}
	return out // 포장된 데이터를 돌려줍니다.
}

// ---------- 시간·페이즈·자기장 계산 도우미 ----------

// 틱 번호로 현재 페이즈(1, 2, 3)를 알려 주는 함수입니다. (매치 시작 후에만 의미가 있습니다)
func phaseForTick(t uint32) int32 {
	// Phase 1: 0:00 ~ 1:00 이라면
	if t < phase1EndTick {
		return 1 // 파밍기입니다.
	}
	// Phase 2: 1:00 ~ 2:30 이라면
	if t < phase2EndTick {
		return 2 // 압박기입니다.
	}
	return 3 // Phase 3: 2:30 ~ 3:30 서든데스입니다.
}

// 틱 번호로 현재 안전 구역의 "반변 길이"(m)를 계산하는 함수입니다. (일정 속도로 연속 축소)
func safeBoundForTick(t uint32) float32 {
	// Phase 1 이라면 축소가 없습니다.
	if t < phase1EndTick {
		return mapLimitF32 // 30m 그대로입니다.
	}
	// Phase 2 라면 30 -> 10 으로 줄입니다.
	if t < phase2EndTick {
		f := float64(t-phase1EndTick) / float64(phase2EndTick-phase1EndTick) // 0.0 ~ 1.0 진행률입니다.
		return float32(mapLimit + (phase2EndBound-mapLimit)*f)                // 시작값에서 끝값까지 직선으로 줄입니다.
	}
	// 매치 시간이 다 지났다면
	if t >= matchDurationTicks {
		return phase3EndBound // 최종값 3m 로 고정합니다.
	}
	// Phase 3 라면 10 -> 3 으로 줄입니다.
	f := float64(t-phase2EndTick) / float64(matchDurationTicks-phase2EndTick) // 0.0 ~ 1.0 진행률입니다.
	return float32(phase2EndBound + (phase3EndBound-phase2EndBound)*f)         // 직선으로 줄입니다.
}

// 방의 현재 매치 경과 시간(초)을 돌려주는 함수입니다. (틱 수 × 0.05 로 계산해 오차가 쌓이지 않습니다)
func (r *Room) matchTimeLocked() float32 {
	return float32(float64(r.matchTick) * fixedDeltaTime) // 틱 수에 고정 시간을 곱합니다.
}

// 방 칠판 전체를 사진 찍어 RoomSnapshot 패킷으로 만드는 함수입니다. (호출하는 쪽이 방 열쇠를 이미 쥐고 있어야 합니다)
// 각 사람의 position 과 last_processed_seq 는 같은 순간에 같이 갱신된 값이므로 항상 1:1 로 짝이 맞습니다.
func (r *Room) snapshotLocked() []byte {
	players := make([]*PlayerState, 0, len(r.members)) // 사람 목록을 담을 빈 상자를 준비합니다.
	// 칠판에 적힌 모든 사람을 하나씩 돌아봅니다.
	for _, m := range r.members {
		players = append(players, &PlayerState{
			PlayerId:         m.playerID,                       // 플레이어 번호입니다.
			Position:         &Vector3{X: m.x, Y: m.y, Z: m.z}, // 서버가 계산한 확정 위치입니다.
			LastProcessedSeq: m.processedSeq,                   // 이 위치가 "몇 번 입력이 끝난 직후"인지 알려 줍니다.
			Hp:               m.hp,                             // 현재 체력입니다.
			MaxHp:            playerMaxHP,                      // 최대 체력입니다.
			Level:            1,                                // 레벨입니다. (14단계 전까지 고정값)
			Exp:              0,                                // 현재 경험치입니다. (14단계 전까지 고정값)
			NextExp:          baseNextExp,                      // 다음 레벨 필요 경험치입니다. (임시 고정값)
			IsDead:           m.isDead,                         // 사망(관전/부활 대기) 여부입니다.
		})
	}
	projs := make([]*ProjectileState, 0, len(r.projectiles)) // 투사체 목록을 담을 빈 상자를 준비합니다.
	// 날아가고 있는 모든 투사체를 하나씩 돌아봅니다.
	for _, p := range r.projectiles {
		projs = append(projs, &ProjectileState{
			ProjectileId: p.id,                           // 투사체 번호입니다.
			OwnerId:      p.ownerID,                      // 쏜 사람의 번호입니다.
			Position:     &Vector3{X: p.x, Y: 0, Z: p.z}, // 현재 위치입니다.
			Radius:       p.radius,                       // 충돌 반경입니다.
		})
	}
	var phase int32 = 0 // 대기 중이면 페이즈 0 입니다.
	// 매치가 시작되었다면
	if r.started {
		phase = phaseForTick(r.matchTick) // 현재 페이즈를 계산합니다.
	}
	// 모든 정보를 스냅샷 패킷으로 만들고 서버 포장지에 담아 포장합니다.
	return marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_Snapshot{Snapshot: &RoomSnapshot{
			Players:     players,                        // 플레이어 상태 목록입니다.
			ServerTick:  r.tick,                         // 서버 틱 번호입니다.
			Projectiles: projs,                          // 투사체 목록입니다.
			SafeBound:   safeBoundForTick(r.matchTick),  // 현재 안전 구역 반변 길이입니다.
			MatchTime:   r.matchTimeLocked(),            // 매치 경과 시간(초)입니다.
			Phase:       phase,                          // 현재 페이즈입니다.
		}},
	})
}

// 방에서 "연결 중인" 사람들에게 패킷을 우편함에 넣어 주는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
// exceptID 에 적힌 플레이어는 제외합니다. 제외할 사람이 없으면 0 을 넣으세요.
func (r *Room) broadcastLocked(data []byte, exceptID int64) {
	// 칠판의 모든 사람을 돌아봅니다.
	for _, m := range r.members {
		// 제외 대상이거나, 연결이 끊겨 재접속을 기다리는 중이라면
		if m.playerID == exceptID || m.client == nil {
			continue // 건너뜁니다.
		}
		m.client.Enqueue(data) // 이 사람의 우편함에 넣습니다. (기다리지 않으므로 방이 멈추지 않습니다)
	}
}

// 방에 현재 몇 명이 있는지(재접속 대기 중인 사람 포함) 알려 주는 함수입니다.
func (r *Room) Count() int {
	r.mu.Lock()           // 읽는 동안 바뀌지 않게 방 열쇠를 잠급니다.
	defer r.mu.Unlock()   // 함수가 끝나면 자동으로 열쇠를 풉니다.
	return len(r.members) // 현재 인원 수를 돌려줍니다.
}

// float32 숫자 하나를 -limit ~ +limit 범위 안으로 가두는 도우미 함수입니다.
func clampF32(v, limit float32) float32 {
	// 상한을 넘었다면
	if v > limit {
		return limit // 상한으로 맞춥니다.
	}
	// 하한보다 작다면
	if v < -limit {
		return -limit // 하한으로 맞춥니다.
	}
	return v // 범위 안이면 그대로 돌려줍니다.
}

// float32 숫자의 절댓값을 돌려주는 도우미 함수입니다.
func absF32(v float32) float32 {
	// 음수라면
	if v < 0 {
		return -v // 부호를 바꿉니다.
	}
	return v // 양수면 그대로입니다.
}

// [안티치트] 패킷 빈도를 세는 함수입니다. 돌려주는 값: (접속을 끊어야 하는가, 이 패킷을 버려야 하는가)
func (m *Member) packetFlood(now time.Time) (bool, bool) {
	// 1초가 지났다면 새 구간을 시작합니다.
	if now.Sub(m.windowStart) >= time.Second {
		m.windowStart = now // 새 구간의 시작 시각입니다.
		m.windowCount = 0   // 이번 구간의 패킷 수를 0으로 되돌립니다.
	}
	m.windowCount++ // 패킷을 1개 받았다고 셉니다.
	// 도배 수준이라면
	if m.windowCount > inputFloodKick {
		return true, true // 내보내야 하고, 이 패킷도 버립니다.
	}
	// 허용량을 넘었다면
	if m.windowCount > maxInputsPerSec {
		return false, true // 이 패킷만 조용히 버립니다.
	}
	return false, false // 정상 패킷입니다.
}

// [고정 틱 핵심 1] 유저가 보낸 "이동 입력"을 검증해서 처리 대기 줄(큐)에 세우는 함수입니다. (좌표는 절대 받지 않습니다)
// 돌려주는 값이 true 면 "입력 도배 공격이므로 서버가 이 사람을 내보내야 한다"는 뜻입니다.
func (r *Room) SetInput(c *Client, inputX, inputZ float32, seq uint32) bool {
	r.mu.Lock()         // 칠판을 읽고 고치기 위해 방 열쇠를 잠급니다.
	defer r.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	m, ok := r.members[c.playerID] // 이 사람의 기록을 찾습니다.
	// 기록이 없거나, 칠판에 연결된 접속자가 "이 연결"이 아니라면 (재접속으로 교체된 옛 연결)
	if !ok || m.client != c {
		return false // 옛 연결의 패킷은 무시합니다.
	}
	now := time.Now() // 지금 시각을 기록해 둡니다.

	kick, drop := m.packetFlood(now) // 패킷 빈도를 검사합니다.
	// 도배라면
	if kick {
		return true // 내보내야 한다고 알립니다.
	}
	// 허용량 초과라면
	if drop {
		return false // 이 입력은 버립니다.
	}
	// [순서 검사] 이전에 줄 세운 번호보다 "앞선" 번호만 인정합니다. (int32 뺄셈은 번호가 한 바퀴 돌아도 올바릅니다)
	if int32(seq-m.receivedSeq) <= 0 {
		return false // 같거나 옛 번호이므로 버립니다.
	}
	// [줄 길이 제한] 처리 대기 입력이 너무 많이 쌓였다면
	if len(m.inputQueue) >= maxInputQueue {
		// 로그는 1초에 한 번만 남깁니다.
		if now.Sub(m.lastDropLog) >= time.Second {
			m.lastDropLog = now                                                                    // 로그를 남긴 시각을 기록합니다.
			log.Printf("[안티치트] 플레이어 %d 의 입력 대기열이 가득 차서 새 입력을 버립니다.", c.playerID) // 기록을 남깁니다.
		}
		return false // 새 입력을 버립니다.
	}
	// [정규화] 입력 벡터 길이의 제곱을 구합니다.
	sq := inputX*inputX + inputZ*inputZ
	// 길이가 1을 넘는다면 (대각선 핵, 비정상 입력)
	if sq > 1 {
		length := float32(math.Sqrt(float64(sq))) // 길이를 구합니다.
		inputX /= length                          // 방향은 유지하고 길이를 1로 줄입니다.
		inputZ /= length                          // 같은 비율로 줄입니다.
	}
	m.inputQueue = append(m.inputQueue, queuedInput{seq: seq, x: inputX, z: inputZ}) // 줄의 맨 뒤에 세웁니다.
	m.receivedSeq = seq                                                              // 줄 세운 번호를 기록합니다.
	return false                                                                     // 문제 없으니 끝냅니다.
}

// [13단계] 가장 가까운 "살아있는 적"을 찾는 함수입니다. (방 열쇠를 쥔 상태에서 호출) 없으면 nil 입니다.
func (r *Room) nearestEnemyLocked(me *Member, maxDist float64) *Member {
	var best *Member       // 가장 가까운 적을 담을 변수입니다.
	bestDist := maxDist    // 지금까지 찾은 가장 가까운 거리입니다. (처음엔 탐색 반경)
	// 방의 모든 사람을 살펴봅니다.
	for _, o := range r.members {
		// 나 자신이거나 죽은 사람이라면
		if o == me || o.isDead {
			continue // 건너뜁니다.
		}
		dx := float64(o.x) - float64(me.x) // 좌우 차이입니다.
		dz := float64(o.z) - float64(me.z) // 앞뒤 차이입니다.
		d := math.Sqrt(dx*dx + dz*dz)      // 거리를 구합니다.
		// 지금까지 찾은 것보다 가깝다면
		if d <= bestDist {
			bestDist = d // 가장 가까운 거리를 갱신합니다.
			best = o     // 가장 가까운 적을 갱신합니다.
		}
	}
	return best // 결과를 돌려줍니다.
}

// [13단계 핵심] 유저의 공격 요청을 검증하고 투사체를 만드는 함수입니다. (좌표나 명중 결과는 받지 않고 "방향"만 받습니다)
// 돌려주는 값이 true 면 "도배 공격이므로 내보내야 한다"는 뜻입니다.
func (r *Room) SetAttack(c *Client, dirX, dirZ float64, auto bool) bool {
	r.mu.Lock()         // 칠판을 읽고 고치기 위해 방 열쇠를 잠급니다.
	defer r.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	m, ok := r.members[c.playerID] // 이 사람의 기록을 찾습니다.
	// 기록이 없거나 옛 연결이라면
	if !ok || m.client != c {
		return false // 무시합니다.
	}
	kick, drop := m.packetFlood(time.Now()) // 패킷 빈도를 검사합니다. (공격 패킷도 같은 한도를 씁니다)
	// 도배라면
	if kick {
		return true // 내보내야 한다고 알립니다.
	}
	// 허용량 초과라면
	if drop {
		return false // 버립니다.
	}
	// 매치가 시작되지 않았거나 이미 끝났거나, 이 사람이 죽어 있다면
	if !r.started || r.ended || m.isDead {
		return false // 공격을 무시합니다.
	}
	// [쿨타임 검사] 아직 쿨타임이 끝나지 않았다면
	if r.matchTick < m.attackReadyTick {
		return false // 공격을 무시합니다. (0.5초에 1발)
	}
	// [투사체 수 안전장치] 방 안의 투사체가 너무 많다면
	if len(r.projectiles) >= maxProjectiles {
		return false // 공격을 무시합니다.
	}
	// [오토에임] 오토에임으로 쐈다면 반경 15m 안의 가장 가까운 적 방향으로 보정합니다.
	if auto {
		target := r.nearestEnemyLocked(m, autoAimRange) // 가장 가까운 살아있는 적을 찾습니다.
		// 적을 찾았다면
		if target != nil {
			dirX = float64(target.x) - float64(m.x) // 적을 향한 좌우 방향으로 바꿉니다.
			dirZ = float64(target.z) - float64(m.z) // 적을 향한 앞뒤 방향으로 바꿉니다.
		}
	}
	length := math.Sqrt(dirX*dirX + dirZ*dirZ) // 발사 방향의 길이를 구합니다.
	// 방향이 사실상 0 이라면 (쏠 방향을 알 수 없음)
	if length < 1e-6 {
		return false // 공격을 무시합니다.
	}
	dirX /= length // 방향의 길이를 정확히 1로 맞춥니다. (정규화)
	dirZ /= length // 앞뒤 성분도 같은 비율로 맞춥니다.

	r.nextProjID++ // 새 투사체 번호를 만듭니다.
	// 발사자의 현재 위치에서 투사체를 만듭니다.
	r.projectiles = append(r.projectiles, &projectile{
		id:      r.nextProjID,   // 투사체 번호입니다.
		ownerID: m.playerID,     // 쏜 사람입니다.
		x:       m.x,            // 발사자 위치에서 시작합니다.
		z:       m.z,            // 앞뒤 위치도 같습니다.
		dx:      float32(dirX),  // 날아갈 방향입니다.
		dz:      float32(dirZ),  // 날아갈 방향입니다.
		radius:  projectileRadius, // 충돌 반경입니다.
		damage:  projectileDamage, // 피해량입니다.
	})
	m.attackReadyTick = r.matchTick + attackCooldownTicks // 다음 공격 가능 틱을 정합니다. (10틱 뒤)
	r.dirty = true                                        // 칠판이 바뀌었으니 방송하라고 표시합니다.
	return false                                          // 문제 없으니 끝냅니다.
}

// 선분(a -> b)과 원(중심 c, 반지름 rad)이 닿는지 검사하는 함수입니다.
// 돌려주는 값: (선분 위에서 가장 가까운 점의 위치 0.0~1.0, 닿았는지). 0 에 가까울수록 총알의 "더 앞쪽(지난 위치 쪽)"입니다.
func segmentCircleHit(ax, az, bx, bz, cx, cz, rad float64) (float64, bool) {
	dx := bx - ax                // 선분의 좌우 길이입니다.
	dz := bz - az                // 선분의 앞뒤 길이입니다.
	lenSq := dx*dx + dz*dz       // 선분 길이의 제곱입니다.
	t := 0.0                     // 선분 위 위치(0~1)입니다.
	// 선분 길이가 0 이 아니라면
	if lenSq > 0 {
		t = ((cx-ax)*dx + (cz-az)*dz) / lenSq // 원의 중심에서 가장 가까운 선분 위 점을 구합니다.
		// 선분 범위를 벗어났다면
		if t < 0 {
			t = 0 // 시작점으로 맞춥니다.
		} else if t > 1 {
			t = 1 // 끝점으로 맞춥니다.
		}
	}
	px := ax + dx*t // 가장 가까운 점의 좌우 위치입니다.
	pz := az + dz*t // 가장 가까운 점의 앞뒤 위치입니다.
	ex := cx - px   // 그 점에서 원 중심까지의 좌우 차이입니다.
	ez := cz - pz   // 앞뒤 차이입니다.
	return t, ex*ex+ez*ez <= rad*rad // 거리가 반지름 합 이하이면 닿은 것입니다.
}

// [13단계] 플레이어에게 피해를 주고, 체력이 0 이하면 사망 처리하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
// killerID 는 쏜 사람의 번호이며, 자기장 피해처럼 쏜 사람이 없으면 0 입니다.
func (r *Room) applyDamageLocked(target *Member, dmg float32, killerID int64) {
	// 이미 죽은 사람이라면
	if target.isDead {
		return // 아무것도 하지 않습니다.
	}
	target.hp -= dmg // 체력을 깎습니다.
	// 체력이 아직 남았다면
	if target.hp > 0 {
		return // 사망 처리는 필요 없습니다.
	}
	target.hp = 0       // 체력을 0 으로 맞춥니다.
	target.isDead = true // 사망 상태로 바꿉니다.
	// 쏜 사람이 있다면 킬 수를 올려 줍니다.
	if killerID != 0 && killerID != target.playerID {
		// 쏜 사람이 아직 방에 있다면
		if killer, ok := r.members[killerID]; ok {
			killer.kills++ // 킬 수를 1 올립니다.
		}
	}
	// [부활 규칙] Phase 1 이고 부활 횟수가 남았다면
	if phaseForTick(r.matchTick) == 1 && target.respawnsLeft > 0 {
		target.respawnsLeft--                               // 부활 횟수를 1 줄입니다.
		target.respawnAtTick = r.matchTick + respawnDelayTicks // 3초(60틱) 뒤에 부활하도록 예약합니다.
		log.Printf("[전투] 방 %d 플레이어 %d 사망 (3초 후 부활 예정)", r.id, target.playerID) // 기록을 남깁니다.
	} else {
		target.eliminated = true                // 영구 탈락 처리합니다.
		target.eliminatedAt = r.matchTimeLocked() // 탈락 시각을 기록합니다. (순위 계산용)
		log.Printf("[전투] 방 %d 플레이어 %d 영구 탈락 (생존 시간 %.1f초)", r.id, target.playerID, target.eliminatedAt) // 기록을 남깁니다.
	}
}

// [고정 틱] 방의 모든 플레이어의 "이동 입력 1개"를 처리하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
// 죽었거나 매치가 끝난 사람도 입력 번호는 처리하지만 위치는 움직이지 않습니다. (last_processed_seq 를 맞추기 위함)
func (r *Room) stepPlayersLocked() {
	// 칠판의 모든 사람을 하나씩 돌아봅니다.
	for _, m := range r.members {
		// 연결이 끊겨 재접속을 기다리는 사람이라면
		if m.client == nil {
			m.inputQueue = m.inputQueue[:0] // 쌓인 입력을 모두 버리고
			continue                        // 제자리에 둔 채 다음 사람으로 넘어갑니다.
		}
		// 처리할 입력이 줄에 하나도 없다면
		if len(m.inputQueue) == 0 {
			continue // 이번 틱에는 이동하지 않고 번호도 그대로 둡니다.
		}
		in := m.inputQueue[0]                             // 줄의 맨 앞 입력 1개를 꺼냅니다.
		copy(m.inputQueue, m.inputQueue[1:])              // 나머지를 한 칸씩 앞으로 당깁니다.
		m.inputQueue = m.inputQueue[:len(m.inputQueue)-1] // 줄 길이를 1 줄입니다.

		canMove := !m.isDead && !r.ended // 살아 있고 매치가 안 끝났을 때만 움직일 수 있습니다.
		// 움직일 수 있고 누른 방향이 있다면
		if canMove && (in.x != 0 || in.z != 0) {
			m.x = clampF32(m.x+in.x*moveStepPerTick, mapLimitF32) // 새 위치 = 현재 위치 + 방향 × 0.25 (맵 경계 안으로 가둠)
			m.z = clampF32(m.z+in.z*moveStepPerTick, mapLimitF32) // 앞뒤도 마찬가지입니다.
		}
		m.processedSeq = in.seq // [핵심] 위치를 바꾼 바로 이 순간에 "여기까지 처리했다"는 번호를 같이 기록합니다.
		r.dirty = true          // 칠판이 바뀌었으니 방송하라고 표시합니다.
	}
}

// [13단계] 매치를 시작하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) startMatchLocked() {
	r.started = true            // 매치 시작 표시를 켭니다.
	r.matchTick = 0             // 매치 틱을 0 으로 시작합니다.
	r.startPlayers = len(r.members) // 시작 인원을 기록합니다.
	// 모든 사람을 체력 가득 상태로 만들고 자기 스폰 포인트에 세웁니다. (공정한 출발)
	for _, m := range r.members {
		m.hp = playerMaxHP                // 체력을 가득 채웁니다.
		m.isDead = false                  // 생존 상태입니다.
		m.eliminated = false              // 탈락이 아닙니다.
		m.respawnsLeft = maxRespawns      // 부활 횟수를 채웁니다.
		m.kills = 0                       // 킬 수를 0 으로 합니다.
		m.attackReadyTick = 0             // 바로 공격할 수 있게 합니다.
		m.x = spawnPoints[m.spawnIndex][0] // 자기 스폰 포인트의 좌우 위치입니다.
		m.z = spawnPoints[m.spawnIndex][1] // 앞뒤 위치입니다.
	}
	r.projectiles = r.projectiles[:0] // 투사체를 모두 비웁니다.
	r.dirty = true                    // 방송하라고 표시합니다.
	log.Printf("[매치] 방 %d 매치 시작! (%d명)", r.id, r.startPlayers) // 기록을 남깁니다.
}

// [13단계] 투사체를 1틱만큼 이동시키고 충돌을 검사하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepProjectilesLocked() {
	alive := r.projectiles[:0] // 살아남을 투사체를 모을 목록입니다. (같은 공간을 재활용합니다)
	// 모든 투사체를 하나씩 처리합니다.
	for _, p := range r.projectiles {
		oldX, oldZ := p.x, p.z              // 이동하기 전 위치를 기억해 둡니다.
		p.x += p.dx * projectileStepPerTick // 방향 × 0.9m 만큼 이동합니다.
		p.z += p.dz * projectileStepPerTick // 앞뒤도 마찬가지입니다.
		p.traveled += projectileStepPerTick // 날아간 거리를 누적합니다.

		var hit *Member // 맞은 사람을 담을 변수입니다.
		bestT := 2.0    // 가장 먼저 닿은 위치(0~1)입니다. (처음엔 충분히 큰 값)
		// 방의 모든 사람과 충돌을 검사합니다.
		for _, m := range r.members {
			// 쏜 본인이거나 죽은 사람이라면
			if m.playerID == p.ownerID || m.isDead {
				continue // 건너뜁니다.
			}
			// 지난 위치에서 현재 위치까지의 선분이 이 사람의 원(반경 0.5 + 0.4)과 닿는지 검사합니다.
			t, ok := segmentCircleHit(float64(oldX), float64(oldZ), float64(p.x), float64(p.z),
				float64(m.x), float64(m.z), playerRadius+float64(p.radius))
			// 닿았고, 지금까지 찾은 것보다 먼저 닿았다면
			if ok && t < bestT {
				bestT = t // 가장 먼저 닿은 위치를 갱신합니다.
				hit = m   // 맞은 사람을 갱신합니다.
			}
		}
		// 누군가 맞았다면
		if hit != nil {
			r.applyDamageLocked(hit, p.damage, p.ownerID) // 피해를 주고 필요하면 사망 처리합니다.
			continue                                      // 투사체는 소멸합니다. (alive 에 넣지 않음)
		}
		// 최대 사거리에 닿았거나 맵 경계 밖으로 나갔다면
		if p.traveled >= projectileRange || absF32(p.x) > mapLimitF32 || absF32(p.z) > mapLimitF32 {
			continue // 투사체는 소멸합니다.
		}
		alive = append(alive, p) // 아직 날아가는 중이므로 살려 둡니다.
	}
	r.projectiles = alive // 살아남은 투사체 목록으로 교체합니다.
}

// [13단계] 자기장 밖에 있는 사람에게 주기적으로 피해를 주는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepZoneLocked() {
	// 피해 간격(1초 = 20틱)이 아니라면
	if r.matchTick%zoneDamageIntervalTicks != 0 {
		return // 이번 틱에는 피해를 주지 않습니다.
	}
	bound := float64(safeBoundForTick(r.matchTick)) // 지금 안전 구역 반변 길이입니다.
	dmg := float32(zoneDamagePhase12)               // 기본 피해는 10 입니다. (최대 체력의 10%)
	// Phase 3 라면
	if phaseForTick(r.matchTick) == 3 {
		dmg = zoneDamagePhase3 // 피해가 20 으로 늘어납니다. (최대 체력의 20%)
	}
	// 모든 사람을 검사합니다.
	for _, m := range r.members {
		// 죽은 사람이라면
		if m.isDead {
			continue // 건너뜁니다.
		}
		// 안전 구역 밖에 있다면 (|x| 또는 |z| 가 경계보다 큼)
		if math.Abs(float64(m.x)) > bound || math.Abs(float64(m.z)) > bound {
			r.applyDamageLocked(m, dmg, 0) // 쏜 사람 없이 피해를 줍니다.
		}
	}
}

// [13단계] 현재 안전 구역 안에 있는 스폰 포인트 중 하나를 무작위로 고르는 함수입니다. 없으면 맵 중앙입니다.
func (r *Room) pickRespawnLocked() (float32, float32) {
	bound := safeBoundForTick(r.matchTick) // 지금 안전 구역 반변 길이입니다.
	candidates := make([]int, 0, maxRoomPlayers) // 후보 스폰 포인트 번호를 담을 목록입니다.
	// 모든 스폰 포인트를 살펴봅니다.
	for i, sp := range spawnPoints {
		// 안전 구역 안에 있다면
		if absF32(sp[0]) <= bound && absF32(sp[1]) <= bound {
			candidates = append(candidates, i) // 후보에 넣습니다.
		}
	}
	// 후보가 하나도 없다면
	if len(candidates) == 0 {
		return 0, 0 // 맵 중앙에서 부활합니다.
	}
	idx := candidates[mrand.Intn(len(candidates))] // 후보 중 하나를 무작위로 고릅니다.
	return spawnPoints[idx][0], spawnPoints[idx][1] // 그 위치를 돌려줍니다.
}

// [13단계] 부활 시간이 된 사람을 되살리는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepRespawnLocked() {
	// 모든 사람을 검사합니다.
	for _, m := range r.members {
		// 죽어 있고, 영구 탈락이 아니고, 부활 시각이 되었다면
		if m.isDead && !m.eliminated && r.matchTick >= m.respawnAtTick {
			sx, sz := r.pickRespawnLocked() // 부활 위치를 고릅니다.
			m.x = sx                        // 위치를 옮깁니다.
			m.z = sz                        // 앞뒤 위치도 옮깁니다.
			m.hp = playerMaxHP              // 체력을 100% 로 채웁니다.
			m.isDead = false                // 되살아납니다.
			log.Printf("[전투] 방 %d 플레이어 %d 부활", r.id, m.playerID) // 기록을 남깁니다.
		}
	}
}

// [13단계] 매치 종료 조건을 검사하고, 끝났다면 MatchEnd 를 방송하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) checkMatchEndLocked() {
	contenders := 0 // 아직 탈락하지 않은 사람 수입니다.
	var last *Member // 마지막으로 확인한 생존 후보입니다.
	// 모든 사람을 살펴봅니다.
	for _, m := range r.members {
		// 영구 탈락이 아니라면
		if !m.eliminated {
			contenders++ // 생존 후보로 셉니다. (부활 대기 중인 사람도 포함)
			last = m     // 기억해 둡니다.
		}
	}
	timeUp := r.matchTick >= matchDurationTicks                  // 3분 30초가 지났는지 확인합니다.
	lastStanding := r.startPlayers >= 2 && contenders <= 1       // 2명 이상으로 시작했고 생존 후보가 1명 이하인지 확인합니다.
	// 둘 다 아니라면
	if !timeUp && !lastStanding {
		return // 매치를 계속합니다.
	}
	var winner int64 // 우승자 번호입니다. (가려지지 않으면 0)
	// 생존 후보가 정확히 1명이라면
	if contenders == 1 && last != nil {
		winner = last.playerID // 그 사람이 우승자입니다.
	}
	// ----- 최종 순위를 만듭니다 -----
	nowSec := r.matchTimeLocked() // 지금 매치 시각(초)입니다.
	rows := make([]*Member, 0, len(r.members)) // 순위 계산용 목록입니다.
	// 모든 사람을 목록에 넣습니다.
	for _, m := range r.members {
		rows = append(rows, m) // 목록에 추가합니다.
	}
	// 생존 시간을 구하는 작은 함수입니다. (탈락자는 탈락 시각, 생존자는 지금 시각)
	surviveTime := func(m *Member) float32 {
		// 탈락한 사람이라면
		if m.eliminated {
			return m.eliminatedAt // 탈락 시각이 곧 생존 시간입니다.
		}
		return nowSec // 끝까지 살아 있었다면 지금 시각입니다.
	}
	// 생존 시간이 긴 순서, 같으면 킬 수가 많은 순서, 그래도 같으면 번호가 작은 순서로 정렬합니다.
	sort.Slice(rows, func(i, j int) bool {
		ti, tj := surviveTime(rows[i]), surviveTime(rows[j]) // 두 사람의 생존 시간입니다.
		// 생존 시간이 다르다면
		if ti != tj {
			return ti > tj // 오래 버틴 사람이 앞입니다.
		}
		// 킬 수가 다르다면
		if rows[i].kills != rows[j].kills {
			return rows[i].kills > rows[j].kills // 킬이 많은 사람이 앞입니다.
		}
		return rows[i].playerID < rows[j].playerID // 마지막 기준은 번호입니다.
	})
	rankings := make([]*RankEntry, 0, len(rows)) // 패킷에 담을 순위 목록입니다.
	// 정렬된 순서대로 순위를 매깁니다.
	for i, m := range rows {
		rankings = append(rankings, &RankEntry{
			Rank:        int32(i + 1),      // 1등부터 순서대로입니다.
			PlayerId:    m.playerID,        // 플레이어 번호입니다.
			SurviveTime: surviveTime(m),    // 버틴 시간(초)입니다.
			Kills:       m.kills,           // 킬 수입니다.
		})
	}
	// ----- 마지막 스냅샷 → MatchEnd 순서로 방송합니다 -----
	if snap := r.snapshotLocked(); snap != nil {
		r.broadcastLocked(snap, 0) // 마지막 상태를 먼저 보냅니다.
	}
	r.dirty = false // 이번 틱에 또 보낼 필요가 없으니 표시를 끕니다.
	end := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_MatchEnd{MatchEnd: &MatchEnd{WinnerId: winner, Rankings: rankings}},
	})
	// 포장에 성공했다면
	if end != nil {
		r.broadcastLocked(end, 0) // 방의 모든 연결자에게 매치 종료를 알립니다.
	}
	r.ended = true // 매치 종료 표시를 켭니다.
	log.Printf("[매치] 방 %d 종료! 우승자=%d, 시간 종료=%v", r.id, winner, timeUp) // 기록을 남깁니다.
}

// [고정 틱 핵심 2] "딱 1틱"만큼 방 전체를 진행시키는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
// 시간(dt)을 인자로 받지 않습니다. 모든 이동량은 고정 상수입니다.
func (r *Room) stepLocked() {
	r.stepPlayersLocked() // 모든 플레이어의 이동 입력을 1개씩 처리합니다.

	// 매치가 이미 끝났다면
	if r.ended {
		r.endTicks++ // 종료 후 흐른 틱을 셉니다.
		// 정리 대기 시간이 지났다면
		if r.endTicks >= endLingerTicks {
			r.closeRequested = true // 방을 닫아야 한다고 표시합니다.
		}
		return // 더 진행할 것이 없습니다.
	}

	// 매치가 아직 시작되지 않았다면 (대기실 상태)
	if !r.started {
		n := len(r.members) // 방에 있는 사람 수입니다.
		// 최소 인원 이상이라면
		if n >= minPlayersToStart {
			r.lobbyTicks++ // 대기 시간을 셉니다.
		} else {
			r.lobbyTicks = 0 // 인원이 모자라면 대기 시간을 처음부터 다시 셉니다.
		}
		// 6명이 다 찼거나, 최소 인원이 모인 채 10초가 지났다면
		if n >= maxRoomPlayers || (n >= minPlayersToStart && r.lobbyTicks >= lobbyWaitTicks) {
			r.startMatchLocked() // 매치를 시작합니다.
		}
		return // 이번 틱은 여기까지입니다.
	}

	// ----- 여기부터는 매치 진행 중입니다 -----
	r.matchTick++              // 매치 틱을 1 올립니다. (match_time 이 0.05초 늘어납니다)
	r.stepProjectilesLocked()  // 투사체를 이동시키고 충돌을 검사합니다.
	r.stepZoneLocked()         // 자기장 밖 사람에게 피해를 줍니다. (1초마다)
	r.stepRespawnLocked()      // 부활 시간이 된 사람을 되살립니다.
	r.dirty = true             // 매치 시간이 매 틱 바뀌므로 항상 방송합니다.
	r.checkMatchEndLocked()    // 종료 조건을 검사합니다.
}

// 방마다 독립적으로 돌아가는 "서버 틱 고루틴"입니다. 방이 만들어질 때 시작됩니다.
// 다음 틱의 "마감 시각"을 0.05초씩 정직하게 전진시키며, 밀렸을 때는 최대 3틱까지만 따라잡습니다.
func (r *Room) run() {
	next := time.Now().Add(tickInterval) // 첫 번째 틱의 마감 시각입니다.
	timer := time.NewTimer(tickInterval) // 마감 시각에 울리는 타이머입니다.
	defer timer.Stop()                   // 함수가 끝나면 타이머를 끕니다.
	// 방이 사라질 때까지 계속 반복합니다.
	for {
		select {
		case <-timer.C: // 타이머가 울렸다면 (틱 시간)
			now := time.Now() // 지금 시각입니다.
			steps := 0        // 이번에 처리한 틱 수를 셉니다.
			doClose := false  // 방을 닫아야 하는지 표시합니다.

			r.mu.Lock() // 칠판을 읽고 고치는 동안 방 열쇠를 잠급니다.
			// 마감이 지난 틱이 있고, 아직 따라잡기 상한(3틱)을 넘기지 않았다면 반복합니다.
			for !now.Before(next) && steps < maxCatchUpTicks {
				r.tick++                      // 틱 번호를 1 올립니다.
				r.stepLocked()                // 딱 1틱만큼 방 전체를 진행합니다.
				next = next.Add(tickInterval) // 다음 마감 시각을 0.05초 뒤로 전진시킵니다.
				steps++                       // 처리한 틱 수를 올립니다.
			}
			// 상한까지 처리했는데도 아직 마감이 지나 있다면 (서버가 많이 밀린 상태)
			if !now.Before(next) {
				log.Printf("[경고] 방 %d 의 서버 틱이 많이 밀려 따라잡기를 포기하고 기준 시각을 초기화합니다. (밀림 %v)", r.id, now.Sub(next)) // 기록을 남깁니다.
				next = now.Add(tickInterval)                                                                                         // 기준 시각을 지금으로 리셋합니다.
			}
			// 이번에 칠판이 바뀌었다면 (스냅샷은 마지막 상태로 딱 1번만 보냅니다)
			if r.dirty {
				r.dirty = false            // 바뀜 표시를 끕니다.
				snap := r.snapshotLocked() // 칠판 전체를 사진 찍어 패킷으로 만듭니다.
				// 사진 촬영에 성공했다면
				if snap != nil {
					r.broadcastLocked(snap, 0) // 방의 모든 연결자에게 묶음 배송합니다.
				}
			}
			// 방을 닫아야 하고 아직 닫기 작업을 시작하지 않았다면
			if r.closeRequested && !r.closing {
				r.closing = true // 닫기 작업을 시작했다고 표시합니다.
				doClose = true   // 열쇠를 푼 뒤에 닫도록 표시합니다.
			}
			r.mu.Unlock() // 방 열쇠를 풉니다.

			// 방 닫기는 관리자 열쇠가 필요하므로, 방 열쇠를 푼 뒤 별도 고루틴에서 실행합니다. (열쇠 순서 위반 방지)
			if doClose {
				go roomManager.closeRoom(r) // 방을 닫습니다.
			}
			timer.Reset(time.Until(next)) // 다음 마감 시각까지 남은 시간으로 타이머를 다시 맞춥니다.
		case <-r.stop: // 방이 없어졌다는 신호가 왔다면
			return // 틱 고루틴을 끝냅니다.
		}
	}
}

// 접속자를 방에 배정하는 함수입니다. 재접속이면 원래 방의 원래 자리로 되돌립니다.
// 두 번째 반환값이 true 면 "재접속으로 복귀했다"는 뜻입니다.
func (rm *RoomManager) Join(c *Client) (*Room, bool) {
	rm.mu.Lock()         // 방 목록을 훑는 동안 다른 변경을 막기 위해 관리자 열쇠를 잠급니다.
	defer rm.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	// [재접속 확인] 이 플레이어가 원래 속해 있던 방이 있는지 찾아봅니다.
	if room, ok := rm.playerRooms[c.playerID]; ok {
		room.mu.Lock() // 방 열쇠를 잠급니다.
		// 칠판에 이 사람의 자리가 아직 남아 있다면 (유예 시간 안에 돌아온 경우)
		if m, exists := room.members[c.playerID]; exists {
			// 돌아가고 있던 유예 타이머가 있다면
			if m.graceTimer != nil {
				m.graceTimer.Stop() // 타이머를 멈춥니다.
				m.graceTimer = nil  // 타이머 기록을 지웁니다.
			}
			m.client = c                    // 새 연결을 이 자리에 다시 연결합니다.
			m.inputQueue = m.inputQueue[:0] // 옛 입력 줄을 비웁니다.
			m.receivedSeq = 0               // 새 연결은 입력 번호를 처음부터 다시 셉니다.
			m.processedSeq = 0              // 처리된 번호도 함께 초기화합니다.
			m.windowStart = time.Now()      // 패킷 빈도 측정을 새로 시작합니다.
			m.windowCount = 0               // 패킷 수를 0 으로 되돌립니다.
			room.dirty = true               // 다른 사람들도 최신 상태를 받도록 표시합니다.
			// 복귀한 사람에게 방의 최신 칠판 사진을 즉시 보내 줍니다.
			if snap := room.snapshotLocked(); snap != nil {
				c.Enqueue(snap) // 우편함에 넣습니다.
			}
			room.mu.Unlock()  // 방 열쇠를 풉니다.
			return room, true // 원래 방으로 복귀했다고 알립니다.
		}
		room.mu.Unlock()                   // 자리가 없었다면 방 열쇠를 풉니다.
		delete(rm.playerRooms, c.playerID) // 낡은 기록이므로 지웁니다.
	}

	// [신규 입장] 자리가 있고, 아직 시작하지 않은 방을 먼저 만들어진 순서대로 찾습니다.
	var target *Room // 배정할 방을 담을 변수입니다.
	for _, room := range rm.rooms {
		room.mu.Lock() // 상태를 확인하기 위해 방 열쇠를 잠급니다.
		// 자리가 남았고, 매치가 시작되지도 끝나지도 않은 방인지 확인합니다.
		available := len(room.members) < maxRoomPlayers && !room.started && !room.ended
		room.mu.Unlock() // 방 열쇠를 풉니다.
		// 입장 가능한 방이라면
		if available {
			target = room // 이 방으로 정합니다.
			break         // 더 찾지 않습니다.
		}
	}

	// 입장 가능한 방이 없다면 새 방을 만듭니다.
	if target == nil {
		target = &Room{
			id:      rm.nextRoomID,       // 방 번호를 붙입니다.
			members: map[int64]*Member{}, // 빈 칠판을 만듭니다.
			stop:    make(chan struct{}), // 틱 중지 신호 통로를 만듭니다.
		}
		rm.nextRoomID++                     // 다음 방을 위해 번호를 1 올립니다.
		rm.rooms = append(rm.rooms, target) // 방 목록에 추가합니다.
		go target.run()                     // 이 방 전용 고정 틱 고루틴을 시작합니다.
		log.Printf("방 %d 가 새로 만들어졌습니다.", target.id) // 기록을 남깁니다.
	}

	target.mu.Lock() // 칠판을 고치기 위해 방 열쇠를 잠급니다.
	// [서버 권위] 아직 아무도 쓰지 않는 가장 앞 번호의 스폰 포인트를 고릅니다.
	var used [maxRoomPlayers]bool // 사용 중인 스폰 포인트 표시판입니다.
	// 방의 모든 사람을 살펴봅니다.
	for _, mm := range target.members {
		// 스폰 번호가 정상 범위라면
		if mm.spawnIndex >= 0 && mm.spawnIndex < maxRoomPlayers {
			used[mm.spawnIndex] = true // 사용 중으로 표시합니다.
		}
	}
	idx := 0 // 고른 스폰 번호입니다.
	// 사용 중인 번호를 건너뛰며 빈 번호를 찾습니다.
	for idx < maxRoomPlayers-1 && used[idx] {
		idx++ // 다음 번호로 넘어갑니다.
	}
	spawn := spawnPoints[idx] // 고른 스폰 포인트의 좌표입니다.
	// 새 기록을 만듭니다. 위치는 서버가 정한 스폰 위치에서 시작합니다.
	member := &Member{
		playerID:     c.playerID,     // 플레이어 번호입니다.
		client:       c,              // 연결된 접속자입니다.
		x:            spawn[0],       // 시작 좌우 위치입니다.
		y:            0,              // 시작 높이입니다.
		z:            spawn[1],       // 시작 앞뒤 위치입니다.
		windowStart:  time.Now(),     // 패킷 빈도 측정을 시작합니다.
		spawnIndex:   idx,            // 배정받은 스폰 번호입니다.
		hp:           playerMaxHP,    // 체력을 가득 채웁니다.
		respawnsLeft: maxRespawns,    // 부활 횟수를 채웁니다.
	}
	target.members[c.playerID] = member // 칠판에 이 사람을 적습니다.
	rm.playerRooms[c.playerID] = target // "이 사람은 이 방 소속"이라고 장부에 적습니다.
	target.dirty = true                 // 칠판이 바뀌었다고 표시합니다.
	// 기존 사람들에게 "새 사람이 들어왔어요" 알림을 만듭니다.
	enter := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_Enter{Enter: &PlayerEnter{
			PlayerId: member.playerID,                                 // 새로 들어온 사람의 번호입니다.
			Position: &Vector3{X: member.x, Y: member.y, Z: member.z}, // 서버가 정한 입장 위치입니다.
		}},
	})
	// 알림 포장에 성공했다면
	if enter != nil {
		target.broadcastLocked(enter, c.playerID) // 새로 들어온 본인을 제외한 모두에게 알립니다.
	}
	// 새로 들어온 사람에게 방 전체의 칠판 사진을 즉시 보내 줍니다.
	if snap := target.snapshotLocked(); snap != nil {
		c.Enqueue(snap) // 우편함에 넣습니다.
	}
	target.mu.Unlock()   // 방 열쇠를 풉니다.
	return target, false // 신규 입장이라고 알립니다.
}

// 연결이 갑자기 끊겼을 때 호출됩니다. 방에서 내보내지 않고 "재접속 유예 타이머"를 시작합니다.
func (rm *RoomManager) Detach(room *Room, c *Client) {
	room.mu.Lock()         // 칠판을 고치기 위해 방 열쇠를 잠급니다.
	defer room.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	m, ok := room.members[c.playerID] // 이 사람의 기록을 찾습니다.
	// 기록이 없거나, 칠판에 연결된 접속자가 "나"가 아니라면 (새 연결로 교체되었거나 이미 퇴장함)
	if !ok || m.client != c {
		return // 할 일이 없습니다.
	}
	m.client = nil                  // 연결이 끊겼으므로 접속자 칸을 비웁니다. (기록과 마지막 위치는 남깁니다)
	m.inputQueue = m.inputQueue[:0] // 끊긴 사람의 처리 대기 입력을 모두 버립니다. (제자리에 서 있게 됩니다)
	playerID := c.playerID          // 타이머 안에서 쓸 수 있게 번호를 복사해 둡니다.
	// graceDuration(15초) 뒤에 실행될 타이머를 시작합니다.
	m.graceTimer = time.AfterFunc(graceDuration, func() {
		rm.expire(room, playerID, m) // 15초가 지나도 안 돌아오면 완전히 퇴장시킵니다.
	})
	log.Printf("플레이어 %d 연결 끊김 -> 방 %d 에서 %v 동안 자리를 유지합니다.", playerID, room.id, graceDuration) // 기록을 남깁니다.
}

// 유예 시간이 끝났을 때 타이머가 호출하는 함수입니다. 아직도 돌아오지 않았다면 완전히 퇴장시킵니다.
func (rm *RoomManager) expire(room *Room, playerID int64, m *Member) {
	rm.mu.Lock()           // 방 목록도 고칠 수 있으므로 관리자 열쇠를 먼저 잠급니다.
	defer rm.mu.Unlock()   // 함수가 끝나면 자동으로 풉니다.
	room.mu.Lock()         // 그다음 방 열쇠를 잠급니다. (열쇠 순서: 관리자 -> 방)
	defer room.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	// 칠판의 기록이 그 사이 바뀌었거나, 이미 재접속해서 접속자가 연결되어 있다면
	if room.members[playerID] != m || m.client != nil {
		return // 퇴장시키면 안 되므로 아무것도 하지 않습니다.
	}
	log.Printf("플레이어 %d 가 유예 시간 안에 돌아오지 않아 방 %d 에서 퇴장 처리합니다.", playerID, room.id) // 기록을 남깁니다.
	rm.removeLocked(room, playerID)                                                       // 완전히 퇴장시킵니다.
}

// 연결이 "정상적으로 닫혔을 때" 또는 도배로 쫓겨날 때 유예 없이 즉시 퇴장시키는 함수입니다.
func (rm *RoomManager) LeaveNow(room *Room, c *Client) {
	rm.mu.Lock()           // 관리자 열쇠를 잠급니다.
	defer rm.mu.Unlock()   // 함수가 끝나면 자동으로 풉니다.
	room.mu.Lock()         // 방 열쇠를 잠급니다.
	defer room.mu.Unlock() // 함수가 끝나면 자동으로 풉니다.

	m, ok := room.members[c.playerID] // 이 사람의 기록을 찾습니다.
	// 기록이 없거나, 연결된 접속자가 "나"가 아니라면
	if !ok || m.client != c {
		return // 할 일이 없습니다.
	}
	log.Printf("플레이어 %d 가 방 %d 에서 즉시 퇴장합니다.", c.playerID, room.id) // 기록을 남깁니다.
	rm.removeLocked(room, c.playerID)                                    // 즉시 퇴장시킵니다.
}

// 플레이어를 방에서 완전히 지우는 내부 함수입니다. (관리자 열쇠와 방 열쇠를 모두 쥔 상태에서만 호출)
func (rm *RoomManager) removeLocked(room *Room, playerID int64) {
	m := room.members[playerID] // 지울 기록을 가져옵니다.
	// 유예 타이머가 돌고 있다면
	if m != nil && m.graceTimer != nil {
		m.graceTimer.Stop() // 멈춥니다.
	}
	delete(room.members, playerID)   // 칠판에서 지웁니다.
	delete(rm.playerRooms, playerID) // 소속 장부에서도 지웁니다.
	room.dirty = true                // 칠판이 바뀌었다고 표시합니다.
	// 남은 사람들에게 보낼 "퇴장 알림"을 만듭니다.
	leave := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_Leave{Leave: &PlayerLeave{PlayerId: playerID}},
	})
	// 알림 포장에 성공했다면
	if leave != nil {
		room.broadcastLocked(leave, playerID) // 남은 연결자들에게 알립니다.
	}
	// 방에 아무도 남지 않았고 아직 닫히지 않았다면
	if len(room.members) == 0 && !room.closed {
		remaining := []*Room{} // 남길 방들을 담을 새 목록입니다.
		// 기존 방 목록을 하나씩 살펴봅니다.
		for _, r := range rm.rooms {
			// 방금 비어버린 방이 아니라면
			if r != room {
				remaining = append(remaining, r) // 남길 목록에 넣습니다.
			}
		}
		rm.rooms = remaining // 새 목록으로 교체합니다.
		room.closed = true   // 닫힘 표시를 켭니다. (stop 을 두 번 닫지 않기 위함)
		close(room.stop)     // 이 방의 틱 고루틴에게 "그만해"라고 알립니다.
		log.Printf("방 %d 가 비어서 삭제되었습니다.", room.id) // 삭제 기록을 남깁니다.
	}
}

// [13단계] 매치가 끝난 방을 닫는 함수입니다. 모든 접속자의 연결을 끊어, 유니티의 자동 재접속이 새 방으로 들어가게 합니다.
func (rm *RoomManager) closeRoom(room *Room) {
	rm.mu.Lock() // 관리자 열쇠를 먼저 잠급니다.
	room.mu.Lock() // 그다음 방 열쇠를 잠급니다. (열쇠 순서: 관리자 -> 방)

	clients := []*Client{} // 연결을 끊을 접속자 목록입니다. (열쇠를 푼 뒤에 끊습니다)
	// 방의 모든 사람을 정리합니다.
	for id, m := range room.members {
		// 유예 타이머가 돌고 있다면
		if m.graceTimer != nil {
			m.graceTimer.Stop() // 멈춥니다.
		}
		// 연결 중인 사람이라면
		if m.client != nil {
			clients = append(clients, m.client) // 끊을 목록에 넣습니다.
		}
		// 소속 장부가 이 방을 가리키고 있다면
		if rm.playerRooms[id] == room {
			delete(rm.playerRooms, id) // 소속 기록을 지웁니다. (다시 접속하면 새 방에 배정됩니다)
		}
		delete(room.members, id) // 칠판에서도 지웁니다.
	}
	remaining := []*Room{} // 남길 방들을 담을 새 목록입니다.
	// 기존 방 목록을 하나씩 살펴봅니다.
	for _, r := range rm.rooms {
		// 이 방이 아니라면
		if r != room {
			remaining = append(remaining, r) // 남길 목록에 넣습니다.
		}
	}
	rm.rooms = remaining // 새 목록으로 교체합니다.
	// 아직 stop 통로를 닫지 않았다면
	if !room.closed {
		room.closed = true // 닫힘 표시를 켭니다.
		close(room.stop)   // 틱 고루틴에게 "그만해"라고 알립니다.
	}
	room.mu.Unlock() // 방 열쇠를 풉니다.
	rm.mu.Unlock()   // 관리자 열쇠를 풉니다.

	// 열쇠를 푼 뒤에 연결을 끊습니다. (연결이 끊기면 각 접속자의 정리 코드가 열쇠를 다시 잡기 때문입니다)
	for _, c := range clients {
		c.Close() // 연결을 끊습니다.
	}
	log.Printf("방 %d 가 매치 종료 후 닫혔습니다. (접속자 %d명 연결 종료)", room.id, len(clients)) // 기록을 남깁니다.
}

// ===================== 웹소켓 업그레이드 도구 =====================

// 일반 HTTP 연결을 WebSocket 연결로 "업그레이드"해 주는 도구입니다.
var upgrader = websocket.Upgrader{
	// 어디서 접속하든 허용합니다. (모바일 앱은 Origin 헤더를 보내지 않으며, 인증은 토큰으로 합니다.)
	CheckOrigin: func(r *http.Request) bool { return true },
}

// [보안] 웹소켓 접속 요청에서 토큰을 꺼내는 함수입니다.
// 1순위: Authorization: Bearer <토큰> 헤더 / 2순위(헤더가 없을 때만, ALLOW_QUERY_TOKEN=true 일 때만): 주소의 ?token=... 값
func extractToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization")) // 헤더 값을 꺼내 앞뒤 공백을 지웁니다.
	// 헤더가 있다면
	if header != "" {
		const prefix = "bearer " // "Bearer " 로 시작해야 하는 규칙입니다. (대소문자 구분 없음)
		// 형식이 "Bearer 토큰" 이 맞다면
		if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
			return strings.TrimSpace(header[len(prefix):]) // 뒤쪽의 토큰 부분만 돌려줍니다.
		}
		return "" // 헤더가 있는데 형식이 틀리면 인증 실패로 처리합니다.
	}
	// 헤더가 없고 쿼리 방식이 허용되어 있다면
	if allowQueryToken {
		return r.URL.Query().Get("token") // 주소 뒤의 ?token=... 값을 돌려줍니다.
	}
	return "" // 그 외에는 토큰이 없는 것으로 봅니다.
}

// 입력값 하나가 정상인지 검사하는 함수입니다. (숫자가 아니거나 무한대이거나 터무니없이 크면 비정상)
func isValidInput(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= maxInputMagnitude
}

// ===================== HTTP 핸들러 =====================

// 서버가 켜져 있는지 브라우저로 확인하기 위한 간단한 안내 화면 함수입니다.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("게임 서버가 정상 작동 중입니다!")) // 화면에 서버 동작 중이라는 글자를 보여 줍니다.
}

// 로그인 요청(HTTP)을 처리하는 함수입니다. 유니티가 /login 주소로 보냅니다.
func loginHandler(w http.ResponseWriter, r *http.Request) {
	// 로그인은 POST 방식만 허용합니다.
	if r.Method != http.MethodPost {
		http.Error(w, "POST 방식만 사용할 수 있습니다", http.StatusMethodNotAllowed) // 허용되지 않는 방식이라고 알립니다.
		return                                                                // 함수를 끝냅니다.
	}

	ip := getClientIP(r) // [보안] 진짜 접속자 IP 를 알아냅니다.
	// [보안] 이 IP 의 로그인 요청이 허용량을 넘었다면
	if !loginLimiter.Allow(ip) {
		log.Printf("[보안] 로그인 요청 횟수 초과로 차단합니다: IP=%s", ip)             // 차단 기록을 남깁니다.
		w.Header().Set("Retry-After", "1")                                     // "1초 뒤에 다시 시도하세요"라고 알립니다.
		http.Error(w, "요청이 너무 많습니다. 잠시 후 다시 시도하세요", http.StatusTooManyRequests) // 429 를 돌려줍니다.
		return                                                                 // DB 와 Redis 를 건드리지 않고 끝냅니다.
	}

	// 유니티가 보낸 데이터를 읽습니다. 최대 1MB까지만 읽어 서버를 보호합니다.
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	// 읽다가 문제가 생겼다면
	if err != nil {
		http.Error(w, "요청을 읽을 수 없습니다", http.StatusBadRequest) // "잘못된 요청"이라고 알립니다.
		return                                                  // 함수를 끝냅니다.
	}

	req := &LoginRequest{} // 받은 데이터를 담을 빈 로그인 요청 양식을 준비합니다.
	// 받은 데이터를 로그인 요청 양식으로 "개봉"합니다.
	if err := proto.Unmarshal(body, req); err != nil {
		http.Error(w, "패킷 형식이 올바르지 않습니다", http.StatusBadRequest) // 양식에 맞지 않으면 거절합니다.
		return                                                      // 함수를 끝냅니다.
	}

	res := &LoginResponse{} // 유니티에 돌려줄 로그인 응답 양식을 준비합니다.

	// 디바이스 ID가 비어 있으면
	if req.DeviceId == "" {
		res.Success = false                    // 실패로 표시합니다.
		res.Message = "디바이스 ID가 비어 있습니다" // 실패 이유를 적습니다.
	} else if len(req.DeviceId) > maxDeviceIDLength {
		// 디바이스 ID가 비정상적으로 길다면
		res.Success = false                   // 실패로 표시합니다.
		res.Message = "디바이스 ID가 너무 깁니다" // 실패 이유를 적습니다.
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), dbTimeout) // DB 와 Redis 작업 전체에 줄 제한시간을 정합니다.
		defer cancel()                                             // 함수가 끝나면 제한시간 장치를 정리합니다.

		playerID, dbErr := getOrCreatePlayer(ctx, req.DeviceId) // [PostgreSQL] 유저를 찾거나 새로 가입시킵니다.
		// DB 작업에 실패했다면
		if dbErr != nil {
			log.Println("[DB] 유저 조회/가입 실패:", dbErr)                                    // 이유를 기록합니다.
			http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable) // 503 을 돌려줍니다.
			return                                                                       // 함수를 끝냅니다.
		}

		token, tokenErr := issueToken(ctx, playerID) // [Redis] 새 토큰을 만들어 만료시간과 함께 저장합니다.
		// 토큰 저장에 실패했다면
		if tokenErr != nil {
			log.Println("[Redis] 토큰 발급 실패:", tokenErr)                                  // 이유를 기록합니다.
			http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable) // 503 을 돌려줍니다.
			return                                                                       // 함수를 끝냅니다.
		}

		res.Success = true       // 성공으로 표시합니다.
		res.PlayerId = playerID  // DB 가 배정한 플레이어 번호를 담습니다.
		res.SessionToken = token // 발급한 세션 토큰을 담습니다.
		res.Message = "로그인 성공"  // 안내 문구를 적습니다.
		log.Printf("로그인: IP=%s, 기기=%s, 플레이어번호=%d, 토큰 유효시간=%v", ip, req.DeviceId, playerID, tokenTTL) // 기록을 남깁니다. (토큰은 기록하지 않습니다)
	}

	out, err := proto.Marshal(res) // 응답 양식을 전송 가능한 데이터로 "포장"합니다.
	// 포장에 실패했다면
	if err != nil {
		http.Error(w, "응답 생성 실패", http.StatusInternalServerError) // 서버 내부 오류라고 알립니다.
		return                                                    // 함수를 끝냅니다.
	}
	w.Header().Set("Content-Type", "application/x-protobuf") // "이 데이터는 프로토콜 버퍼입니다"라고 표시합니다.
	w.Write(out)                                             // 포장한 응답을 유니티로 보냅니다.
}

// [13단계] 이동 입력 패킷(PlayerInput) 하나를 검증하고 방에 전달하는 도우미 함수입니다.
// 돌려주는 값이 true 면 "도배 공격이므로 내보내야 한다"는 뜻입니다.
func handleMoveInput(room *Room, client *Client, in *PlayerInput) bool {
	// 패킷이 비어 있거나 순서 번호가 0 이라면 (입력이 아닌 패킷)
	if in == nil || in.GetSequenceId() == 0 {
		return false // 무시합니다.
	}
	inputX := float64(in.GetInputX()) // 좌우 입력값을 꺼냅니다.
	inputZ := float64(in.GetInputZ()) // 앞뒤 입력값을 꺼냅니다.
	// 하나라도 비정상 값이라면
	if !isValidInput(inputX) || !isValidInput(inputZ) {
		log.Printf("플레이어 %d 의 비정상 입력을 버립니다.", client.playerID) // 기록을 남깁니다.
		return false                                                  // 버립니다.
	}
	return room.SetInput(client, float32(inputX), float32(inputZ), in.GetSequenceId()) // 방의 입력 줄에 세웁니다.
}

// 실시간 입력 처리(WebSocket)를 담당하는 함수입니다. 유니티가 /ws 주소로 접속합니다.
func wsHandler(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r) // [보안] 진짜 접속자 IP 를 알아냅니다.

	token := extractToken(r) // [보안] 요청에서 토큰을 꺼냅니다.
	// 토큰이 아예 없다면
	if token == "" {
		http.Error(w, "세션 토큰이 필요합니다", http.StatusUnauthorized) // 401 로 차단합니다.
		log.Println("웹소켓 차단: 토큰 없음 IP=" + ip)                     // 차단 기록을 남깁니다.
		return                                                      // 함수를 끝냅니다.
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout) // Redis 조회에 줄 제한시간을 정합니다.
	playerID, valid, err := validateToken(ctx, token)          // [보안] Redis 에서 토큰을 조회합니다.
	cancel()                                                   // 제한시간 장치를 정리합니다.
	// Redis 자체에 문제가 있어 판단이 불가능하다면
	if err != nil {
		log.Println("[Redis] 토큰 조회 실패:", err)                                           // 이유를 기록합니다.
		http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable) // 401 이 아니라 503 을 돌려줍니다.
		return                                                                           // 함수를 끝냅니다.
	}
	// 없거나 만료된 토큰이라면
	if !valid {
		http.Error(w, "유효하지 않거나 만료된 세션 토큰입니다", http.StatusUnauthorized) // 401 로 차단합니다.
		log.Println("웹소켓 차단: 잘못되었거나 만료된 토큰 IP=" + ip)                    // 차단 기록을 남깁니다.
		return                                                              // 함수를 끝냅니다.
	}

	conn, err := upgrader.Upgrade(w, r, nil) // 검증을 통과했으니 일반 HTTP 연결을 WebSocket 연결로 바꿉니다.
	// 바꾸기에 실패했다면
	if err != nil {
		log.Println("WebSocket 연결 실패:", err) // 이유를 기록합니다.
		return                                  // 함수를 끝냅니다.
	}

	conn.SetReadLimit(maxPacketSize)                   // 받을 수 있는 패킷 최대 크기를 제한합니다.
	conn.SetReadDeadline(time.Now().Add(pongWait))     // "pongWait 안에 아무 소식이 없으면 죽은 연결"이라는 기한을 정합니다.
	// 상대가 확인 신호(Ping)에 응답(Pong)하면 기한을 새로 연장합니다.
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait)) // 기한을 연장합니다.
		return nil                                     // 문제 없음을 알립니다.
	})

	client := newClient(conn, playerID) // 이 접속자의 정보를 만듭니다. (플레이어 번호는 토큰으로 확인된 진짜 번호입니다)
	go client.writePump()               // 이 접속자 전용 배달 고루틴을 시작합니다.

	activeMutex.Lock() // 현재 접속자 명단을 고치는 동안 열쇠를 잠급니다.
	// 같은 플레이어가 이미 연결 중이라면
	if old, exists := activeClients[playerID]; exists {
		old.Close() // 이전 연결을 끊습니다. (한 계정이 두 자리를 차지하지 못하게 함)
		log.Printf("플레이어 %d 의 이전 연결을 종료합니다 (중복 접속).", playerID) // 기록을 남깁니다.
	}
	activeClients[playerID] = client // 새 연결을 명단에 등록합니다.
	activeMutex.Unlock()             // 열쇠를 풉니다.

	room, resumed := roomManager.Join(client) // 방에 배정합니다. (재접속이면 원래 방, 신규면 입장 가능한 방)
	// 재접속으로 복귀했다면
	if resumed {
		log.Printf("플레이어 %d 재접속 복귀 -> 방 %d (현재 %d/%d명, IP=%s)", playerID, room.id, room.Count(), maxRoomPlayers, ip) // 복귀 기록을 남깁니다.
	} else {
		log.Printf("플레이어 %d 입장 -> 방 %d (현재 %d/%d명, IP=%s)", playerID, room.id, room.Count(), maxRoomPlayers, ip) // 입장 기록을 남깁니다.
	}

	// 이 함수가 끝날 때(연결이 끊길 때) 자동으로 실행할 정리 작업입니다.
	defer func() {
		roomManager.Detach(room, client) // 방에서 바로 내보내지 않고 재접속 유예 타이머를 시작합니다. (이미 퇴장 처리됐다면 아무 일도 하지 않습니다)
		activeMutex.Lock()               // 현재 접속자 명단을 고치기 위해 열쇠를 잠급니다.
		// 명단에 적힌 연결이 "나 자신"일 때만 지웁니다.
		if activeClients[playerID] == client {
			delete(activeClients, playerID) // 명단에서 나를 지웁니다.
		}
		activeMutex.Unlock() // 열쇠를 풉니다.
		client.Close()       // 연결을 완전히 닫습니다.
		log.Printf("플레이어 %d 연결 종료", playerID) // 종료 기록을 남깁니다.
	}()

	// 연결이 끊길 때까지 계속 메시지를 기다리는 반복문입니다.
	for {
		msgType, data, err := conn.ReadMessage() // 유니티가 보낸 메시지를 하나 받습니다.
		// 받다가 오류가 나면(연결이 끊겼거나 기한 초과)
		if err != nil {
			// 유니티가 "정상 종료(코드 1000)"로 닫은 것이라면
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				roomManager.LeaveNow(room, client) // 유예 없이 즉시 퇴장시킵니다.
			}
			return // 반복을 끝내고 함수를 종료합니다. (위의 정리 작업이 실행됩니다)
		}
		conn.SetReadDeadline(time.Now().Add(pongWait)) // 메시지가 왔다는 것은 살아 있다는 뜻이므로 기한을 연장합니다.
		// 바이너리(패킷) 형태가 아닌 메시지는 무시합니다.
		if msgType != websocket.BinaryMessage {
			continue // 다음 메시지를 기다립니다.
		}

		kick := false          // 이 패킷 때문에 접속을 끊어야 하는지 나타냅니다.
		cm := &ClientMessage{} // [이중 파싱 1단계] 먼저 새 포장지(ClientMessage)로 개봉을 시도합니다.
		// 개봉에 성공했고 안에 내용(payload)이 들어 있다면
		if err := proto.Unmarshal(data, cm); err == nil && cm.Payload != nil {
			// 들어 있는 내용의 종류에 따라 처리를 나눕니다.
			switch p := cm.Payload.(type) {
			case *ClientMessage_Input: // 이동 입력이라면
				kick = handleMoveInput(room, client, p.Input) // 이동 입력으로 처리합니다.
			case *ClientMessage_Attack: // 공격 입력이라면
				ax := float64(p.Attack.GetDirX()) // 발사 방향의 좌우 성분입니다. (값이 비어 있어도 안전하게 0 이 나옵니다)
				az := float64(p.Attack.GetDirZ()) // 발사 방향의 앞뒤 성분입니다.
				// 방향 값이 정상이라면
				if isValidInput(ax) && isValidInput(az) {
					kick = room.SetAttack(client, ax, az, p.Attack.GetIsAutoAim()) // 공격으로 처리합니다.
				} else {
					log.Printf("플레이어 %d 의 비정상 공격 방향을 버립니다.", playerID) // 기록을 남깁니다.
				}
			case *ClientMessage_SelectCard: // 카드 선택이라면
				log.Printf("[14단계 예정] 플레이어 %d 카드 선택 수신(인덱스 %d) - 아직 처리하지 않고 무시합니다.", playerID, p.SelectCard.GetCardIndex()) // 로그만 남깁니다.
			}
		} else {
			// [이중 파싱 2단계] 새 포장지로 읽히지 않거나 비어 있으면, 구버전처럼 PlayerInput 단독 패킷으로 다시 시도합니다.
			legacy := &PlayerInput{} // 빈 입력 양식을 준비합니다.
			// 이것도 실패하면
			if err := proto.Unmarshal(data, legacy); err != nil {
				log.Println("패킷 형식 오류:", err) // 오류를 기록합니다.
				continue                         // 이 메시지는 버리고 다음 메시지를 기다립니다.
			}
			kick = handleMoveInput(room, client, legacy) // 구버전 이동 입력으로 처리합니다.
		}

		// 도배 공격이라서 내보내야 한다면
		if kick {
			log.Printf("[안티치트] 플레이어 %d 를 패킷 도배로 퇴장시킵니다. (IP=%s)", playerID, ip) // 기록을 남깁니다.
			roomManager.LeaveNow(room, client)                                          // 유예 없이 즉시 방에서 지웁니다.
			return                                                                      // 함수를 끝냅니다. (위의 정리 작업이 연결을 닫습니다)
		}
	}
}

// 프로그램이 시작되면 가장 먼저 실행되는 함수입니다.
func main() {
	// [보안] 환경변수 ALLOW_QUERY_TOKEN 이 "true" 일 때만 쿼리 토큰 방식을 켭니다.
	allowQueryToken, _ = strconv.ParseBool(strings.TrimSpace(os.Getenv("ALLOW_QUERY_TOKEN")))
	// 쿼리 토큰이 켜져 있다면
	if allowQueryToken {
		log.Println("[경고] ALLOW_QUERY_TOKEN=true : 주소에 토큰이 노출되는 방식이 허용되어 있습니다. WebGL 테스트가 아니라면 끄세요.") // 경고를 남깁니다.
	}

	initStorage() // 필수 환경변수를 검사하고, PostgreSQL 과 Redis 에 연결하고, players 테이블을 만듭니다.

	go loginLimiter.janitor() // 오래된 IP 기록을 주기적으로 청소하는 고루틴을 시작합니다.

	mux := http.NewServeMux()              // 주소별로 처리할 함수를 등록하는 안내판(라우터)을 만듭니다.
	mux.HandleFunc("/", homeHandler)       // 기본 주소(/)로 오면 안내 화면을 보여 줍니다.
	mux.HandleFunc("/login", loginHandler) // /login 주소로 오면 로그인 처리 함수를 실행합니다.
	mux.HandleFunc("/ws", wsHandler)       // /ws 주소로 오면 실시간 처리 함수를 실행합니다.

	addr := getEnv("GAME_LISTEN_ADDR", defaultListenAddr) // 서버가 접속을 기다릴 주소를 정합니다.

	// [보안] 헤더를 너무 천천히 보내는 연결을 끊는 설정이 들어간 서버를 만듭니다. (웹소켓 연결에는 영향이 없습니다)
	server := &http.Server{
		Addr:              addr,              // 접속을 기다릴 주소입니다.
		Handler:           mux,               // 위에서 만든 안내판을 연결합니다.
		ReadHeaderTimeout: headerReadTimeout, // 요청 헤더를 이 시간 안에 다 받지 못하면 연결을 끊습니다.
	}

	log.Printf("서버 시작: %s (고정 틱 %v, 틱당 이동 %.2fm, 방 정원 %d명, 맵 ±%.0fm, 투사체 %.1fm/틱, 쿼리 토큰 허용=%v)",
		addr, tickInterval, moveStepPerTick, maxRoomPlayers, mapLimit, projectileStepPerTick, allowQueryToken) // 시작 안내를 남깁니다.
	log.Fatal(server.ListenAndServe()) // 주소를 열고 접속을 기다립니다. (암호화는 앞단의 Caddy 가 담당합니다)
}