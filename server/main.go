// 이 파일은 실행 가능한 프로그램(main)의 코드라는 선언입니다.
package main

// 이 코드에서 가져다 쓸 도구(라이브러리) 목록입니다.
import (
	"context"         // 작업에 "제한시간"을 걸어 주는 도구입니다. (Go 기본 내장)
	"crypto/rand"     // 예측 불가능한 진짜 무작위 값을 만드는 도구입니다. (토큰 생성용)
	"database/sql"    // 데이터베이스를 다루는 Go 표준 도구입니다.
	"encoding/hex"    // 바이트 데이터를 16진수 글자로 바꾸는 도구입니다.
	"encoding/json"   // [24단계] PostgreSQL JSONB 해금 아이템 목록을 파싱하는 도구입니다.
	"errors"          // 오류의 종류를 비교하는 도구입니다.
	"io"              // 데이터를 읽는 기본 도구입니다.
	"log"             // 화면(터미널)에 기록을 남기는 도구입니다.
	"math"            // 수학 도구입니다. (거리, 각도 계산용)
	mrand "math/rand" // 게임용 무작위 도구입니다. (카드 뽑기, 보석 흩뿌리기 등. 토큰용 crypto/rand 와 구분하려고 mrand 라고 부릅니다)
	"net"             // IP 주소를 해석하는 도구입니다.
	"net/http"        // 웹 서버(HTTP)를 만드는 기본 도구입니다.
	"os"              // 운영체제 환경변수를 읽는 도구입니다.
	"sort"            // 정렬 도구입니다. (순위, 충돌 순서 정렬용)
	"strconv"         // 숫자와 글자를 서로 바꾸는 도구입니다.
	"strings"         // 글자를 다듬고 비교하는 도구입니다.
	"sync"            // 여러 접속이 같은 데이터를 건드릴 때 줄 세우는 도구입니다.
	"time"            // 시간(타이머, 제한시간 등)을 다루는 도구입니다.

	"github.com/gorilla/websocket"     // 실시간 통신(WebSocket) 외부 라이브러리입니다.
	_ "github.com/lib/pq"              // PostgreSQL 연결 드라이버입니다. (_ 는 "등록만 한다"는 뜻입니다)
	"github.com/redis/go-redis/v9"     // Redis 연결 외부 라이브러리입니다.
	"google.golang.org/protobuf/proto" // 패킷 포장/개봉 외부 라이브러리입니다.
)

// ===================== 설정 상수(바뀌지 않는 값) =====================

// 네트워크·보안 관련 설정값 묶음입니다.
const (
	maxRoomPlayers    = 6                // 방 하나의 최대 인원입니다. (6인 개인전)
	writeTimeout      = 3 * time.Second  // 한 명에게 패킷을 보낼 때 기다려 주는 최대 시간입니다.
	maxPacketSize     = 4096             // 웹소켓으로 받을 수 있는 패킷 1개의 최대 크기(바이트)입니다.
	maxDeviceIDLength = 128              // 기기 ID의 최대 글자 수입니다.
	graceDuration     = 15 * time.Second // 연결이 끊긴 유저의 자리를 비워 두고 기다려 주는 시간입니다.
	pingInterval      = 15 * time.Second // 서버가 "살아 있나요?" 확인 신호를 보내는 간격입니다.
	pongWait          = 45 * time.Second // 이 시간 동안 응답이 없으면 연결이 죽은 것으로 판단합니다.
	sendQueueSize     = 64               // 접속자 한 명당 보낼 패킷을 쌓아 두는 대기열 크기입니다.
)

// [24·28단계] 유저 경제·커스터마이징 기본값 상수 및 서버 권위 화이트리스트입니다.
const (
	defaultCharacterID  = "char_default"                                                    // 기본 장착 캐릭터 ID입니다. (스타 바바리안)
	starterCharacterID2 = "char_knight"                                                     // [28단계] 기본 무료 해금 2번째 캐릭터 ID입니다. (뱅가드 나이트)
	defaultSkinID       = "skin_default"                                                    // 기본 장착 스킨 ID입니다. (오리지널)
	starterSkinID2      = "skin_cyber_cyan"                                                 // [28단계] 기본 무료 해금 2번째 스킨 ID입니다. (사이버 시안)
	defaultUnlockedJSON = `["char_default","char_knight","skin_default","skin_cyber_cyan"]` // 초기 해금 아이템 JSONB 기본값입니다.
	maxNicknameLength   = 32                                                                // [27단계] 표시용 닉네임 최대 글자(룬) 수입니다.
)

// [28단계] 서버 권위 유효 캐릭터 ID 화이트리스트입니다. (Unity HeroCustomizationCatalog 와 100% 일치)
var validCharacterIDs = map[string]struct{}{
	"char_default":      {}, // 스타 바바리안 (기본 해금)
	"char_knight":       {}, // 뱅가드 나이트 (기본 해금)
	"char_mage":         {}, // 아스트랄 메이지 (29단계 상점 해금)
	"char_ranger":       {}, // 노바 레인저 (29단계 상점 해금)
	"char_rogue":        {}, // 쉐도우 로그 (29단계 상점 해금)
	"char_rogue_hooded": {}, // 팬텀 후드 (29단계 상점 해금)
}

// [28단계] 서버 권위 유효 스킨 ID 화이트리스트입니다. (Unity HeroCustomizationCatalog 와 100% 일치)
var validSkinIDs = map[string]struct{}{
	"skin_default":      {}, // 오리지널 (기본 해금)
	"skin_cyber_cyan":   {}, // 사이버 시안 (기본 해금)
	"skin_solar_gold":   {}, // 솔라 골드 (29단계 상점 해금)
	"skin_crimson_nova": {}, // 크림슨 노바 (29단계 상점 해금)
	"skin_void_violet":  {}, // 보이드 바이올렛 (29단계 상점 해금)
}

// [29단계] 서버 권위 상점 상품 정의입니다. (가격·재화는 클라이언트가 절대 조작할 수 없도록 서버에서만 결정합니다)
const (
	shopCurrencyCoins = "coins"
	shopCurrencyGems  = "gems"
)

type shopItemDef struct {
	ItemID   string
	Name     string
	Currency string // "coins" 또는 "gems"
	Price    int64
}

// [29단계] 서버 권위 상점 판매 가격표입니다. (Unity HeroCustomizationCatalog 와 100% 동기화)
var shopCatalog = map[string]shopItemDef{
	"char_mage":         {ItemID: "char_mage", Name: "아스트랄 메이지", Currency: shopCurrencyCoins, Price: 300},
	"char_ranger":       {ItemID: "char_ranger", Name: "노바 레인저", Currency: shopCurrencyCoins, Price: 450},
	"char_rogue":        {ItemID: "char_rogue", Name: "쉐도우 로그", Currency: shopCurrencyCoins, Price: 600},
	"char_rogue_hooded": {ItemID: "char_rogue_hooded", Name: "팬텀 후드", Currency: shopCurrencyGems, Price: 50},
	"skin_solar_gold":   {ItemID: "skin_solar_gold", Name: "솔라 골드", Currency: shopCurrencyCoins, Price: 200},
	"skin_crimson_nova": {ItemID: "skin_crimson_nova", Name: "크림슨 노바", Currency: shopCurrencyCoins, Price: 350},
	"skin_void_violet":  {ItemID: "skin_void_violet", Name: "보이드 바이올렛", Currency: shopCurrencyGems, Price: 30},
}

// [27단계] 로비 전적 및 Redis ZSET 트로피 리더보드 설정 상수입니다.
const (
	defaultHistoryLimit     = 10
	maxHistoryLimit         = 20
	defaultLeaderboardLimit = 10
	maxLeaderboardLimit     = 50
	leaderboardSeedLimit    = 100
	leaderboardZSetKey      = "leaderboard:trophies"
	leaderboardSyncKey      = "leaderboard:trophies:synced"
	leaderboardCacheTTL     = 5 * time.Minute

	lobbyRatePerSec = 5.0  // 로비 프로필·리더보드 조회 초당 허용 횟수입니다.
	lobbyBurst      = 12.0 // 순간 최대 허용 조회 횟수입니다.
)

// [25단계] 서버 권위 매치 보상(코인) 및 트로피 변동 상수입니다.
const (
	killBonusCoins           int64   = 15   // 킬당 추가 코인입니다.
	maxRewardKills           int32   = 20   // 이상치 방어용 킬 보상 상한입니다.
	surviveBonusIntervalSec  float32 = 30.0 // 생존 보너스 지급 단위 시간(초)입니다.
	surviveBonusCoinsPerStep int64   = 5    // 30초 생존마다 지급하는 코인입니다.
	maxSurviveBonusSteps     int64   = 7    // 최대 생존 보너스 구간(210초 = 7구간 = +35코인)입니다.
	killBonusTrophies        int64   = 2    // 킬당 추가 트로피입니다.
	maxKillBonusTrophies     int64   = 10   // 킬 보너스 트로피 최대 상한입니다.
)

// 순위별 기본 코인표입니다. (인덱스 0 = 1위 ... 인덱스 5 = 6위 이하)
var rankBaseCoins = [6]int64{100, 70, 50, 35, 25, 15}

// 고정 틱 관련 설정값 묶음입니다. (클라이언트도 반드시 같은 값을 써야 합니다)
const (
	fixedDeltaTime  = 0.05                  // 한 틱이 나타내는 게임 속 시간(초)입니다. 20Hz = 0.05초.
	tickInterval    = 50 * time.Millisecond // 서버 틱의 실제 간격입니다.
	serverMoveSpeed = 5.0                   // 기본 이동 속도(m/초)입니다.
	mapLimitX       = 50.0                  // 가로(X) 맵 경계입니다. (-50 ~ +50 = 100m)
	mapLimitZ       = 25.0                  // 세로(Z) 맵 경계입니다. (-25 ~ +25 = 50m)
	maxCatchUpTicks = 3                     // 서버가 밀렸을 때 한 번에 따라잡을 수 있는 최대 틱 수입니다.
	maxInputQueue   = 16                    // 유저 한 명당 처리 대기 이동 입력의 최대 개수입니다.

	maxInputsPerSec   = 120       // [안티치트] 초당 허용하는 패킷 수입니다.
	inputFloodKick    = 600       // [안티치트] 초당 이 수를 넘게 보내면 도배로 보고 접속을 끊습니다.
	maxInputMagnitude = 1000000.0 // [안티치트] 입력값의 절댓값이 이보다 크면 비정상으로 보고 버립니다.
)

// 전투 관련 설정값 묶음입니다.
const (
	playerMaxHP  = 100.0 // 플레이어 최대 체력입니다.
	playerRadius = 0.5   // 플레이어 피격 반경(m)입니다.

	attackCooldownTicks = 10   // 기본 공격 쿨타임입니다. 10틱 = 0.5초.
	autoAimRange        = 15.0 // 오토에임이 적을 찾는 반경(m)입니다.

	projectileSpeed  = 18.0 // 투사체 속도(m/초)입니다.
	projectileRange  = 15.0 // 투사체 최대 사거리(m)입니다.
	projectileRadius = 0.4  // 투사체 기본 충돌 반경(m)입니다.
	projectileDamage = 25.0 // 투사체 기본 공격력입니다.
	maxProjectiles   = 300  // 방 하나에 동시에 존재할 수 있는 투사체의 최대 개수입니다.
)

// 매치 진행 관련 설정값 묶음입니다. (시간은 틱 단위이며 1초 = 20틱입니다)
const (
	minPlayersToStart       = 2     // 매치를 시작하기 위한 최소 인원입니다.
	lobbyWaitTicks          = 200   // 최소 인원이 모인 뒤 시작까지 기다리는 시간입니다. 200틱 = 10초.
	phase1EndTick           = 1200  // Phase 1(파밍기)이 끝나는 틱입니다. 1:00.
	phase2EndTick           = 3000  // Phase 2(압박기)가 끝나는 틱입니다. 2:30.
	matchDurationTicks      = 4200  // 매치 전체 길이입니다. 3:30.
	phase2EndBoundX         = 15.0  // Phase 2 종료 시점의 가로 안전 구역 반변 길이(m)입니다.
	phase2EndBoundZ         = 7.5   // Phase 2 종료 시점의 세로 안전 구역 반변 길이(m)입니다. (2:1 비율 유지)
	phase3EndBoundX         = 3.75  // Phase 3 종료 시점의 가로 안전 구역 반변 길이(m)입니다.
	phase3EndBoundZ         = 1.875 // Phase 3 종료 시점의 세로 안전 구역 반변 길이(m)입니다.
	zoneDamageIntervalTicks = 20    // 장외 피해를 주는 간격입니다. 20틱 = 1초.
	zoneDamagePhase12       = 10.0  // Phase 1~2 의 장외 피해입니다.
	zoneDamagePhase3        = 20.0  // Phase 3 의 장외 피해입니다.
	respawnDelayTicks       = 60    // 사망 후 부활까지의 시간입니다. 60틱 = 3초.
	maxRespawns             = 1     // Phase 1 에서 부활할 수 있는 횟수입니다.
	endLingerTicks          = 200   // 매치 종료 후 방을 닫기까지 기다리는 시간입니다. 10초.
)

// 몬스터·보스·보석 관련 설정값 묶음입니다.
const (
	boxCount        = 10   // 에너지 캡슐 개수입니다.
	boxHP           = 50.0 // 캡슐 체력입니다.
	boxRadius       = 0.6  // 캡슐 반경(m)입니다.
	boxBlastRadius  = 2.5  // 캡슐 과부하 폭발 반경(m)입니다.
	boxBlastDamage  = 15.0 // 캡슐 폭발 피해입니다.
	boxGems         = 2    // 캡슐 파괴 시 보석 개수입니다.
	mobRespawnTicks = 400  // 캡슐·드론 리스폰 시간입니다. 400틱 = 20초.

	droneCount       = 6    // 경비 드론 개수입니다.
	droneHP          = 80.0 // 드론 체력입니다.
	droneRadius      = 0.5  // 드론 반경(m)입니다.
	droneSpeed       = 3.5  // 드론 속도(m/초)입니다.
	droneAggroRadius = 6.0  // 스폰 지점 기준 감지 반경(m)입니다.
	droneFuseRange   = 1.5  // 이 거리 이내로 접근하면 자폭 타이머가 시작됩니다.
	droneFuseTicks   = 20   // 자폭 경고 시간입니다. 20틱 = 1초.
	droneBlastRadius = 2.5  // 드론 자폭 반경(m)입니다.
	droneBlastDamage = 20.0 // 드론 자폭 피해입니다.
	droneGems        = 3    // 드론 파괴 시 보석 개수입니다.

	bossHP         = 500.0 // 아레나 워든 체력입니다.
	bossRadius     = 1.2   // 워든 반경(m)입니다.
	bossSpeed      = 2.5   // 워든 기본 속도(m/초)입니다.
	bossRageSpeed  = 3.5   // 광폭화 속도(m/초)입니다.
	bossLeash      = 8.0   // 중앙 기준 추격 허용 반경(m)입니다.
	bossReach      = 2.2   // 이 거리에 도달하면 멈추고 강타합니다.
	bossSlamRadius = 2.5   // 강타 반경(m)입니다.
	bossSlamDamage = 30.0  // 강타 피해입니다.
	bossSlamTicks  = 30    // 기본 강타 주기입니다. 1.5초.
	bossRageTicks  = 20    // 광폭화 강타 주기입니다. 1.0초.
	bossRageHP     = 250.0 // 이 체력 이하가 되면 광폭화합니다. (50%)
	bossGems       = 10    // 워든 처치 시 보석 개수입니다.

	// [19.1단계] 보스 다중 공격 패턴 설정값입니다.
	bossSpreadCount     = 3                      // 기본 부채꼴 탄막 발사 수입니다.
	bossRageSpreadCount = 5                      // 광폭화 부채꼴 탄막 발사 수입니다.
	bossSpreadHalfAngle = 20.0 * math.Pi / 180.0 // 부채꼴 탄막 절반 각도(20도)입니다. (전체 40도)
	bossBulletSpeed     = 10.0                   // 보스 탄막 속도(m/초)입니다.
	bossBulletRange     = 12.0                   // 보스 탄막 최대 사거리(m)입니다.
	bossBulletRadius    = 0.35                   // 보스 탄막 충돌 반경(m)입니다.
	bossBulletDamage    = 12.0                   // 보스 탄막 피해량입니다.
	bossSpreadTicks     = 50                     // 기본 부채꼴 탄막 쿨타임입니다. 2.5초.
	bossRageSpreadTicks = 30                     // 광폭화 부채꼴 탄막 쿨타임입니다. 1.5초.

	bossDashMinDist    = 3.0  // 돌진을 시작하는 최소 거리(m)입니다.
	bossTelegraphTicks = 20   // 돌진 전조 경고 시간입니다. 20틱 = 1.0초.
	bossDashSpeed      = 16.0 // 돌진 속도(m/초)입니다.
	bossDashMaxDist    = 8.0  // 돌진 최대 거리(m)입니다.
	bossDashDamage     = 25.0 // 돌진 피해량입니다.
	bossDashKnockback  = 3.0  // 돌진 넉백 거리(m)입니다.
	bossDashTicks      = 140  // 기본 돌진 쿨타임입니다. 7.0초.
	bossRageDashTicks  = 90   // 광폭화 돌진 쿨타임입니다. 4.5초.
	bossDashRecover    = 10   // 돌진 종료 후 경직 시간입니다. 10틱 = 0.5초.

	bossMeteorTicks     = 120  // 기본 보스 유성 쿨타임입니다. 6.0초.
	bossRageMeteorTicks = 80   // 광폭화 보스 유성 쿨타임입니다. 4.0초.
	bossMeteorDelay     = 30   // 보스 유성 폭발 지연 시간입니다. 30틱 = 1.5초.
	bossMeteorRadius    = 2.5  // 보스 유성 폭발 반경(m)입니다.
	bossMeteorDamage    = 20.0 // 보스 유성 피해량입니다.
	bossMeteorCount     = 1    // 기본 보스 유성 개수입니다.
	bossRageMeteorCount = 3    // 광폭화 보스 유성 최대 개수입니다.

	bossInitSpreadDelay = 40  // 보스 등장 후 첫 탄막 대기 틱입니다. 2.0초.
	bossInitDashDelay   = 100 // 보스 등장 후 첫 돌진 대기 틱입니다. 5.0초.
	bossInitMeteorDelay = 60  // 보스 등장 후 첫 유성 대기 틱입니다. 3.0초.

	bossStateIdle      = 0 // 보스 일반 상태입니다.
	bossStateTelegraph = 1 // 보스 돌진 전조 경고 상태입니다.
	bossStateDash      = 2 // 보스 돌진 중 상태입니다.

	gemExp          = 25  // 보석 1개의 경험치입니다.
	gemPickupRadius = 2.5 // 보석을 줍는 반경(m)입니다.
	baseNextExp     = 100 // 레벨 1 에서 레벨 2 까지 필요한 경험치입니다.
	expGrowth       = 1.3 // 레벨업마다 필요 경험치가 늘어나는 배율입니다.
	choiceCount     = 3   // 레벨업 때 제시하는 카드 수입니다.
	choiceTimeout   = 200 // 카드 선택 제한시간입니다. 200틱 = 10초. 지나면 0번 카드가 자동 선택됩니다.
)

// 스킬 카드 관련 설정값 묶음입니다.
const (
	numCards       = 10                     // 카드 종류 수(C01~C10)입니다.
	maxCardLevel   = 3                      // 카드 최대 레벨입니다.
	fanHalfAngle   = 15.0 * math.Pi / 180.0 // C01 부채꼴의 절반 각도(15도)를 라디안으로 바꾼 값입니다. (전체 30도)
	zapInterval    = 60                     // C05 발동 주기입니다. 60틱 = 3초.
	buffTicks      = 80                     // C06 버프 지속 시간입니다. 80틱 = 4초.
	orbOrbit       = 2.0                    // C09 구체가 도는 반경(m)입니다.
	orbRadius      = 0.4                    // C09 구체 자체의 반경(m)입니다.
	orbStep        = 0.15                   // C09 구체가 한 틱에 도는 각도(라디안)입니다.
	orbHitCooldown = 10                     // C09 같은 대상에게 다시 피해를 주기까지의 시간입니다. 10틱 = 0.5초.
	meteorInterval = 100                    // C10 발동 주기입니다. 100틱 = 5초.
	meteorRange    = 15.0                   // C10 목표를 찾는 반경(m)입니다.
	meteorDelay    = 30                     // C10 장판이 터지기까지의 시간입니다. 30틱 = 1.5초.
	meteorRadius   = 3.0                    // C10 폭발 반경(m)입니다.
)

// 카드 ID 목록입니다. 순서가 곧 내부 번호(0~9)입니다.
var cardIDs = [numCards]string{"C01", "C02", "C03", "C04", "C05", "C06", "C07", "C08", "C09", "C10"}

// 카드 레벨별 효과 수치표입니다. (인덱스 0 = 레벨 1, 1 = 레벨 2, 2 = 레벨 3)
var (
	c02Reduce = [3]float64{0.15, 0.25, 0.35} // C02 쿨타임 감소 비율입니다.
	c03Bonus  = [3]float64{0.12, 0.20, 0.28} // C03 이동 속도 증가 비율입니다.
	c04Radius = [3]float64{0.25, 0.40, 0.60} // C04 투사체 반경 증가 비율입니다.
	c04Damage = [3]float64{0.15, 0.25, 0.35} // C04 공격력 증가 비율입니다.
	c05Radius = [3]float64{3.5, 4.2, 5.0}    // C05 피해 반경(m)입니다.
	c05Damage = [3]float64{15, 22, 30}       // C05 고정 피해입니다.
	c06Move   = [3]float64{0.20, 0.30, 0.40} // C06 버프 이동 속도 증가 비율입니다.
	c06Attack = [3]float64{0.25, 0.35, 0.50} // C06 버프 공격 속도 증가 비율입니다.
	c08Heal   = [3]float64{0.15, 0.22, 0.30} // C08 최대 체력 대비 회복 비율입니다.
	c09Damage = [3]float64{10, 15, 20}       // C09 구체 접촉 피해입니다.
	c10Damage = [3]float64{40, 55, 70}       // C10 유성 폭발 피해입니다.
)

// 보안·DB 관련 설정값 묶음입니다.
const (
	tokenTTL          = 1 * time.Hour // 세션 토큰의 유효 시간입니다. Redis 가 이 시간이 지나면 토큰을 지웁니다.
	defaultListenAddr = ":8080"       // 서버가 접속을 기다릴 기본 주소입니다.

	loginRatePerSec      = 2.0              // 한 IP 가 1초에 보낼 수 있는 평균 로그인 요청 수입니다.
	loginBurst           = 5.0              // 한 IP 가 한꺼번에 몰아서 보낼 수 있는 최대 로그인 요청 수입니다.
	limiterCleanInterval = 1 * time.Minute  // 오래된 IP 기록을 청소하는 간격입니다.
	limiterIdleTTL       = 10 * time.Minute // 이 시간 동안 요청이 없던 IP 기록은 지웁니다.
	headerReadTimeout    = 10 * time.Second // 요청 헤더를 이 시간 안에 못 받으면 연결을 끊습니다.

	dbTimeout    = 3 * time.Second  // DB/Redis 작업 1번에 기다려 주는 최대 시간입니다.
	startupWait  = 30 * time.Second // 서버 시작 때 DB/Redis 가 준비되기를 기다려 주는 최대 시간입니다.
	startupRetry = 2 * time.Second  // 시작 때 연결에 실패하면 다시 시도하는 간격입니다.

	defaultRedisAddr = "127.0.0.1:6379" // Redis 접속 주소 기본값입니다. (도커에서는 compose 가 redis:6379 를 지정합니다)
)

// 한 틱에 움직이는 기본 거리입니다. 속도 5.0 × 0.05 = 0.25m 입니다.
const moveStepPerTick float32 = serverMoveSpeed * fixedDeltaTime

// 투사체가 한 틱에 날아가는 거리입니다. 속도 18.0 × 0.05 = 0.9m 입니다.
const projectileStepPerTick float32 = projectileSpeed * fixedDeltaTime

// 맵 경계를 float32 로 바꿔 둔 값입니다.
const mapLimitXF32 float32 = mapLimitX
const mapLimitZF32 float32 = mapLimitZ

// 몬스터 종류 번호입니다. (MobState.kind 와 같은 값입니다)
const (
	mobBox   = 1 // 불안정한 에너지 캡슐입니다.
	mobDrone = 2 // 자폭형 경비 드론입니다.
	mobBoss  = 3 // 아레나 워든입니다.
)

// 몬스터 번호가 플레이어 번호와 겹치지 않게 큰 수에서 시작합니다.
const mobIDBase int64 = 1 << 40

// [보안] 쿼리 토큰(?token=...) 허용 여부입니다. 기본 false 이며 환경변수 ALLOW_QUERY_TOKEN=true 일 때만 켭니다.
var allowQueryToken = false

// [30단계] 게임 모드별 방 정원·매칭·봇 충원·자기장·보상 배율 규칙 정의입니다.
type gameModeSpec struct {
	mode             GameMode
	name             string
	queryKey         string
	maxPlayers       int
	minHumanStart    int
	lobbyWaitTicks   uint32
	soloBotFillTicks uint32
	fillBotsOnStart  bool
	instantBotStart  bool
	maxRespawns      int
	initBoundX       float32
	initBoundZ       float32
	phase1EndTick    uint32
	phase2EndTick    uint32
	durationTicks    uint32
	coinMult         float64
	trophyMult       float64
	spawnBoss        bool
	spawnBoxes       bool
	spawnDrones      bool
}

// [30단계] 게임 모드 열거형을 서버 권위 규칙표로 반환합니다.
func getGameModeSpec(mode GameMode) gameModeSpec {
	switch mode {
	case GameMode_GAME_MODE_BOT_PRACTICE:
		return gameModeSpec{
			mode:             GameMode_GAME_MODE_BOT_PRACTICE,
			name:             "봇 연습전",
			queryKey:         "bot_practice",
			maxPlayers:       maxRoomPlayers,
			minHumanStart:    1,
			lobbyWaitTicks:   0,
			soloBotFillTicks: 0,
			fillBotsOnStart:  true,
			instantBotStart:  true,
			maxRespawns:      maxRespawns,
			initBoundX:       mapLimitXF32,
			initBoundZ:       mapLimitZF32,
			phase1EndTick:    phase1EndTick,
			phase2EndTick:    phase2EndTick,
			durationTicks:    matchDurationTicks,
			coinMult:         0.3,
			trophyMult:       0.0,
			spawnBoss:        true,
			spawnBoxes:       true,
			spawnDrones:      true,
		}
	case GameMode_GAME_MODE_SPEED_DUEL:
		return gameModeSpec{
			mode:             GameMode_GAME_MODE_SPEED_DUEL,
			name:             "스피드 듀얼",
			queryKey:         "speed_duel",
			maxPlayers:       2,
			minHumanStart:    2,
			lobbyWaitTicks:   40,  // 2인 모이면 2초 후 즉시 시작
			soloBotFillTicks: 160, // 1인 대기 8초 초과 시 AI 봇 1기 충원 후 시작
			fillBotsOnStart:  true,
			instantBotStart:  false,
			maxRespawns:      0, // 단판 1v1 결투 (부활 없음)
			initBoundX:       26.0,
			initBoundZ:       13.0,
			phase1EndTick:    400,  // 0:20
			phase2EndTick:    1200, // 1:00
			durationTicks:    1800, // 1:30
			coinMult:         0.6,
			trophyMult:       0.5,
			spawnBoss:        false,
			spawnBoxes:       true,
			spawnDrones:      false,
		}
	default:
		return gameModeSpec{
			mode:             GameMode_GAME_MODE_BATTLE_ROYALE,
			name:             "배틀로얄",
			queryKey:         "battle_royale",
			maxPlayers:       maxRoomPlayers,
			minHumanStart:    minPlayersToStart,
			lobbyWaitTicks:   lobbyWaitTicks,
			soloBotFillTicks: 300, // 1인 대기 15초 초과 시 AI 봇 충원 후 시작
			fillBotsOnStart:  true,
			instantBotStart:  false,
			maxRespawns:      maxRespawns,
			initBoundX:       mapLimitXF32,
			initBoundZ:       mapLimitZF32,
			phase1EndTick:    phase1EndTick,
			phase2EndTick:    phase2EndTick,
			durationTicks:    matchDurationTicks,
			coinMult:         1.0,
			trophyMult:       1.0,
			spawnBoss:        true,
			spawnBoxes:       true,
			spawnDrones:      true,
		}
	}
}

// [30단계] 쿼리 문자열(?mode=...)을 GameMode 열거형으로 안전하게 파싱합니다.
func parseGameModeParam(raw string) GameMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "bot_practice", "practice", "bot", "1":
		return GameMode_GAME_MODE_BOT_PRACTICE
	case "speed_duel", "duel", "1v1", "2":
		return GameMode_GAME_MODE_SPEED_DUEL
	default:
		return GameMode_GAME_MODE_BATTLE_ROYALE
	}
}

// 6인 스폰 포인트입니다. 직사각형 비율에 맞춘 6개 지점입니다. (x, z 순서)
var spawnPoints = [maxRoomPlayers][2]float32{
	{42, 0},
	{21, 19},
	{-21, 19},
	{-42, 0},
	{-21, -19},
	{21, -19},
}

// [30단계] 스피드 듀얼(1v1) 전용 근접 대칭 스폰 포인트입니다.
var speedDuelSpawnPoints = [2][2]float32{
	{-16, 0},
	{16, 0},
}

// 모드와 스폰 인덱스에 맞는 초기 좌표를 돌려주는 도우미입니다.
func spawnPointForMode(mode GameMode, idx int) [2]float32 {
	if mode == GameMode_GAME_MODE_SPEED_DUEL {
		if idx < 0 || idx >= len(speedDuelSpawnPoints) {
			idx = 0
		}
		return speedDuelSpawnPoints[idx]
	}
	if idx < 0 || idx >= len(spawnPoints) {
		idx = 0
	}
	return spawnPoints[idx]
}

// 에너지 캡슐 고정 위치 10곳입니다.
var boxSpots = [boxCount][2]float32{
	{-42, -20}, {42, -20}, {-42, 20}, {42, 20},
	{0, -21}, {0, 21},
	{-22, -11}, {22, -11}, {-22, 11}, {22, 11},
}

// 경비 드론 고정 위치 6곳입니다.
var droneSpots = [droneCount][2]float32{
	{16, 5}, {0, 10}, {-16, 5}, {-16, -5}, {0, -10}, {16, -5},
}

// ===================== 실제 접속자 IP 추출 =====================

// 이 IP 가 "우리가 믿는 프록시(Caddy)"의 주소인지 판단하는 함수입니다.
func isTrustedProxy(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() // 루프백, 사설망, 링크로컬이면 믿습니다.
}

// 요청을 보낸 "진짜 사용자"의 IP 를 알아내는 함수입니다.
func getClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr) // "주소:포트" 에서 주소 부분만 떼어 냅니다.
	if err != nil {                                 // 떼어 내지 못했다면
		host = r.RemoteAddr // 받은 값을 그대로 주소로 씁니다.
	}
	peer := net.ParseIP(host) // 서버에 직접 연결한 쪽의 주소를 IP 형태로 해석합니다.
	if peer == nil {          // 해석할 수 없다면
		return host // 받은 글자를 그대로 돌려줍니다.
	}
	if isTrustedProxy(peer) { // 직접 연결한 쪽이 우리 프록시일 때만 전달 헤더를 읽습니다.
		forwarded := r.Header.Get("X-Forwarded-For") // Caddy 가 붙여 준 "원래 접속자 IP 목록" 헤더입니다.
		if forwarded != "" {                         // 헤더 값이 있다면
			parts := strings.Split(forwarded, ",") // 쉼표로 나뉜 목록을 쪼갭니다.
			for i := len(parts) - 1; i >= 0; i-- { // 오른쪽(우리 프록시가 붙인 값)부터 훑습니다. (왼쪽은 위조 가능)
				candidate := net.ParseIP(strings.TrimSpace(parts[i])) // 공백을 지우고 IP 로 해석합니다.
				if candidate != nil {                                 // 올바른 IP 라면
					return candidate.String() // 진짜 접속자 IP 로 돌려줍니다.
				}
			}
		}
		realIP := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))) // 보조 헤더도 확인합니다.
		if realIP != nil {                                                  // 올바른 IP 라면
			return realIP.String() // 그 값을 돌려줍니다.
		}
	}
	return peer.String() // 헤더가 없거나 프록시가 아니라면 직접 연결한 주소를 돌려줍니다.
}

// ===================== 로그인 횟수 제한 (Rate Limiter) =====================

// IP 한 곳의 "요청 통장" 기록 양식입니다. (토큰 버킷 방식)
type ipBucket struct {
	tokens float64   // 지금 남아 있는 요청 가능 횟수입니다.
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
	return &rateLimiter{rate: rate, burst: burst, buckets: map[string]*ipBucket{}} // 값을 채워 빈 제한기를 만듭니다.
}

// IPv6 는 앞 64비트(/64)가 한 사용자의 영역이므로 그 단위로 묶어서 셉니다. IPv4 는 그대로 씁니다.
func limiterKey(ip string) string {
	parsed := net.ParseIP(ip)                 // 글자를 IP 로 해석합니다.
	if parsed == nil || parsed.To4() != nil { // 해석할 수 없거나 IPv4 라면
		return ip // 받은 값을 그대로 열쇠로 씁니다.
	}
	return parsed.Mask(net.CIDRMask(64, 128)).String() // IPv6 는 앞 64비트만 남깁니다.
}

// 이 IP 의 요청을 허용할지 판단하는 함수입니다. true 면 허용, false 면 차단(429)입니다.
func (l *rateLimiter) Allow(ip string) bool {
	key := limiterKey(ip)   // 통장을 찾을 열쇠를 정합니다.
	now := time.Now()       // 지금 시각입니다.
	l.mu.Lock()             // 통장 목록을 고치기 위해 열쇠를 잠급니다.
	defer l.mu.Unlock()     // 함수가 끝나면 자동으로 풉니다.
	b, ok := l.buckets[key] // 이 IP 의 통장을 찾습니다.
	if !ok {                // 처음 보는 IP 라면
		b = &ipBucket{tokens: l.burst, last: now} // 통장을 가득 채워서 새로 만듭니다.
		l.buckets[key] = b                        // 목록에 등록합니다.
	}
	elapsed := now.Sub(b.last).Seconds() // 마지막 계산 이후 흐른 시간(초)입니다.
	b.last = now                         // 계산 시각을 지금으로 갱신합니다.
	b.tokens += elapsed * l.rate         // 흐른 시간만큼 입금합니다.
	if b.tokens > l.burst {              // 잔액이 최대치를 넘었다면
		b.tokens = l.burst // 최대치까지만 인정합니다.
	}
	if b.tokens < 1 { // 잔액이 1회분 미만이라면
		return false // 차단합니다.
	}
	b.tokens--  // 요청 1회분을 출금합니다.
	return true // 허용합니다.
}

// 오래 요청이 없던 IP 기록을 주기적으로 지우는 청소 고루틴입니다.
func (l *rateLimiter) janitor() {
	ticker := time.NewTicker(limiterCleanInterval) // 청소 시간마다 울리는 알람을 만듭니다.
	defer ticker.Stop()                            // 함수가 끝나면 알람을 끕니다.
	for range ticker.C {                           // 영원히 반복합니다.
		cutoff := time.Now().Add(-limiterIdleTTL) // 이 시각보다 오래된 기록은 지웁니다.
		removed := 0                              // 지운 개수를 셉니다.
		l.mu.Lock()                               // 열쇠를 잠급니다.
		for key, b := range l.buckets {           // 모든 통장을 살펴봅니다.
			if b.last.Before(cutoff) { // 마지막 사용이 기준 시각보다 오래전이라면
				delete(l.buckets, key) // 통장을 지웁니다.
				removed++              // 지운 개수를 올립니다.
			}
		}
		l.mu.Unlock()    // 열쇠를 풉니다.
		if removed > 0 { // 지운 것이 있다면
			log.Printf("[보안] 오래된 로그인 제한 기록 %d 개를 정리했습니다.", removed) // 기록을 남깁니다.
		}
	}
}

// 서버 전체에서 하나만 쓰는 로그인 횟수 제한기입니다.
var loginLimiter = newRateLimiter(loginRatePerSec, loginBurst)

// [27단계] 로비 프로필·전적·리더보드 조회 횟수 제한기입니다.
var lobbyLimiter = newRateLimiter(lobbyRatePerSec, lobbyBurst)

// ===================== 저장소(PostgreSQL, Redis) =====================

// 서버 전체에서 공유하는 저장소 연결입니다. (서버 시작 때 initStorage 가 채웁니다)
var (
	db  *sql.DB       // PostgreSQL 연결 통로입니다.
	rdb *redis.Client // Redis 연결 통로입니다.
)

// 환경변수 값을 읽고, 비어 있으면 기본값을 돌려주는 도우미 함수입니다. (비밀이 아닌 설정에만 사용합니다)
func getEnv(name, fallback string) string {
	value := os.Getenv(name) // 환경변수 값을 읽습니다.
	if value == "" {         // 비어 있다면
		return fallback // 기본값을 돌려줍니다.
	}
	return value // 설정된 값을 돌려줍니다.
}

// [보안] 반드시 있어야 하는 환경변수를 읽는 함수입니다. 비어 있으면 안내 문구를 남기고 서버를 즉시 중단합니다. (Fail-Fast)
func mustGetEnv(name, hint string) string {
	value := strings.TrimSpace(os.Getenv(name)) // 환경변수 값을 읽고 앞뒤 공백을 지웁니다.
	if value == "" {                            // 비어 있다면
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
	databaseURL := mustGetEnv("DATABASE_URL", "예: postgres://사용자:비밀번호@postgres:5432/DB이름?sslmode=disable (docker-compose.yml 과 .env 를 확인하세요)") // 필수 설정을 검사합니다.
	redisPassword := mustGetEnv("REDIS_PASSWORD", ".env 파일에 REDIS_PASSWORD 를 적었는지, compose 가 gameserver 에 전달하는지 확인하세요")                        // 필수 설정을 검사합니다.
	redisAddr := getEnv("REDIS_ADDR", defaultRedisAddr)                                                                                        // Redis 주소는 기본값을 허용합니다.

	var err error                               // 오류를 담을 변수입니다.
	db, err = sql.Open("postgres", databaseURL) // 연결 통로를 만듭니다. (아직 실제로 접속하지 않습니다)
	if err != nil {                             // 실패했다면
		log.Fatal("PostgreSQL 설정 오류: ", err) // 이유를 기록하고 종료합니다.
	}
	db.SetMaxOpenConns(20)                  // 동시에 열어 둘 수 있는 DB 연결의 최대 개수입니다.
	db.SetMaxIdleConns(5)                   // 놀고 있어도 유지해 둘 연결 개수입니다.
	db.SetConnMaxLifetime(30 * time.Minute) // 연결 하나를 최대 30분까지만 쓰고 새로 만듭니다.

	deadline := time.Now().Add(startupWait) // "여기까지만 기다린다"는 마감 시각입니다.
	for {                                   // 마감 전까지 반복해서 접속을 시도합니다.
		ctx, cancel := context.WithTimeout(context.Background(), dbTimeout) // 이번 시도의 제한시간을 정합니다.
		err = db.PingContext(ctx)                                           // "접속 가능한가요?" 하고 두드려 봅니다.
		cancel()                                                            // 제한시간 장치를 정리합니다.
		if err == nil {                                                     // 접속에 성공했다면
			break // 반복을 끝냅니다.
		}
		if time.Now().After(deadline) { // 마감 시각이 지났다면
			log.Fatal("PostgreSQL 에 연결할 수 없습니다. DB 컨테이너 상태와 DATABASE_URL 을 확인하세요: ", err) // 안내하고 종료합니다.
		}
		log.Println("PostgreSQL 준비를 기다리는 중...") // 기다린다고 알립니다.
		time.Sleep(startupRetry)                // 잠시 쉬었다가 다시 시도합니다.
	}
	log.Println("PostgreSQL 연결 성공") // 성공을 알립니다.

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // 테이블 생성 및 마이그레이션에 줄 제한시간입니다.
	defer cancel()                                                           // 함수가 끝나면 정리합니다.
	if err = migratePlayersSchema(ctx, db); err != nil {
		log.Fatal("players 테이블 준비/마이그레이션 실패: ", err) // 이유를 기록하고 종료합니다.
	}
	log.Println("players 테이블 및 경제 스키마 준비 완료") // 성공을 알립니다.

	rdb = redis.NewClient(&redis.Options{Addr: redisAddr, Password: redisPassword}) // Redis 연결 통로를 만듭니다.
	deadline = time.Now().Add(startupWait)                                          // Redis 용 마감 시각을 새로 정합니다.
	for {                                                                           // 마감 전까지 반복해서 접속을 시도합니다.
		pingCtx, pingCancel := context.WithTimeout(context.Background(), dbTimeout) // 이번 시도의 제한시간입니다.
		err = rdb.Ping(pingCtx).Err()                                               // 두드려 봅니다.
		pingCancel()                                                                // 정리합니다.
		if err == nil {                                                             // 성공했다면
			break // 반복을 끝냅니다.
		}
		if time.Now().After(deadline) { // 마감이 지났다면
			log.Fatal("Redis 에 연결할 수 없습니다. Redis 컨테이너 상태와 REDIS_ADDR, REDIS_PASSWORD 를 확인하세요: ", err) // 안내하고 종료합니다.
		}
		log.Println("Redis 준비를 기다리는 중...") // 기다린다고 알립니다.
		time.Sleep(startupRetry)           // 잠시 쉽니다.
	}
	log.Println("Redis 연결 성공") // 성공을 알립니다.
}

// [24단계] PostgreSQL players 테이블에서 읽어 오는 유저 경제·커스터마이징 프로필입니다.
type PlayerProfile struct {
	ID                int64
	Nickname          string
	Coins             int64
	Gems              int64
	Trophies          int64
	UnlockedItems     []string
	EquippedCharacter string
	EquippedSkin      string
}

// PlayerProfile 을 Protobuf UserProfile 메시지로 변환합니다.
func (p *PlayerProfile) toProto() *UserProfile {
	if p == nil {
		return nil
	}
	unlockedCopy := make([]string, len(p.UnlockedItems))
	copy(unlockedCopy, p.UnlockedItems)
	return &UserProfile{
		Coins:             p.Coins,
		Gems:              p.Gems,
		Trophies:          p.Trophies,
		UnlockedItems:     unlockedCopy,
		EquippedCharacter: p.EquippedCharacter,
		EquippedSkin:      p.EquippedSkin,
	}
}

// [24단계] 신규 DB 테이블 생성과 기존 DB 멱등 컬럼 추가(ALTER TABLE IF NOT EXISTS)를 함께 수행합니다.
func migratePlayersSchema(ctx context.Context, database *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS players (
			id                 BIGSERIAL    PRIMARY KEY,
			device_id          VARCHAR(128) NOT NULL UNIQUE,
			nickname           VARCHAR(32)  NOT NULL DEFAULT '',
			created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			last_login_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			coins              BIGINT       NOT NULL DEFAULT 0 CHECK (coins >= 0),
			gems               BIGINT       NOT NULL DEFAULT 0 CHECK (gems >= 0),
			trophies           BIGINT       NOT NULL DEFAULT 0 CHECK (trophies >= 0),
			unlocked_items     JSONB        NOT NULL DEFAULT '` + defaultUnlockedJSON + `'::jsonb,
			equipped_character VARCHAR(64)  NOT NULL DEFAULT '` + defaultCharacterID + `',
			equipped_skin      VARCHAR(64)  NOT NULL DEFAULT '` + defaultSkinID + `'
		)`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS nickname VARCHAR(32) NOT NULL DEFAULT ''`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS coins BIGINT NOT NULL DEFAULT 0 CHECK (coins >= 0)`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS gems BIGINT NOT NULL DEFAULT 0 CHECK (gems >= 0)`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS trophies BIGINT NOT NULL DEFAULT 0 CHECK (trophies >= 0)`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS unlocked_items JSONB NOT NULL DEFAULT '` + defaultUnlockedJSON + `'::jsonb`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS equipped_character VARCHAR(64) NOT NULL DEFAULT '` + defaultCharacterID + `'`,
		`ALTER TABLE players ADD COLUMN IF NOT EXISTS equipped_skin VARCHAR(64) NOT NULL DEFAULT '` + defaultSkinID + `'`,
		`UPDATE players SET unlocked_items = '` + defaultUnlockedJSON + `'::jsonb
		 WHERE unlocked_items IS NULL OR jsonb_typeof(unlocked_items) <> 'array' OR jsonb_array_length(unlocked_items) = 0`,
		`UPDATE players SET equipped_character = '` + defaultCharacterID + `' WHERE equipped_character = ''`,
		`UPDATE players SET equipped_skin = '` + defaultSkinID + `' WHERE equipped_skin = ''`,
		// [25단계] 매치 보상 중복 정산 방지(멱등성) 및 감사 기록용 테이블입니다. (match_id, player_id) 복합 PK 로 2중 지급을 원천 차단합니다.
		`CREATE TABLE IF NOT EXISTS match_rewards (
			match_id        VARCHAR(64) NOT NULL,
			player_id       BIGINT      NOT NULL REFERENCES players(id) ON DELETE CASCADE,
			rank            INT         NOT NULL,
			kills           INT         NOT NULL DEFAULT 0,
			survive_seconds REAL        NOT NULL DEFAULT 0,
			coins_delta     BIGINT      NOT NULL DEFAULT 0,
			trophies_delta  BIGINT      NOT NULL DEFAULT 0,
			settled_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (match_id, player_id)
		)`,
		// [27단계] 본인 최근 10경기 조회 및 트로피 리더보드 정렬 성능 최적화 인덱스입니다.
		`CREATE INDEX IF NOT EXISTS idx_match_rewards_player_recent ON match_rewards (player_id, settled_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_players_trophies_desc ON players (trophies DESC, id ASC)`,
		// [29단계] 상점 아이템 구매 감사 로그 테이블입니다.
		`CREATE TABLE IF NOT EXISTS purchase_history (
			id           BIGSERIAL   PRIMARY KEY,
			player_id    BIGINT      NOT NULL REFERENCES players(id) ON DELETE CASCADE,
			item_id      VARCHAR(64) NOT NULL,
			currency     VARCHAR(16) NOT NULL,
			price        BIGINT      NOT NULL CHECK (price >= 0),
			purchased_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_purchase_history_player_recent ON purchase_history (player_id, purchased_at DESC)`,
	}
	for _, stmt := range statements {
		if _, err := database.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// JSONB 바이트 배열을 해금 아이템 ID 슬라이스로 파싱하고 기본 아이템을 보장합니다.
func parseUnlockedItems(raw []byte) []string {
	var parsed []string
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			log.Printf("[DB] unlocked_items JSON 파싱 경고(기본값으로 복구): %v", err)
			parsed = nil
		}
	}
	return normalizeUnlockedItems(parsed)
}

// 공백/중복 항목을 제거하고 기본 캐릭터·스킨이 항상 포함되도록 정규화합니다.
func normalizeUnlockedItems(items []string) []string {
	seen := make(map[string]struct{}, len(items)+2)
	out := make([]string, 0, len(items)+2)

	addIfValid := func(raw string) {
		id := strings.TrimSpace(raw)
		if id == "" {
			return
		}
		if _, exists := seen[id]; exists {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}

	for _, item := range items {
		addIfValid(item)
	}
	// 기본 무료 지급 캐릭터(2종)와 스킨(2종)은 어떤 경우에도 보유 목록에 존재하도록 보장합니다.
	addIfValid(defaultCharacterID)
	addIfValid(starterCharacterID2)
	addIfValid(defaultSkinID)
	addIfValid(starterSkinID2)
	return out
}

// [28단계] 유효한 캐릭터 ID 인지 서버 화이트리스트로 확인합니다.
func isValidCharacterID(id string) bool {
	_, ok := validCharacterIDs[id]
	return ok
}

// [28단계] 유효한 스킨 ID 인지 서버 화이트리스트로 확인합니다.
func isValidSkinID(id string) bool {
	_, ok := validSkinIDs[id]
	return ok
}

// [28단계] 보유 목록(unlocked)에 특정 아이템 ID 가 포함되어 있는지 확인합니다.
func hasUnlockedItem(unlocked []string, itemID string) bool {
	for _, u := range unlocked {
		if u == itemID {
			return true
		}
	}
	return false
}

// [28단계] 장착 변경 요청을 순수 로직으로 검증하고 최종 적용할 (characterID, skinID) 를 결정합니다.
// 비어 있는 필드는 현재 장착 값을 유지합니다. 화이트리스트 위반 또는 미해금 아이템이면 사유 문구와 함께 오류를 반환합니다.
func validateEquipRequest(current *PlayerProfile, rawCharID, rawSkinID string) (nextChar string, nextSkin string, rejectMsg string) {
	if current == nil {
		return "", "", "프로필 정보를 찾을 수 없습니다"
	}
	nextChar = current.EquippedCharacter
	if nextChar == "" {
		nextChar = defaultCharacterID
	}
	nextSkin = current.EquippedSkin
	if nextSkin == "" {
		nextSkin = defaultSkinID
	}

	reqChar := strings.TrimSpace(rawCharID)
	reqSkin := strings.TrimSpace(rawSkinID)
	if reqChar == "" && reqSkin == "" {
		return "", "", "변경할 캐릭터 또는 스킨 ID 를 지정해 주세요"
	}

	if reqChar != "" {
		if !isValidCharacterID(reqChar) {
			return "", "", "존재하지 않는 캐릭터입니다"
		}
		if !hasUnlockedItem(current.UnlockedItems, reqChar) {
			return "", "", "아직 해금되지 않은 캐릭터입니다. 상점에서 먼저 해금해 주세요"
		}
		nextChar = reqChar
	}

	if reqSkin != "" {
		if !isValidSkinID(reqSkin) {
			return "", "", "존재하지 않는 스킨입니다"
		}
		if !hasUnlockedItem(current.UnlockedItems, reqSkin) {
			return "", "", "아직 해금되지 않은 스킨입니다. 상점에서 먼저 해금해 주세요"
		}
		nextSkin = reqSkin
	}

	return nextChar, nextSkin, ""
}

// [28단계] PostgreSQL 트랜잭션(FOR UPDATE)으로 보유 여부를 검증한 뒤 장착 캐릭터·스킨을 원자적으로 갱신합니다.
func equipPlayerItem(ctx context.Context, database *sql.DB, playerID int64, rawCharID, rawSkinID string) (profile *PlayerProfile, rejectMsg string, err error) {
	if database == nil || playerID <= 0 {
		return nil, "", errors.New("유효하지 않은 장착 요청입니다")
	}

	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	current := &PlayerProfile{}
	var unlockedRaw []byte
	err = tx.QueryRowContext(ctx,
		`SELECT id, nickname, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin
		 FROM players WHERE id = $1 FOR UPDATE`,
		playerID,
	).Scan(
		&current.ID,
		&current.Nickname,
		&current.Coins,
		&current.Gems,
		&current.Trophies,
		&unlockedRaw,
		&current.EquippedCharacter,
		&current.EquippedSkin,
	)
	if err != nil {
		return nil, "", err
	}
	current.UnlockedItems = parseUnlockedItems(unlockedRaw)
	normalizePlayerProfile(current)

	nextChar, nextSkin, reject := validateEquipRequest(current, rawCharID, rawSkinID)
	if reject != "" {
		_ = tx.Rollback()
		tx = nil
		return current, reject, nil
	}

	updated := &PlayerProfile{}
	var updatedUnlockedRaw []byte
	err = tx.QueryRowContext(ctx,
		`UPDATE players
		 SET equipped_character = $2,
		     equipped_skin = $3
		 WHERE id = $1
		 RETURNING id, nickname, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin`,
		playerID, nextChar, nextSkin,
	).Scan(
		&updated.ID,
		&updated.Nickname,
		&updated.Coins,
		&updated.Gems,
		&updated.Trophies,
		&updatedUnlockedRaw,
		&updated.EquippedCharacter,
		&updated.EquippedSkin,
	)
	if err != nil {
		return nil, "", err
	}
	if err = tx.Commit(); err != nil {
		return nil, "", err
	}
	tx = nil

	updated.UnlockedItems = parseUnlockedItems(updatedUnlockedRaw)
	normalizePlayerProfile(updated)
	// Redis 트로피 리더보드 점수도 함께 최신화해 둡니다. (리더보드 조회 시 최신 equipped_character 는 DB 에서 함께 읽어 옵니다)
	syncPlayerLeaderboardScore(ctx, updated.ID, updated.Trophies)
	return updated, "", nil
}

// [29단계] 서버 권위 가격표에서 판매 상품을 조회합니다.
func lookupShopItem(rawItemID string) (shopItemDef, bool) {
	id := strings.TrimSpace(rawItemID)
	item, ok := shopCatalog[id]
	return item, ok
}

// [29단계] 상점 구매 요청을 순수 로직으로 검증하고 차감할 (coinCost, gemCost) 와 새 unlocked_items 목록을 계산합니다.
func validatePurchaseRequest(current *PlayerProfile, rawItemID string) (item shopItemDef, coinCost int64, gemCost int64, nextUnlocked []string, alreadyOwned bool, rejectMsg string) {
	if current == nil {
		return shopItemDef{}, 0, 0, nil, false, "프로필 정보를 찾을 수 없습니다"
	}

	id := strings.TrimSpace(rawItemID)
	if id == "" {
		return shopItemDef{}, 0, 0, nil, false, "구매할 상품 ID 를 지정해 주세요"
	}

	// 기본 무료 지급 아이템인지 먼저 확인합니다.
	if hasUnlockedItem(current.UnlockedItems, id) {
		found, ok := lookupShopItem(id)
		if !ok && !isValidCharacterID(id) && !isValidSkinID(id) {
			return shopItemDef{}, 0, 0, nil, false, "존재하지 않는 상품입니다"
		}
		return found, 0, 0, nil, true, "이미 보유 중인 아이템입니다"
	}

	def, ok := lookupShopItem(id)
	if !ok {
		return shopItemDef{}, 0, 0, nil, false, "상점에서 판매하지 않는 상품입니다"
	}

	switch def.Currency {
	case shopCurrencyCoins:
		if current.Coins < def.Price {
			return def, 0, 0, nil, false, "코인이 부족합니다 (필요: " + strconv.FormatInt(def.Price, 10) + ", 보유: " + strconv.FormatInt(current.Coins, 10) + ")"
		}
		coinCost = def.Price
	case shopCurrencyGems:
		if current.Gems < def.Price {
			return def, 0, 0, nil, false, "보석이 부족합니다 (필요: " + strconv.FormatInt(def.Price, 10) + ", 보유: " + strconv.FormatInt(current.Gems, 10) + ")"
		}
		gemCost = def.Price
	default:
		return def, 0, 0, nil, false, "지원하지 않는 결제 재화입니다"
	}

	combined := make([]string, 0, len(current.UnlockedItems)+1)
	combined = append(combined, current.UnlockedItems...)
	combined = append(combined, def.ItemID)
	nextUnlocked = normalizeUnlockedItems(combined)
	return def, coinCost, gemCost, nextUnlocked, false, ""
}

// [29단계] PostgreSQL 트랜잭션(SELECT ... FOR UPDATE) 내에서 중복 보유·잔액을 검증하고
// 재화 차감 + unlocked_items 영구 추가 + purchase_history 감사 기록을 원자적으로 수행합니다.
func purchasePlayerItem(ctx context.Context, database *sql.DB, playerID int64, rawItemID string) (profile *PlayerProfile, purchased shopItemDef, alreadyOwned bool, rejectMsg string, err error) {
	if database == nil || playerID <= 0 {
		return nil, shopItemDef{}, false, "", errors.New("유효하지 않은 구매 요청입니다")
	}

	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, shopItemDef{}, false, "", err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	// 1) 플레이어 행을 배타적 잠금(FOR UPDATE)으로 읽어 동시 연타/레이스 컨디션 중복 구매를 원천 차단합니다.
	current := &PlayerProfile{}
	var unlockedRaw []byte
	err = tx.QueryRowContext(ctx,
		`SELECT id, nickname, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin
		 FROM players WHERE id = $1 FOR UPDATE`,
		playerID,
	).Scan(
		&current.ID,
		&current.Nickname,
		&current.Coins,
		&current.Gems,
		&current.Trophies,
		&unlockedRaw,
		&current.EquippedCharacter,
		&current.EquippedSkin,
	)
	if err != nil {
		return nil, shopItemDef{}, false, "", err
	}
	current.UnlockedItems = parseUnlockedItems(unlockedRaw)
	normalizePlayerProfile(current)

	// 2) 서버 권위 가격표 · 중복 보유 · 잔액 부족 검증
	itemDef, coinCost, gemCost, nextUnlocked, owned, reject := validatePurchaseRequest(current, rawItemID)
	if reject != "" {
		_ = tx.Rollback()
		tx = nil
		return current, itemDef, owned, reject, nil
	}

	unlockedJSON, err := json.Marshal(nextUnlocked)
	if err != nil {
		return nil, itemDef, false, "", err
	}

	// 3) DB 레벨 잔액 가드(WHERE coins >= $2 AND gems >= $3)와 함께 재화 차감 및 해금 목록을 원자적으로 갱신합니다.
	updated := &PlayerProfile{}
	var updatedUnlockedRaw []byte
	err = tx.QueryRowContext(ctx,
		`UPDATE players
		 SET coins = coins - $2,
		     gems = gems - $3,
		     unlocked_items = $4::jsonb
		 WHERE id = $1 AND coins >= $2 AND gems >= $3
		 RETURNING id, nickname, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin`,
		playerID, coinCost, gemCost, string(unlockedJSON),
	).Scan(
		&updated.ID,
		&updated.Nickname,
		&updated.Coins,
		&updated.Gems,
		&updated.Trophies,
		&updatedUnlockedRaw,
		&updated.EquippedCharacter,
		&updated.EquippedSkin,
	)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		tx = nil
		return current, itemDef, false, "재화가 부족합니다", nil
	}
	if err != nil {
		return nil, itemDef, false, "", err
	}

	// 4) 구매 감사 로그(purchase_history) 적재
	if _, err = tx.ExecContext(ctx,
		`INSERT INTO purchase_history (player_id, item_id, currency, price) VALUES ($1, $2, $3, $4)`,
		playerID, itemDef.ItemID, itemDef.Currency, itemDef.Price,
	); err != nil {
		return nil, itemDef, false, "", err
	}

	if err = tx.Commit(); err != nil {
		return nil, itemDef, false, "", err
	}
	tx = nil

	updated.UnlockedItems = parseUnlockedItems(updatedUnlockedRaw)
	normalizePlayerProfile(updated)
	return updated, itemDef, false, "", nil
}

// DB 에서 읽은 프로필의 음수/빈 문자열/기본 아이템 누락을 안전하게 보정합니다.
func normalizePlayerProfile(p *PlayerProfile) {
	if p == nil {
		return
	}
	if p.Coins < 0 {
		p.Coins = 0
	}
	if p.Gems < 0 {
		p.Gems = 0
	}
	if p.Trophies < 0 {
		p.Trophies = 0
	}
	p.UnlockedItems = normalizeUnlockedItems(p.UnlockedItems)
	p.EquippedCharacter = strings.TrimSpace(p.EquippedCharacter)
	if p.EquippedCharacter == "" {
		p.EquippedCharacter = defaultCharacterID
	}
	p.EquippedSkin = strings.TrimSpace(p.EquippedSkin)
	if p.EquippedSkin == "" {
		p.EquippedSkin = defaultSkinID
	}
}

// [27단계] 닉네임 앞뒤 공백·제어문자를 제거하고 UTF-8 글자(룬) 기준으로 최대 32자까지만 안전하게 잘라냅니다.
func sanitizeNickname(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(trimmed))
	count := 0
	for _, r := range trimmed {
		if r < 32 || r == 127 {
			continue
		}
		if count >= maxNicknameLength {
			break
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimSpace(b.String())
}

// [27단계] 닉네임이 비어 있는 기존 레코드를 위해 "STAR #<ID>" 폴백 표시 이름을 반환합니다.
func displayNickname(playerID int64, raw string) string {
	clean := sanitizeNickname(raw)
	if clean != "" {
		return clean
	}
	return "STAR #" + strconv.FormatInt(playerID, 10)
}

// [27단계] 요청 조회 개수를 [1, maxVal] 범위로 안전하게 보정합니다. (0 이하면 defaultVal 적용)
func clampQueryLimit(requested int32, defaultVal, maxVal int) int {
	if requested <= 0 {
		return defaultVal
	}
	if int(requested) > maxVal {
		return maxVal
	}
	return int(requested)
}

// 기기 ID 로 유저를 찾고, 없으면 새로 가입시켜서 플레이어 번호와 경제·장착 프로필을 돌려주는 함수입니다.
func getOrCreatePlayer(ctx context.Context, deviceID string, rawNickname string) (*PlayerProfile, error) {
	profile := &PlayerProfile{}
	cleanNick := sanitizeNickname(rawNickname)
	var unlockedRaw []byte
	// INSERT 를 시도하되, 이미 있으면 마지막 로그인 시각(및 전달된 닉네임)을 갱신하고 단일 쿼리로 전체 프로필을 돌려받습니다.
	err := db.QueryRowContext(ctx,
		`INSERT INTO players (device_id, nickname) VALUES ($1, $2)
		 ON CONFLICT (device_id) DO UPDATE
		 SET last_login_at = NOW(),
		     nickname = CASE WHEN $2 <> '' THEN $2 ELSE players.nickname END
		 RETURNING id, nickname, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin`,
		deviceID, cleanNick, // SQL 주입 공격을 막기 위해 바인드 파라미터만 사용합니다.
	).Scan(
		&profile.ID,
		&profile.Nickname,
		&profile.Coins,
		&profile.Gems,
		&profile.Trophies,
		&unlockedRaw,
		&profile.EquippedCharacter,
		&profile.EquippedSkin,
	)
	if err != nil {
		return nil, err
	}
	profile.UnlockedItems = parseUnlockedItems(unlockedRaw)
	normalizePlayerProfile(profile)
	syncPlayerLeaderboardScore(ctx, profile.ID, profile.Trophies)
	return profile, nil
}

// [25단계] 매치 고유 ID 를 생성합니다. (형식: m_<방번호>_<밀리초>_<랜덤8자리>)
func generateMatchID(roomID int) string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "m_" + strconv.Itoa(roomID) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return "m_" + strconv.Itoa(roomID) + "_" + strconv.FormatInt(time.Now().UnixMilli(), 10) + "_" + hex.EncodeToString(buf)
}

// [25단계] 순위·참가 인원·킬·생존 시간을 기준으로 서버 권위 코인과 트로피 변동량을 산정합니다.
func calculateMatchReward(rank int32, totalPlayers int, kills int32, surviveTime float32) (int64, int64) {
	if rank < 1 {
		rank = 1
	}
	if totalPlayers < int(rank) {
		totalPlayers = int(rank)
	}
	if kills < 0 {
		kills = 0
	}
	if surviveTime < 0 {
		surviveTime = 0
	}

	// 1) 코인 산정: 순위 기본 코인 + 킬 보너스(상한 적용) + 생존 시간 보너스(30초당 +5)
	rankIdx := int(rank) - 1
	if rankIdx >= len(rankBaseCoins) {
		rankIdx = len(rankBaseCoins) - 1
	}
	clampedKills := kills
	if clampedKills > maxRewardKills {
		clampedKills = maxRewardKills
	}
	surviveSteps := int64(surviveTime / surviveBonusIntervalSec)
	if surviveSteps > maxSurviveBonusSteps {
		surviveSteps = maxSurviveBonusSteps
	}
	coinsDelta := rankBaseCoins[rankIdx] + int64(clampedKills)*killBonusCoins + surviveSteps*surviveBonusCoinsPerStep

	// 2) 트로피 산정: 참가 인원별 순위 기본 변동 + 킬 보너스(최대 +10)
	baseTrophy := baseRankTrophyDelta(rank, totalPlayers)
	killTrophy := int64(clampedKills) * killBonusTrophies
	if killTrophy > maxKillBonusTrophies {
		killTrophy = maxKillBonusTrophies
	}
	trophiesDelta := baseTrophy + killTrophy
	return coinsDelta, trophiesDelta
}

// [30단계] 게임 모드별 보상 배율과 AI 봇 제외 규칙을 적용한 최종 (코인, 트로피) 변동량을 산정합니다.
func calculateModeMatchReward(mode GameMode, playerID int64, rank int32, totalPlayers int, kills int32, surviveTime float32) (int64, int64) {
	if playerID <= 0 {
		return 0, 0
	}
	baseCoins, baseTrophies := calculateMatchReward(rank, totalPlayers, kills, surviveTime)
	spec := getGameModeSpec(mode)
	coins := int64(math.Round(float64(baseCoins) * spec.coinMult))
	trophies := int64(math.Round(float64(baseTrophies) * spec.trophyMult))
	if coins < 0 {
		coins = 0
	}
	return coins, trophies
}

// 참가 인원(2~6인)과 순위에 따른 기본 트로피 변동량을 반환합니다.
func baseRankTrophyDelta(rank int32, totalPlayers int) int64 {
	switch {
	case totalPlayers <= 1:
		return 10
	case totalPlayers == 2:
		if rank == 1 {
			return 30
		}
		return -10
	case totalPlayers == 3:
		switch rank {
		case 1:
			return 30
		case 2:
			return 8
		default:
			return -12
		}
	case totalPlayers == 4:
		switch rank {
		case 1:
			return 30
		case 2:
			return 14
		case 3:
			return -5
		default:
			return -14
		}
	case totalPlayers == 5:
		switch rank {
		case 1:
			return 30
		case 2:
			return 16
		case 3:
			return 5
		case 4:
			return -8
		default:
			return -15
		}
	default:
		switch rank {
		case 1:
			return 30
		case 2:
			return 18
		case 3:
			return 8
		case 4:
			return -5
		case 5:
			return -12
		default:
			return -18
		}
	}
}

// 트로피 증감 적용 시 0 미만 하락을 방지하고 실제 변동량을 계산하는 순수 도우미입니다.
func clampTrophyUpdate(currentTrophies int64, delta int64) (newTrophies int64, actualDelta int64) {
	if currentTrophies < 0 {
		currentTrophies = 0
	}
	next := currentTrophies + delta
	if next < 0 {
		next = 0
	}
	return next, next - currentTrophies
}

// [25단계] 단일 플레이어의 매치 보상을 PostgreSQL 트랜잭션으로 멱등 정산합니다.
// (match_id, player_id) 복합 PK 로 중복 정산을 DB 레벨에서 차단하고, GREATEST(0, ...) 로 트로피 음수 하락을 방지합니다.
func settlePlayerMatchReward(ctx context.Context, database *sql.DB, matchID string, entry *RankEntry) (profile *PlayerProfile, appliedCoins int64, appliedTrophies int64, alreadySettled bool, err error) {
	if database == nil || entry == nil || matchID == "" || entry.PlayerId <= 0 {
		return nil, 0, 0, false, errors.New("유효하지 않은 정산 입력입니다")
	}
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, 0, false, err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	// 1) 중복 정산 멱등 게이트: 이미 (match_id, player_id)가 기록되어 있다면 players 를 수정하지 않고 즉시 스킵합니다.
	var insertedMatchID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO match_rewards (match_id, player_id, rank, kills, survive_seconds, coins_delta, trophies_delta)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (match_id, player_id) DO NOTHING
		 RETURNING match_id`,
		matchID, entry.PlayerId, entry.Rank, entry.Kills, entry.SurviveTime, entry.CoinsDelta, entry.TrophiesDelta,
	).Scan(&insertedMatchID)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		tx = nil
		existing, loadErr := loadPlayerProfileByID(ctx, database, entry.PlayerId)
		return existing, 0, 0, true, loadErr
	}
	if err != nil {
		return nil, 0, 0, false, err
	}

	// 2) 현재 트로피를 행 잠금으로 읽은 뒤, 코인·트로피를 원자적으로 갱신합니다. (트로피 0 미만 하락 방지)
	var oldTrophies int64
	if err = tx.QueryRowContext(ctx, `SELECT trophies FROM players WHERE id = $1 FOR UPDATE`, entry.PlayerId).Scan(&oldTrophies); err != nil {
		return nil, 0, 0, false, err
	}

	coinsToAdd := entry.CoinsDelta
	if coinsToAdd < 0 {
		coinsToAdd = 0
	}
	profile = &PlayerProfile{}
	var unlockedRaw []byte
	err = tx.QueryRowContext(ctx,
		`UPDATE players
		 SET coins    = GREATEST(0, coins + $2),
		     trophies = GREATEST(0, trophies + $3)
		 WHERE id = $1
		 RETURNING id, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin`,
		entry.PlayerId, coinsToAdd, entry.TrophiesDelta,
	).Scan(
		&profile.ID,
		&profile.Coins,
		&profile.Gems,
		&profile.Trophies,
		&unlockedRaw,
		&profile.EquippedCharacter,
		&profile.EquippedSkin,
	)
	if err != nil {
		return nil, 0, 0, false, err
	}
	profile.UnlockedItems = parseUnlockedItems(unlockedRaw)
	normalizePlayerProfile(profile)

	_, actualTrophyDelta := clampTrophyUpdate(oldTrophies, entry.TrophiesDelta)
	if actualTrophyDelta != entry.TrophiesDelta {
		// 0 하한 클램핑으로 실제 변동량이 달라졌다면 감사 테이블에도 실제 적용값을 맞춰 기록합니다.
		if _, err = tx.ExecContext(ctx,
			`UPDATE match_rewards SET trophies_delta = $3 WHERE match_id = $1 AND player_id = $2`,
			matchID, entry.PlayerId, actualTrophyDelta,
		); err != nil {
			return nil, 0, 0, false, err
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, 0, 0, false, err
	}
	tx = nil
	return profile, coinsToAdd, actualTrophyDelta, false, nil
}

// 플레이어 ID 로 최신 경제·장착 프로필을 읽기 전용으로 조회합니다.
func loadPlayerProfileByID(ctx context.Context, database *sql.DB, playerID int64) (*PlayerProfile, error) {
	profile := &PlayerProfile{}
	var unlockedRaw []byte
	err := database.QueryRowContext(ctx,
		`SELECT id, nickname, coins, gems, trophies, unlocked_items, equipped_character, equipped_skin
		 FROM players WHERE id = $1`,
		playerID,
	).Scan(
		&profile.ID,
		&profile.Nickname,
		&profile.Coins,
		&profile.Gems,
		&profile.Trophies,
		&unlockedRaw,
		&profile.EquippedCharacter,
		&profile.EquippedSkin,
	)
	if err != nil {
		return nil, err
	}
	profile.UnlockedItems = parseUnlockedItems(unlockedRaw)
	normalizePlayerProfile(profile)
	return profile, nil
}

// [27단계] PostgreSQL match_rewards 테이블에서 플레이어의 최근 경기 기록을 최신순으로 조회합니다.
func loadRecentMatchHistory(ctx context.Context, database *sql.DB, playerID int64, limit int) ([]*MatchHistoryEntry, error) {
	if database == nil || playerID <= 0 {
		return nil, errors.New("유효하지 않은 전적 조회 입력입니다")
	}
	rows, err := database.QueryContext(ctx,
		`SELECT match_id, rank, kills, survive_seconds, coins_delta, trophies_delta,
		        EXTRACT(EPOCH FROM settled_at)::BIGINT
		 FROM match_rewards
		 WHERE player_id = $1
		 ORDER BY settled_at DESC
		 LIMIT $2`,
		playerID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]*MatchHistoryEntry, 0, limit)
	for rows.Next() {
		e := &MatchHistoryEntry{}
		if err := rows.Scan(
			&e.MatchId,
			&e.Rank,
			&e.Kills,
			&e.SurviveSeconds,
			&e.CoinsDelta,
			&e.TrophiesDelta,
			&e.SettledAtUnix,
		); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// [27단계] Redis ZSET 트로피 리더보드에 단일 플레이어의 최신 트로피 점수를 반영합니다. (장애 시 비치명적)
func syncPlayerLeaderboardScore(ctx context.Context, playerID int64, trophies int64) {
	if rdb == nil || playerID <= 0 {
		return
	}
	if trophies < 0 {
		trophies = 0
	}
	if err := rdb.ZAdd(ctx, leaderboardZSetKey, redis.Z{
		Score:  float64(trophies),
		Member: strconv.FormatInt(playerID, 10),
	}).Err(); err != nil {
		log.Printf("[Redis] 리더보드 점수 동기화 경고(player=%d): %v", playerID, err)
	}
}

// [27단계] Redis ZSET 이 비어 있거나 TTL 만료 상태이면 PostgreSQL 상위 100명으로 안전하게 워밍업합니다.
func ensureLeaderboardCache(ctx context.Context, database *sql.DB) error {
	if rdb == nil || database == nil {
		return errors.New("storage unavailable")
	}
	exists, err := rdb.Exists(ctx, leaderboardSyncKey).Result()
	if err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}

	rows, err := database.QueryContext(ctx,
		`SELECT id, trophies FROM players ORDER BY trophies DESC, id ASC LIMIT $1`,
		leaderboardSeedLimit,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	members := make([]redis.Z, 0, leaderboardSeedLimit)
	for rows.Next() {
		var id, trophies int64
		if err := rows.Scan(&id, &trophies); err != nil {
			return err
		}
		if trophies < 0 {
			trophies = 0
		}
		members = append(members, redis.Z{
			Score:  float64(trophies),
			Member: strconv.FormatInt(id, 10),
		})
	}
	if err := rows.Err(); err != nil {
		return err
	}

	pipe := rdb.TxPipeline()
	pipe.Del(ctx, leaderboardZSetKey)
	if len(members) > 0 {
		pipe.ZAdd(ctx, leaderboardZSetKey, members...)
		pipe.Expire(ctx, leaderboardZSetKey, leaderboardCacheTTL+time.Minute)
	}
	pipe.Set(ctx, leaderboardSyncKey, "1", leaderboardCacheTTL)
	_, err = pipe.Exec(ctx)
	return err
}

// [27단계] Redis ZSET 캐시 우선 조회 + PostgreSQL 자동 폴백으로 트로피 TOP N 리더보드와 내 글로벌 순위를 반환합니다.
func loadTrophyLeaderboard(ctx context.Context, database *sql.DB, myPlayerID int64, myTrophies int64, limit int) ([]*LeaderboardEntry, int32, error) {
	if database == nil {
		return nil, 0, errors.New("DB 연결이 없습니다")
	}
	if rdb != nil {
		if entries, myRank, err := loadTrophyLeaderboardFromRedis(ctx, database, myPlayerID, limit); err == nil {
			return entries, myRank, nil
		} else {
			log.Printf("[리더보드] Redis 조회 실패로 PostgreSQL 폴백을 사용합니다: %v", err)
		}
	}
	return loadTrophyLeaderboardFromDB(ctx, database, myPlayerID, myTrophies, limit)
}

func loadTrophyLeaderboardFromRedis(ctx context.Context, database *sql.DB, myPlayerID int64, limit int) ([]*LeaderboardEntry, int32, error) {
	if err := ensureLeaderboardCache(ctx, database); err != nil {
		return nil, 0, err
	}
	zs, err := rdb.ZRevRangeWithScores(ctx, leaderboardZSetKey, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, 0, err
	}

	var myRank int32
	if myPlayerID > 0 {
		r, rankErr := rdb.ZRevRank(ctx, leaderboardZSetKey, strconv.FormatInt(myPlayerID, 10)).Result()
		if rankErr == nil {
			myRank = int32(r + 1)
		}
	}

	if len(zs) == 0 {
		return []*LeaderboardEntry{}, myRank, nil
	}

	ids := make([]int64, 0, len(zs))
	scoreMap := make(map[int64]int64, len(zs))
	for _, z := range zs {
		memberStr, ok := z.Member.(string)
		if !ok {
			continue
		}
		id, parseErr := strconv.ParseInt(memberStr, 10, 64)
		if parseErr != nil || id <= 0 {
			continue
		}
		ids = append(ids, id)
		scoreMap[id] = int64(math.Round(z.Score))
	}
	if len(ids) == 0 {
		return []*LeaderboardEntry{}, myRank, nil
	}

	metaMap, err := loadLeaderboardPlayerMeta(ctx, database, ids)
	if err != nil {
		return nil, 0, err
	}

	entries := make([]*LeaderboardEntry, 0, len(ids))
	for _, id := range ids {
		meta, ok := metaMap[id]
		if !ok {
			continue
		}
		trophies := scoreMap[id]
		if meta.trophies > trophies {
			trophies = meta.trophies
		}
		entries = append(entries, &LeaderboardEntry{
			PlayerId:          id,
			Nickname:          displayNickname(id, meta.nickname),
			Trophies:          trophies,
			EquippedCharacter: meta.equippedCharacter,
		})
	}
	// 동점자 순서를 트로피 내림차순 → ID 오름차순으로 일관 정렬하고 최종 순위를 부여합니다.
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Trophies != entries[j].Trophies {
			return entries[i].Trophies > entries[j].Trophies
		}
		return entries[i].PlayerId < entries[j].PlayerId
	})
	for i, e := range entries {
		e.Rank = int32(i + 1)
		if e.PlayerId == myPlayerID && myRank == 0 {
			myRank = e.Rank
		}
	}
	return entries, myRank, nil
}

type leaderboardPlayerMeta struct {
	nickname          string
	trophies          int64
	equippedCharacter string
}

func loadLeaderboardPlayerMeta(ctx context.Context, database *sql.DB, ids []int64) (map[int64]leaderboardPlayerMeta, error) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args[i] = id
	}
	query := `SELECT id, nickname, trophies, equipped_character FROM players WHERE id IN (` + strings.Join(placeholders, ",") + `)`
	rows, err := database.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int64]leaderboardPlayerMeta, len(ids))
	for rows.Next() {
		var id, trophies int64
		var nick, eqChar string
		if err := rows.Scan(&id, &nick, &trophies, &eqChar); err != nil {
			return nil, err
		}
		eqChar = strings.TrimSpace(eqChar)
		if eqChar == "" {
			eqChar = defaultCharacterID
		}
		out[id] = leaderboardPlayerMeta{
			nickname:          nick,
			trophies:          trophies,
			equippedCharacter: eqChar,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func loadTrophyLeaderboardFromDB(ctx context.Context, database *sql.DB, myPlayerID int64, myTrophies int64, limit int) ([]*LeaderboardEntry, int32, error) {
	rows, err := database.QueryContext(ctx,
		`SELECT id, nickname, trophies, equipped_character
		 FROM players
		 ORDER BY trophies DESC, id ASC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := make([]*LeaderboardEntry, 0, limit)
	var rank int32 = 1
	for rows.Next() {
		var id, trophies int64
		var nick, eqChar string
		if err := rows.Scan(&id, &nick, &trophies, &eqChar); err != nil {
			return nil, 0, err
		}
		eqChar = strings.TrimSpace(eqChar)
		if eqChar == "" {
			eqChar = defaultCharacterID
		}
		entries = append(entries, &LeaderboardEntry{
			Rank:              rank,
			PlayerId:          id,
			Nickname:          displayNickname(id, nick),
			Trophies:          trophies,
			EquippedCharacter: eqChar,
		})
		rank++
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var myRank int32
	if myPlayerID > 0 {
		var countAhead int64
		if err := database.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM players WHERE trophies > $1 OR (trophies = $1 AND id < $2)`,
			myTrophies, myPlayerID,
		).Scan(&countAhead); err == nil {
			myRank = int32(countAhead + 1)
		}
	}
	return entries, myRank, nil
}

// [25단계] 방 락 밖에서 매치 참가자 전체의 DB 보상을 비동기 정산하고, 접속 중인 클라이언트에게 최신 프로필을 개인 푸시합니다.
func settleMatchRewardsAsync(matchID string, rankings []*RankEntry, targets map[int64]*Client) {
	if db == nil || matchID == "" || len(rankings) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, entry := range rankings {
		if entry == nil || entry.PlayerId <= 0 {
			continue
		}
		profile, appliedCoins, appliedTrophies, alreadySettled, err := settlePlayerMatchReward(ctx, db, matchID, entry)
		if err != nil {
			log.Printf("[정산 오류] 매치=%s 플레이어=%d 정산 실패: %v", matchID, entry.PlayerId, err)
			continue
		}
		if alreadySettled {
			log.Printf("[정산 중복 차단] 매치=%s 플레이어=%d 이미 정산 완료되어 스킵합니다.", matchID, entry.PlayerId)
		} else if profile != nil {
			// [27단계] 매치 보상 확정 직후 Redis 트로피 리더보드 ZSET 에 최신 점수를 즉시 반영합니다.
			syncPlayerLeaderboardScore(ctx, profile.ID, profile.Trophies)
			log.Printf("[정산 완료] 매치=%s 플레이어=%d 순위=%d위 킬=%d 코인=+%d 트로피=%+d -> 누적(코인=%d, 트로피=%d)",
				matchID, entry.PlayerId, entry.Rank, entry.Kills, appliedCoins, appliedTrophies, profile.Coins, profile.Trophies)
		}

		client := targets[entry.PlayerId]
		if client == nil {
			continue
		}
		packet := marshalServerMessage(&ServerMessage{
			Payload: &ServerMessage_MatchReward{
				MatchReward: &MatchRewardResult{
					MatchId:        matchID,
					Rank:           entry.Rank,
					CoinsDelta:     appliedCoins,
					TrophiesDelta:  appliedTrophies,
					Profile:        profile.toProto(),
					AlreadySettled: alreadySettled,
				},
			},
		})
		if packet != nil {
			client.Enqueue(packet)
		}
	}
}

// 추측이 불가능한 무작위 세션 토큰(입장 팔찌)을 만드는 함수입니다.
func generateToken() (string, error) {
	buf := make([]byte, 16)                   // 16바이트(128비트)짜리 빈 상자를 준비합니다.
	if _, err := rand.Read(buf); err != nil { // 운영체제의 안전한 무작위 값으로 채웁니다.
		return "", err // 실패하면 오류를 돌려줍니다.
	}
	return hex.EncodeToString(buf), nil // 32글자 16진수 문자열로 바꿔 돌려줍니다.
}

// 새 토큰을 Redis 에 저장하고(만료시간 포함), 이 유저의 옛 토큰은 지우는 함수입니다.
func issueToken(ctx context.Context, playerID int64) (string, error) {
	token, err := generateToken() // 새 토큰을 만듭니다.
	if err != nil {               // 실패했다면
		return "", err // 오류를 돌려줍니다.
	}
	oldToken, err := rdb.Get(ctx, playerTokenKey(playerID)).Result() // 옛 토큰이 있는지 찾아봅니다.
	if err != nil && !errors.Is(err, redis.Nil) {                    // "없음"이 아닌 진짜 오류라면
		return "", err // 오류를 돌려줍니다.
	}
	pipe := rdb.TxPipeline() // 여러 명령을 한 묶음으로 보낼 준비를 합니다.
	if oldToken != "" {      // 옛 토큰이 있었다면
		pipe.Del(ctx, tokenKey(oldToken)) // 옛 팔찌를 즉시 무효로 만듭니다.
	}
	pipe.Set(ctx, tokenKey(token), playerID, tokenTTL)       // SET token:<토큰> <번호> EX <만료초> 와 같습니다.
	pipe.Set(ctx, playerTokenKey(playerID), token, tokenTTL) // 역방향 기록도 같은 만료시간으로 저장합니다.
	if _, err := pipe.Exec(ctx); err != nil {                // 묶음을 한 번에 실행합니다.
		return "", err // 실패하면 오류를 돌려줍니다.
	}
	return token, nil // 새 토큰을 돌려줍니다.
}

// [보안] 토큰이 Redis 에 있는지(= 만료되지 않았는지) 확인하고 주인의 플레이어 번호를 돌려주는 함수입니다.
func validateToken(ctx context.Context, token string) (int64, bool, error) {
	playerID, err := rdb.Get(ctx, tokenKey(token)).Int64() // Redis 에서 플레이어 번호를 읽어 옵니다.
	if errors.Is(err, redis.Nil) {                         // 키가 없다면
		return 0, false, nil // 무효입니다. (오류는 아닙니다)
	}
	if err != nil { // 그 밖의 오류라면
		return 0, false, err // 판단 불가이므로 오류를 돌려줍니다.
	}
	return playerID, true, nil // 유효합니다.
}

// ===================== 접속자(Client) =====================

// 웹소켓으로 연결된 접속자 한 명의 정보 양식입니다.
type Client struct {
	conn      *websocket.Conn // 이 접속자와 연결된 실시간 통로입니다.
	playerID  int64           // 토큰 검증으로 확인된 진짜 플레이어 번호입니다.
	send      chan []byte     // 이 접속자에게 보낼 패킷을 쌓아 두는 "우편함"입니다.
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
	select {
	case <-c.done: // 이미 종료된 접속자라면
		return // 보내지 않고 끝냅니다.
	default: // 아직 종료되지 않았다면 계속 진행합니다.
	}
	select {
	case c.send <- data: // 우편함에 자리가 있으면 넣습니다.
	default: // 우편함이 가득 찼다면
		log.Printf("플레이어 %d 의 대기열이 가득 차서 패킷 1개를 버립니다.", c.playerID) // 버렸다고 기록합니다.
	}
}

// 이 접속자를 완전히 종료하는 함수입니다. 여러 번 호출해도 한 번만 실행됩니다.
func (c *Client) Close() {
	c.closeOnce.Do(func() { // 딱 한 번만 실행합니다.
		close(c.done)  // 종료 신호를 보냅니다.
		if c.conn != nil {
			c.conn.Close() // 실제 연결을 닫습니다.
		}
	})
}

// 우편함에 쌓인 패킷을 실제로 배달하는 전용 고루틴입니다. 쓰기는 반드시 이 고루틴 한 곳에서만 합니다.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingInterval) // 15초마다 울리는 알람을 만듭니다.
	defer ticker.Stop()                    // 함수가 끝나면 알람을 끕니다.
	for {                                  // 끝날 때까지 계속 반복합니다.
		select {
		case data := <-c.send: // 배달할 패킷이 들어왔다면
			c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))                      // 배달 제한시간을 정합니다.
			if err := c.conn.WriteMessage(websocket.BinaryMessage, data); err != nil { // 패킷을 보냅니다.
				c.Close() // 보내지 못하면 연결이 죽은 것이므로 종료합니다.
				return    // 배달 고루틴을 끝냅니다.
			}
		case <-ticker.C: // 확인 신호를 보낼 시간이 되었다면
			c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))                   // 제한시간을 정합니다.
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil { // Ping 을 보냅니다.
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
	seq  uint32  // 이 입력의 순서 번호입니다.
	x, z float32 // 정규화가 끝난 입력 방향입니다. (길이 1 이하)
}

// 날아가고 있는 투사체 1개의 양식입니다.
type projectile struct {
	id         int64          // 투사체 고유 번호입니다.
	ownerID    int64          // 쏜 플레이어 또는 보스 번호입니다.
	hostile    bool           // 보스가 쏜 적대 투사체인지 나타냅니다. (true 면 플레이어만 맞힙니다)
	x, z       float32        // 현재 위치입니다.
	dx, dz     float32        // 날아가는 방향입니다. (길이 1)
	step       float32        // 한 틱에 이동하는 거리(m)입니다.
	maxRange   float32        // 최대 사거리(m)입니다.
	traveled   float32        // 지금까지 날아간 거리(m)입니다.
	radius     float32        // 충돌 반경(m)입니다.
	damage     float32        // 명중 시 피해량입니다.
	pierceLeft int            // 더 맞출 수 있는 대상 수입니다. -1 이면 무제한(C07 레벨 3)입니다.
	hit        map[int64]bool // 이미 맞힌 대상 번호 목록입니다. (같은 대상 중복 타격 방지)
}

// 몬스터(상자·드론·보스) 1개의 양식입니다.
type mob struct {
	id           int64          // 몬스터 고유 번호입니다.
	kind         int            // 종류입니다. (mobBox, mobDrone, mobBoss)
	x, z         float32        // 현재 위치입니다.
	homeX        float32        // 스폰(복귀) 위치의 좌우 값입니다.
	homeZ        float32        // 스폰(복귀) 위치의 앞뒤 값입니다.
	hp           float32        // 현재 체력입니다.
	maxHP        float32        // 최대 체력입니다.
	radius       float32        // 몸 반경(m)입니다.
	alive        bool           // 살아 있는지 나타냅니다.
	respawnAt    uint32         // 리스폰 예정 매치 틱입니다. (상자·드론만)
	fuseAt       uint32         // 드론 자폭 예정 틱입니다. 0 이면 타이머가 안 돌고 있습니다.
	nextAtk      uint32         // 보스가 다음에 강타할 수 있는 틱입니다.
	enraged      bool           // 보스 광폭화 여부입니다.
	bossState    int            // [19.1단계] 보스 행동 상태입니다. (0=일반, 1=돌진 전조, 2=돌진 중)
	stateUntil   uint32         // 현재 보스 상태가 끝나는 매치 틱입니다.
	dashDirX     float32        // 돌진 방향 좌우 성분입니다.
	dashDirZ     float32        // 돌진 방향 앞뒤 성분입니다.
	dashTargetX  float32        // 돌진 도착 예정 X 좌표입니다.
	dashTargetZ  float32        // 돌진 도착 예정 Z 좌표입니다.
	dashHit      map[int64]bool // 이번 돌진으로 이미 맞힌 플레이어 번호 목록입니다.
	nextSpread   uint32         // 보스 다음 부채꼴 탄막 가능 매치 틱입니다.
	nextDash     uint32         // 보스 다음 돌진 가능 매치 틱입니다.
	nextMeteor   uint32         // 보스 다음 유성 낙하 가능 매치 틱입니다.
	recoverUntil uint32         // 돌진 종료 후 경직이 끝나는 매치 틱입니다.
}

// 맵에 떨어져 있는 경험치 보석 1개의 양식입니다.
type gem struct {
	id   int64   // 보석 고유 번호입니다.
	x, z float32 // 보석 위치입니다.
	exp  int32   // 주울 때 얻는 경험치입니다.
}

// 예약된 유성 장판 1개의 양식입니다. (C10 / 보스 유성)
type meteor struct {
	x, z    float32 // 폭발 위치입니다.
	at      uint32  // [14.5단계] 폭발할 "방 전체 틱(r.tick)"입니다. 스냅샷의 server_tick 과 같은 기준입니다.
	ownerID int64   // 발동한 플레이어 또는 보스 번호입니다.
	damage  float32 // 폭발 피해입니다.
	radius  float32 // 폭발 반경(m)입니다.
	hostile bool    // 보스 유성인지 나타냅니다. (true 면 플레이어만 맞힙니다)
}

// 방 안에 있는 플레이어 한 명의 "칠판 기록" 양식입니다.
type Member struct {
	playerID   int64       // 이 사람의 플레이어 번호입니다.
	x, y, z    float32     // 현재 확정 위치입니다. (서버가 직접 계산합니다)
	client     *Client     // 현재 연결된 접속자입니다. 연결이 끊겨 재접속을 기다리는 중이면 nil 입니다.
	graceTimer *time.Timer // 재접속을 기다리는 동안 돌아가는 유예 타이머입니다.

	inputQueue   []queuedInput // 아직 처리하지 않은 이동 입력들의 줄입니다.
	receivedSeq  uint32        // 서버가 줄에 세워 준 마지막 입력 번호입니다.
	processedSeq uint32        // 서버가 실제로 처리한 마지막 입력 번호입니다.
	windowStart  time.Time     // [안티치트] 패킷 빈도를 세기 시작한 시각입니다.
	windowCount  int           // [안티치트] 현재 1초 구간의 패킷 수입니다.
	lastDropLog  time.Time     // 입력을 버렸다는 로그를 마지막으로 남긴 시각입니다.

	spawnIndex      int     // 배정받은 스폰 포인트 번호(0~5)입니다.
	hp              float32 // 현재 체력입니다.
	isDead          bool    // 사망(관전 또는 부활 대기) 상태인지 나타냅니다.
	eliminated      bool    // 영구 탈락했는지 나타냅니다.
	respawnsLeft    int     // 남은 부활 횟수입니다.
	respawnAtTick   uint32  // 부활 예정 틱입니다.
	eliminatedAt    float32 // 영구 탈락한 매치 시각(초)입니다.
	kills           int32   // 쓰러뜨린 적의 수입니다.
	attackReadyTick uint32  // 이 틱 이후부터 다시 공격할 수 있습니다.

	level          int32            // 현재 레벨입니다.
	exp            int32            // 현재 레벨에서 모은 경험치입니다.
	nextExp        int32            // 다음 레벨까지 필요한 경험치입니다.
	cards          [numCards]int    // 카드별 현재 레벨입니다. (0 = 없음, 최대 3)
	pending        []int            // 제시했지만 아직 고르지 않은 카드 후보의 내부 번호들입니다. (비어 있으면 대기 없음)
	pendingUntil   uint32           // 이 틱까지 안 고르면 0번 카드가 자동 선택됩니다.
	levelUpQueue   int              // 선택 중에 쌓인 추가 레벨업 횟수입니다.
	buffUntilTick  uint32           // C06 버프가 끝나는 틱입니다.
	nextZapTick    uint32           // C05 다음 발동 틱입니다.
	nextMeteorTick uint32           // C10 다음 발동 틱입니다.
	orbReady       map[int64]uint32 // C09 구체가 대상별로 다시 피해를 줄 수 있는 틱입니다.

	// [30단계] 서버 권위 AI 봇 상태입니다. (isBot == true 이면 playerID 는 음수 -1, -2, ... 를 사용합니다)
	isBot           bool    // 서버가 조종하는 AI 봇인지 나타냅니다.
	botRoamX        float32 // 순찰 목표 X 좌표입니다.
	botRoamZ        float32 // 순찰 목표 Z 좌표입니다.
	botRoamUntil    uint32  // 이 매치 틱 이후 새 순찰 좌표를 정합니다.
	botStrafeSign   float32 // 전투 중 좌/우 선회 방향(+1 또는 -1)입니다.
	botStrafeUntil  uint32  // 이 매치 틱 이후 선회 방향을 바꿉니다.
}

// 방 하나의 정보 양식입니다.
type Room struct {
	id      int               // 방 번호입니다.
	mode    GameMode          // [30단계] 이 방의 게임 모드입니다. (배틀로얄 / 봇 연습전 / 스피드 듀얼)
	mu      sync.Mutex        // 이 방의 칠판을 한 번에 한 명씩만 고치게 하는 열쇠입니다.
	members map[int64]*Member // 방에 속한 사람들의 칠판입니다.
	dirty   bool              // 마지막 방송 이후 칠판이 바뀌었는지 나타냅니다.
	tick    uint32            // 이 방에서 지금까지 흐른 서버 틱 횟수입니다. (대기 시간 포함, 스냅샷의 server_tick 입니다)
	stop    chan struct{}     // 방이 없어질 때 틱 고루틴에게 "그만해"라고 알리는 통로입니다.

	projectiles []*projectile // 날아가고 있는 투사체 목록입니다.
	nextProjID  int64         // 다음 투사체 번호입니다.
	mobs        []*mob        // 몬스터 목록입니다.
	gems        []*gem        // 맵에 떨어진 보석 목록입니다.
	meteors     []*meteor     // 예약된 유성 장판 목록입니다.
	nextGemID   int64         // 다음 보석 번호입니다.
	nextMobID   int64         // 다음 몬스터 번호입니다.
	nextBotID   int64         // [30단계] 음수 AI 봇 ID 발급기입니다. (-1, -2, ...)
	bossSpawned bool          // 보스를 이미 소환했는지 나타냅니다.

	botFillEnabled    bool         // [30단계] JoinWithMode 로 생성된 방에서 부족 인원 AI 봇 자동 충원을 활성화합니다.
	started           bool         // 매치가 시작되었는지 나타냅니다.
	ended             bool         // 매치가 끝났는지 나타냅니다.
	matchID           string       // [25단계] 현재 매치의 고유 ID입니다. (중복 정산 방지 키)
	settlementStarted bool         // [25단계] 메모리 1차 중복 정산 방지 플래그입니다.
	matchTick         uint32       // 매치 시작 후 흐른 틱 수입니다.
	lobbyTicks        uint32       // 최소 인원이 모인 뒤 흐른 대기 틱 수입니다.
	soloWaitTicks     uint32       // [30단계] 1인 대기 중 AI 봇 자동 충원까지 흐른 대기 틱 수입니다.
	startPlayers      int          // 매치 시작 시점의 인원 수입니다.
	departed          []*RankEntry // 매치 진행 중 이탈한 플레이어의 생존 시간·킬 기록입니다. (순위표 누락 방지)
	endTicks          uint32       // 매치 종료 후 흐른 틱 수입니다.
	closeRequested    bool         // 종료 후 방을 닫아야 한다는 표시입니다.
	closing           bool         // 방 닫기 작업을 이미 시작했는지 나타냅니다.
	closed            bool         // stop 통로를 이미 닫았는지 나타냅니다.
}

// 방들을 관리하는 관리자(Room Manager) 양식입니다.
type RoomManager struct {
	mu          sync.Mutex      // 방 목록을 고칠 때 쓰는 "관리자 열쇠"입니다. (열쇠 순서: 관리자 -> 방)
	rooms       []*Room         // 현재 존재하는 모든 방의 목록입니다.
	playerRooms map[int64]*Room // 플레이어 번호 -> 그 사람이 속한 방입니다.
	nextRoomID  int             // 다음 방 번호입니다.
}

// 서버 전체에서 하나만 쓰는 룸 관리자입니다.
var roomManager = &RoomManager{playerRooms: map[int64]*Room{}, nextRoomID: 1}

// 현재 연결 중인 접속자를 플레이어 번호별로 기억해 두는 변수 묶음입니다. (중복 접속 차단용)
var (
	activeMutex   sync.Mutex            // 이 명단을 고칠 때 쓰는 열쇠입니다.
	activeClients = map[int64]*Client{} // 플레이어 번호 -> 현재 연결된 접속자입니다.
)

// 서버 패킷(ServerMessage)을 전송 가능한 바이너리로 "포장"하는 도우미 함수입니다.
func marshalServerMessage(msg *ServerMessage) []byte {
	out, err := proto.Marshal(msg) // 포장을 시도합니다.
	if err != nil {                // 실패했다면
		log.Println("서버 패킷 포장 실패:", err) // 오류를 기록합니다.
		return nil                       // 빈 값을 돌려줍니다.
	}
	return out // 포장된 데이터를 돌려줍니다.
}

// ---------- 거리·이동 도우미 ----------

// 평면(x, z) 위 두 점 사이의 거리를 구하는 함수입니다.
func dist2D(ax, az, bx, bz float64) float64 {
	dx, dz := ax-bx, az-bz          // 좌우·앞뒤 차이입니다.
	return math.Sqrt(dx*dx + dz*dz) // 피타고라스 공식으로 거리를 구합니다.
}

// float32 숫자 하나를 -limit ~ +limit 범위 안으로 가두는 도우미 함수입니다.
func clampF32(v, limit float32) float32 {
	if v > limit { // 상한을 넘었다면
		return limit // 상한으로 맞춥니다.
	}
	if v < -limit { // 하한보다 작다면
		return -limit // 하한으로 맞춥니다.
	}
	return v // 범위 안이면 그대로 돌려줍니다.
}

// float32 숫자의 절댓값을 돌려주는 도우미 함수입니다.
func absF32(v float32) float32 {
	if v < 0 { // 음수라면
		return -v // 부호를 바꿉니다.
	}
	return v // 양수면 그대로입니다.
}

// 점 (x, z) 를 목표 (tx, tz) 쪽으로 step 만큼 이동시키는 함수입니다. 목표를 지나치지 않습니다.
func moveToward(x, z *float32, tx, tz, step float32) {
	dx, dz := tx-*x, tz-*z                          // 목표까지의 좌우·앞뒤 차이입니다.
	d := float32(math.Sqrt(float64(dx*dx + dz*dz))) // 목표까지의 거리입니다.
	if d < 1e-6 {                                   // 이미 거의 도착했다면
		return // 움직이지 않습니다.
	}
	if step >= d { // 한 걸음으로 도착할 수 있다면
		*x, *z = tx, tz // 목표에 그대로 놓습니다.
		return          // 끝냅니다.
	}
	*x += dx / d * step // 방향 × 걸음 만큼 좌우로 이동합니다.
	*z += dz / d * step // 앞뒤로도 이동합니다.
}

// ---------- 시간·페이즈·자기장 계산 도우미 ----------

// [30단계] 모드 규칙과 매치 틱을 기준으로 현재 페이즈(1, 2, 3)를 계산하는 함수입니다.
func phaseForModeTick(spec gameModeSpec, t uint32) int32 {
	if t < spec.phase1EndTick {
		return 1
	}
	if t < spec.phase2EndTick {
		return 2
	}
	return 3
}

// 틱 번호로 현재 페이즈(1, 2, 3)를 알려 주는 함수입니다. (배틀로얄 기준 호환 래퍼)
func phaseForTick(t uint32) int32 {
	return phaseForModeTick(getGameModeSpec(GameMode_GAME_MODE_BATTLE_ROYALE), t)
}

// [30단계] 모드 규칙과 매치 틱으로 현재 안전 구역의 가로(X)·세로(Z) 반변 길이(m)를 계산하는 함수입니다.
func safeBoundsForModeTick(spec gameModeSpec, t uint32) (float32, float32) {
	initX := float64(spec.initBoundX)
	initZ := float64(spec.initBoundZ)
	p2X := phase2EndBoundX
	p2Z := phase2EndBoundZ
	if initX < p2X*1.5 {
		// 스피드 듀얼 등 초기 자기장이 축소된 모드는 초기 반경 대비 비율 축소를 적용합니다.
		p2X = initX * 0.42
		p2Z = initZ * 0.42
	}
	p3X := phase3EndBoundX
	p3Z := phase3EndBoundZ
	if p2X < p3X*1.5 {
		p3X = p2X * 0.35
		p3Z = p2Z * 0.35
	}

	if t < spec.phase1EndTick {
		return float32(initX), float32(initZ)
	}
	if t < spec.phase2EndTick {
		span := float64(spec.phase2EndTick - spec.phase1EndTick)
		if span <= 0 {
			return float32(p2X), float32(p2Z)
		}
		f := float64(t-spec.phase1EndTick) / span
		bx := float32(initX + (p2X-initX)*f)
		bz := float32(initZ + (p2Z-initZ)*f)
		return bx, bz
	}
	if t >= spec.durationTicks {
		return float32(p3X), float32(p3Z)
	}
	span := float64(spec.durationTicks - spec.phase2EndTick)
	if span <= 0 {
		return float32(p3X), float32(p3Z)
	}
	f := float64(t-spec.phase2EndTick) / span
	bx := float32(p2X + (p3X-p2X)*f)
	bz := float32(p2Z + (p3Z-p2Z)*f)
	return bx, bz
}

// 틱 번호로 현재 안전 구역의 가로(X)·세로(Z) "반변 길이"(m)를 계산하는 함수입니다. (배틀로얄 기준 호환 래퍼)
func safeBoundsForTick(t uint32) (float32, float32) {
	return safeBoundsForModeTick(getGameModeSpec(GameMode_GAME_MODE_BATTLE_ROYALE), t)
}

// 방의 현재 매치 경과 시간(초)을 돌려주는 함수입니다.
func (r *Room) matchTimeLocked() float32 {
	return float32(float64(r.matchTick) * fixedDeltaTime) // 틱 수에 고정 시간을 곱합니다.
}

// ---------- 카드 효과 계산 도우미 ----------

// 이 플레이어의 이동 속도 배율(1.0 = 기본)을 계산하는 함수입니다. (C03 + C06 버프) tick 은 "매치 틱"입니다.
func (m *Member) moveMult(tick uint32) float32 {
	mult := 1.0                 // 기본 배율입니다.
	if l := m.cards[2]; l > 0 { // C03 질풍 걸음이 있다면
		mult += c03Bonus[l-1] // 레벨별 증가분을 더합니다.
	}
	if l := m.cards[5]; l > 0 && tick < m.buffUntilTick { // C06 버프가 켜져 있다면
		mult += c06Move[l-1] // 버프 증가분을 더합니다.
	}
	return float32(mult) // 결과를 돌려줍니다.
}

// 이 플레이어의 공격 쿨타임(틱)을 계산하는 함수입니다. (C02 + C06 버프)
func (m *Member) attackCooldown(tick uint32) uint32 {
	cd := float64(attackCooldownTicks) // 기본 쿨타임(10틱)입니다.
	if l := m.cards[1]; l > 0 {        // C02 급속 장전이 있다면
		cd *= 1 - c02Reduce[l-1] // 비율만큼 줄입니다.
	}
	if l := m.cards[5]; l > 0 && tick < m.buffUntilTick { // C06 버프가 켜져 있다면
		cd /= 1 + c06Attack[l-1] // 공격 속도만큼 나눕니다.
	}
	t := uint32(math.Round(cd)) // 가장 가까운 틱으로 반올림합니다.
	if t < 2 {                  // 너무 짧아지지 않게
		t = 2 // 최소 2틱으로 제한합니다.
	}
	return t // 결과를 돌려줍니다.
}

// C09 수호 구체들의 현재 위치를 계산하는 함수입니다.
// [14.5단계] tick 에는 "방 전체 틱(r.tick)"을 넣습니다. 클라이언트는 스냅샷의 server_tick 으로 같은 위치를 구할 수 있습니다.
func orbPositions(m *Member, tick uint32) [][2]float64 {
	l := m.cards[8] // C09 레벨입니다.
	if l == 0 {     // 카드가 없다면
		return nil // 구체가 없습니다.
	}
	n := l + 1                      // 구체 개수입니다. (2 / 3 / 4개)
	base := float64(tick) * orbStep // 지금 틱의 회전 각도입니다.
	out := make([][2]float64, 0, n) // 위치 목록을 담을 상자입니다.
	for i := 0; i < n; i++ {        // 구체마다
		a := base + 2*math.Pi*float64(i)/float64(n) // 서로 같은 간격으로 벌어진 각도입니다.
		out = append(out, [2]float64{
			float64(m.x) + orbOrbit*math.Cos(a), // 캐릭터 주위를 도는 좌우 위치입니다.
			float64(m.z) + orbOrbit*math.Sin(a), // 앞뒤 위치입니다.
		})
	}
	return out // 위치 목록을 돌려줍니다.
}

// ---------- 스냅샷·방송 ----------

// 방 칠판 전체를 사진 찍어 RoomSnapshot 패킷으로 만드는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) snapshotLocked() []byte {
	players := make([]*PlayerState, 0, len(r.members)) // 사람 목록을 담을 빈 상자입니다.
	for _, m := range r.members {                      // 모든 사람을 돌아봅니다.
		cardList := make([]string, 0, numCards) // 가진 카드 ID 목록을 담을 상자입니다.
		levels := make([]int32, numCards)       // [14.5단계] 카드 10종의 레벨을 담을 10칸 상자입니다.
		for i := 0; i < numCards; i++ {         // 카드 10종을 살펴봅니다.
			levels[i] = int32(m.cards[i]) // 이 카드의 레벨을 칸에 적습니다. (0 = 없음)
			if m.cards[i] > 0 {           // 이 카드를 가졌다면
				cardList = append(cardList, cardIDs[i]) // ID 를 목록에 넣습니다.
			}
		}
		players = append(players, &PlayerState{
			PlayerId:         m.playerID,                       // 플레이어 번호입니다.
			Position:         &Vector3{X: m.x, Y: m.y, Z: m.z}, // 서버가 계산한 확정 위치입니다.
			LastProcessedSeq: m.processedSeq,                   // 이 위치가 몇 번 입력 직후인지 알려 줍니다.
			Hp:               m.hp,                             // 현재 체력입니다.
			MaxHp:            playerMaxHP,                      // 최대 체력입니다.
			Level:            m.level,                          // 현재 레벨입니다.
			Exp:              m.exp,                            // 현재 경험치입니다.
			NextExp:          m.nextExp,                        // 다음 레벨까지 필요한 경험치입니다.
			IsDead:           m.isDead,                         // 사망(관전/부활 대기) 여부입니다.
			ActiveCards:      cardList,                         // 가진 카드 ID 목록입니다.
			CardLevels:       levels,                           // [14.5단계] 카드 C01~C10 의 레벨 10칸입니다.
			MoveSpeedMult:    m.moveMult(r.matchTick),          // [14.5단계] 현재 이동 속도 배율입니다. (클라이언트 예측용)
		})
	}
	projs := make([]*ProjectileState, 0, len(r.projectiles)) // 투사체 목록 상자입니다.
	for _, p := range r.projectiles {                        // 모든 투사체를 돌아봅니다.
		projs = append(projs, &ProjectileState{
			ProjectileId: p.id,                           // 투사체 번호입니다.
			OwnerId:      p.ownerID,                      // 쏜 사람의 번호입니다.
			Position:     &Vector3{X: p.x, Y: 0, Z: p.z}, // 현재 위치입니다.
			Radius:       p.radius,                       // 충돌 반경입니다.
		})
	}
	mobList := make([]*MobState, 0, len(r.mobs)) // [14.5단계] 몬스터 목록 상자입니다.
	for _, mb := range r.mobs {                  // 모든 몬스터를 돌아봅니다. (죽은 것도 포함해 클라이언트가 숨길 수 있게 합니다)
		fusing := false          // 경고/광폭화 중인지 나타냅니다.
		var bossState int32      // [19.1단계] 보스 행동 상태입니다.
		var targetPos *Vector3   // 돌진 도착 예정 좌표입니다.
		var stateEndTick uint32  // 상태 종료 서버 틱입니다.
		if mb.kind == mobDrone { // 드론이라면
			fusing = mb.fuseAt != 0 // 자폭 타이머가 돌고 있으면 true 입니다.
		} else if mb.kind == mobBoss { // 보스라면
			fusing = mb.enraged // 광폭화 상태이면 true 입니다.
			bossState = int32(mb.bossState)
			if mb.bossState != bossStateIdle {
				targetPos = &Vector3{X: mb.dashTargetX, Y: 0, Z: mb.dashTargetZ}
				if mb.stateUntil >= r.matchTick {
					stateEndTick = r.tick + (mb.stateUntil - r.matchTick)
				} else {
					stateEndTick = r.tick
				}
			}
		}
		mobList = append(mobList, &MobState{
			MobId:          mb.id,                            // 몬스터 번호입니다.
			Kind:           int32(mb.kind),                   // 종류입니다. (1=캡슐, 2=드론, 3=보스)
			Position:       &Vector3{X: mb.x, Y: 0, Z: mb.z}, // 현재 위치입니다.
			Hp:             mb.hp,                            // 현재 체력입니다.
			MaxHp:          mb.maxHP,                         // 최대 체력입니다.
			Radius:         mb.radius,                        // 몸 반경입니다.
			IsAlive:        mb.alive,                         // 살아 있는지 나타냅니다.
			IsFusing:       fusing,                           // 드론 자폭 경고 또는 보스 광폭화 여부입니다.
			BossState:      bossState,                        // [19.1단계] 0=일반, 1=돌진 전조, 2=돌진 중입니다.
			TargetPosition: targetPos,                        // [19.1단계] 돌진 도착 예정 좌표입니다.
			StateEndTick:   stateEndTick,                     // [19.1단계] 현재 상태가 끝나는 서버 틱입니다.
		})
	}
	zones := make([]*MeteorZone, 0, len(r.meteors)) // [14.5단계] 유성 장판 목록 상자입니다.
	for _, mt := range r.meteors {                  // 예약된 유성을 모두 돌아봅니다.
		zones = append(zones, &MeteorZone{
			Position:    &Vector3{X: mt.x, Y: 0, Z: mt.z}, // 폭발 위치입니다.
			Radius:      mt.radius,                        // 폭발 반경입니다.
			ExplodeTick: mt.at,                            // 폭발하는 방 전체 틱입니다. (server_tick 과 같은 기준)
		})
	}
	spec := getGameModeSpec(r.mode)
	var phase int32 = 0 // 대기 중이면 페이즈 0 입니다.
	if r.started {      // 매치가 시작되었다면
		phase = phaseForModeTick(spec, r.matchTick) // 현재 페이즈를 계산합니다.
	}
	sbX, sbZ := safeBoundsForModeTick(spec, r.matchTick)
	return marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_Snapshot{Snapshot: &RoomSnapshot{
			Players:     players,
			ServerTick:  r.tick,
			Projectiles: projs,
			SafeBound:   sbX,
			SafeBoundX:  sbX,
			SafeBoundZ:  sbZ,
			MatchTime:   r.matchTimeLocked(),
			Phase:       phase,
			Mobs:        mobList,
			Meteors:     zones,
			GameMode:    spec.mode,
			MaxPlayers:  int32(spec.maxPlayers),
		}},
	})
}

// 방에서 "연결 중인" 사람들에게 패킷을 우편함에 넣어 주는 함수입니다. exceptID 는 제외할 플레이어(없으면 0)입니다.
func (r *Room) broadcastLocked(data []byte, exceptID int64) {
	for _, m := range r.members { // 모든 사람을 돌아봅니다.
		if m.playerID == exceptID || m.client == nil { // 제외 대상이거나 연결이 끊긴 사람이면
			continue // 건너뜁니다.
		}
		m.client.Enqueue(data) // 우편함에 넣습니다.
	}
}

// 방에 현재 몇 명이 있는지(재접속 대기 중인 사람 포함) 알려 주는 함수입니다.
func (r *Room) Count() int {
	r.mu.Lock()           // 열쇠를 잠급니다.
	defer r.mu.Unlock()   // 함수가 끝나면 풉니다.
	return len(r.members) // 현재 인원 수를 돌려줍니다.
}

// 현재 웹소켓이 실제로 연결되어 있는 실유저 접속자 수를 돌려주는 함수입니다. (AI 봇 제외, 방 열쇠를 쥔 상태에서 호출)
func (r *Room) connectedCountLocked() int {
	n := 0
	for _, m := range r.members {
		if m.client != nil && !m.isBot {
			n++
		}
	}
	return n
}

// [30단계] 방에 실유저(연결 끊김 유예 포함)가 1명 이상 남아 있는지 확인합니다. (좀비 봇 방 정리용)
func (r *Room) hasHumanMemberLocked() bool {
	for _, m := range r.members {
		if !m.isBot {
			return true
		}
	}
	return false
}

// [30단계] 영구 탈락하지 않은 실유저가 1명 이상 남아 있는지 확인합니다. (봇 연습전 즉시 종료용)
func (r *Room) hasAliveHumanContenderLocked() bool {
	for _, m := range r.members {
		if !m.isBot && !m.eliminated {
			return true
		}
	}
	return false
}

// [안티치트] 패킷 빈도를 세는 함수입니다. 돌려주는 값: (접속을 끊어야 하는가, 이 패킷을 버려야 하는가)
func (m *Member) packetFlood(now time.Time) (bool, bool) {
	if now.Sub(m.windowStart) >= time.Second { // 1초가 지났다면
		m.windowStart = now // 새 구간을 시작합니다.
		m.windowCount = 0   // 패킷 수를 0 으로 되돌립니다.
	}
	m.windowCount++                     // 패킷을 1개 받았다고 셉니다.
	if m.windowCount > inputFloodKick { // 도배 수준이라면
		return true, true // 내보내야 하고 이 패킷도 버립니다.
	}
	if m.windowCount > maxInputsPerSec { // 허용량을 넘었다면
		return false, true // 이 패킷만 버립니다.
	}
	return false, false // 정상 패킷입니다.
}

// ---------- 이동 입력 ----------

// 유저가 보낸 "이동 입력"을 검증해서 처리 대기 줄(큐)에 세우는 함수입니다. true 를 돌려주면 도배이므로 내보내야 합니다.
func (r *Room) SetInput(c *Client, inputX, inputZ float32, seq uint32) bool {
	r.mu.Lock()                    // 방 열쇠를 잠급니다.
	defer r.mu.Unlock()            // 함수가 끝나면 풉니다.
	m, ok := r.members[c.playerID] // 이 사람의 기록을 찾습니다.
	if !ok || m.client != c {      // 기록이 없거나 옛 연결이라면
		return false // 무시합니다.
	}
	now := time.Now()                // 지금 시각입니다.
	kick, drop := m.packetFlood(now) // 패킷 빈도를 검사합니다.
	if kick {                        // 도배라면
		return true // 내보내야 합니다.
	}
	if drop { // 허용량 초과라면
		return false // 이 입력은 버립니다.
	}
	if int32(seq-m.receivedSeq) <= 0 { // 같거나 옛 번호라면
		return false // 버립니다.
	}
	if len(m.inputQueue) >= maxInputQueue { // 줄이 가득 찼다면
		if now.Sub(m.lastDropLog) >= time.Second { // 로그는 1초에 한 번만 남깁니다.
			m.lastDropLog = now                                                  // 로그 시각을 기록합니다.
			log.Printf("[안티치트] 플레이어 %d 의 입력 대기열이 가득 차서 새 입력을 버립니다.", c.playerID) // 기록을 남깁니다.
		}
		return false // 새 입력을 버립니다.
	}
	sq := inputX*inputX + inputZ*inputZ // 입력 벡터 길이의 제곱입니다.
	if sq > 1 {                         // 길이가 1을 넘는다면
		length := float32(math.Sqrt(float64(sq))) // 길이를 구합니다.
		inputX /= length                          // 길이를 1로 줄입니다.
		inputZ /= length                          // 같은 비율로 줄입니다.
	}
	m.inputQueue = append(m.inputQueue, queuedInput{seq: seq, x: inputX, z: inputZ}) // 줄의 맨 뒤에 세웁니다.
	m.receivedSeq = seq                                                              // 줄 세운 번호를 기록합니다.
	return false                                                                     // 문제 없습니다.
}

// ---------- 공격 ----------

// 가장 가까운 "살아있는 적 플레이어"를 찾는 함수입니다. 없으면 nil 입니다.
func (r *Room) nearestEnemyLocked(me *Member, maxDist float64) *Member {
	var best *Member              // 가장 가까운 적입니다.
	bestDist := maxDist           // 지금까지 찾은 가장 가까운 거리입니다.
	for _, o := range r.members { // 모든 사람을 살펴봅니다.
		if o == me || o.isDead { // 나 자신이거나 죽은 사람이면
			continue // 건너뜁니다.
		}
		d := dist2D(float64(o.x), float64(o.z), float64(me.x), float64(me.z)) // 거리를 구합니다.
		if d <= bestDist {                                                    // 더 가깝다면
			bestDist = d // 거리를 갱신합니다.
			best = o     // 적을 갱신합니다.
		}
	}
	return best // 결과를 돌려줍니다.
}

// 유저의 공격 요청을 검증하고 투사체를 만드는 함수입니다. true 를 돌려주면 도배이므로 내보내야 합니다.
func (r *Room) SetAttack(c *Client, dirX, dirZ float64, auto bool) bool {
	r.mu.Lock()                    // 방 열쇠를 잠급니다.
	defer r.mu.Unlock()            // 함수가 끝나면 풉니다.
	m, ok := r.members[c.playerID] // 이 사람의 기록을 찾습니다.
	if !ok || m.client != c {      // 기록이 없거나 옛 연결이라면
		return false // 무시합니다.
	}
	kick, drop := m.packetFlood(time.Now()) // 패킷 빈도를 검사합니다.
	if kick {                               // 도배라면
		return true // 내보내야 합니다.
	}
	if drop { // 허용량 초과라면
		return false // 버립니다.
	}
	r.fireAttackLocked(m, dirX, dirZ, auto)
	return false // 문제 없습니다.
}

// [30단계] 실유저와 서버 권위 AI 봇이 공용으로 사용하는 서버 권위 투사체 발사 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) fireAttackLocked(m *Member, dirX, dirZ float64, auto bool) bool {
	if m == nil || !r.started || r.ended || m.isDead { // 매치 전/후이거나 죽어 있다면
		return false // 공격을 무시합니다.
	}
	if r.matchTick < m.attackReadyTick { // 쿨타임이 안 끝났다면
		return false // 공격을 무시합니다.
	}
	if auto { // 오토에임이라면
		if target := r.nearestEnemyLocked(m, autoAimRange); target != nil { // 반경 15m 안의 가장 가까운 적을 찾습니다.
			dirX = float64(target.x) - float64(m.x) // 적을 향한 좌우 방향으로 바꿉니다.
			dirZ = float64(target.z) - float64(m.z) // 앞뒤 방향으로 바꿉니다.
		}
	}
	length := math.Sqrt(dirX*dirX + dirZ*dirZ) // 발사 방향의 길이입니다.
	if length < 1e-6 {                         // 방향을 알 수 없다면
		return false // 공격을 무시합니다.
	}
	dirX /= length // 방향 길이를 1로 맞춥니다.
	dirZ /= length // 앞뒤 성분도 맞춥니다.

	n := 1                      // 발사할 투사체 수입니다. (기본 1발)
	if l := m.cards[0]; l > 0 { // C01 멀티 샷이 있다면
		n += l // 레벨만큼 추가합니다. (+1 / +2 / +3)
	}
	if len(r.projectiles)+n > maxProjectiles { // 투사체가 너무 많아지면
		return false // 공격을 무시합니다.
	}
	radius := float64(projectileRadius) // 투사체 반경입니다.
	damage := float64(projectileDamage) // 투사체 공격력입니다.
	if l := m.cards[3]; l > 0 {         // C04 거대화 탄환이 있다면
		radius *= 1 + c04Radius[l-1] // 반경을 키웁니다.
		damage *= 1 + c04Damage[l-1] // 공격력을 키웁니다.
	}
	pierce := 1         // 기본은 1명만 맞힙니다.
	switch m.cards[6] { // C07 관통 사격 레벨에 따라
	case 1:
		pierce = 2 // 2명까지 관통합니다.
	case 2:
		pierce = 3 // 3명까지 관통합니다.
	case 3:
		pierce = -1 // 무제한 관통입니다.
	}
	for i := 0; i < n; i++ { // 투사체마다
		ang := 0.0 // 부채꼴 각도입니다.
		if n > 1 { // 2발 이상이면
			ang = -fanHalfAngle + 2*fanHalfAngle*float64(i)/float64(n-1) // -15° ~ +15° 에 고르게 퍼뜨립니다.
		}
		cs, sn := math.Cos(ang), math.Sin(ang) // 회전에 쓸 값입니다.
		rx := dirX*cs - dirZ*sn                // 회전한 좌우 방향입니다.
		rz := dirX*sn + dirZ*cs                // 회전한 앞뒤 방향입니다.
		r.nextProjID++                         // 새 투사체 번호를 만듭니다.
		r.projectiles = append(r.projectiles, &projectile{
			id:         r.nextProjID,          // 투사체 번호입니다.
			ownerID:    m.playerID,            // 쏜 사람입니다.
			x:          m.x,                   // 발사자 위치에서 시작합니다.
			z:          m.z,                   // 앞뒤 위치입니다.
			dx:         float32(rx),           // 날아갈 방향입니다.
			dz:         float32(rz),           // 날아갈 방향입니다.
			step:       projectileStepPerTick, // 한 틱 이동 거리입니다.
			maxRange:   projectileRange,       // 최대 사거리입니다.
			radius:     float32(radius),       // 충돌 반경입니다.
			damage:     float32(damage),       // 피해량입니다.
			pierceLeft: pierce,                // 관통 가능 횟수입니다.
		})
	}
	m.attackReadyTick = r.matchTick + m.attackCooldown(r.matchTick) // 다음 공격 가능 틱을 정합니다.
	r.dirty = true                                                  // 방송하라고 표시합니다.
	return true
}

// 선분(a -> b)과 원(중심 c, 반지름 rad)이 닿는지 검사하는 함수입니다. 돌려주는 값: (선분 위 가장 가까운 점의 위치 0~1, 닿았는지)
func segmentCircleHit(ax, az, bx, bz, cx, cz, rad float64) (float64, bool) {
	dx, dz := bx-ax, bz-az // 선분의 좌우·앞뒤 길이입니다.
	lenSq := dx*dx + dz*dz // 선분 길이의 제곱입니다.
	t := 0.0               // 선분 위 위치(0~1)입니다.
	if lenSq > 0 {         // 선분 길이가 0 이 아니라면
		t = ((cx-ax)*dx + (cz-az)*dz) / lenSq // 원 중심에서 가장 가까운 점의 위치를 구합니다.
		if t < 0 {                            // 범위를 벗어났다면
			t = 0 // 시작점으로 맞춥니다.
		} else if t > 1 {
			t = 1 // 끝점으로 맞춥니다.
		}
	}
	px, pz := ax+dx*t, az+dz*t       // 가장 가까운 점의 위치입니다.
	ex, ez := cx-px, cz-pz           // 그 점에서 원 중심까지의 차이입니다.
	return t, ex*ex+ez*ez <= rad*rad // 거리가 반지름 이하이면 닿은 것입니다.
}

// ---------- 카드 선택 ----------

// 카드 선택 패킷(SelectCard)을 처리하는 함수입니다. true 를 돌려주면 도배이므로 내보내야 합니다.
func (r *Room) SelectCard(c *Client, index int32) bool {
	r.mu.Lock()                    // 방 열쇠를 잠급니다.
	defer r.mu.Unlock()            // 함수가 끝나면 풉니다.
	m, ok := r.members[c.playerID] // 이 사람의 기록을 찾습니다.
	if !ok || m.client != c {      // 기록이 없거나 옛 연결이라면
		return false // 무시합니다.
	}
	kick, drop := m.packetFlood(time.Now()) // 패킷 빈도를 검사합니다.
	if kick {                               // 도배라면
		return true // 내보내야 합니다.
	}
	if drop { // 허용량 초과라면
		return false // 버립니다.
	}
	if !r.started || r.ended || m.isDead || m.eliminated { // 매치 중이 아니거나 사망·탈락 상태라면
		return false // 무시합니다.
	}
	if len(m.pending) == 0 || index < 0 || int(index) >= len(m.pending) { // 대기 중인 선택지가 없거나 범위를 벗어났다면
		log.Printf("[보안] 플레이어 %d 의 잘못된 카드 선택(인덱스 %d)을 무시합니다.", c.playerID, index) // 기록을 남깁니다.
		return false                                                              // 무시합니다.
	}
	r.applyCardLocked(m, int(index)) // 선택한 카드를 적용합니다.
	return false                     // 문제 없습니다.
}

// 제시된 후보 중 choice 번째 카드를 적용하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) applyCardLocked(m *Member, choice int) {
	card := m.pending[choice]         // 선택한 카드의 내부 번호입니다.
	if m.cards[card] < maxCardLevel { // 아직 최대 레벨이 아니라면
		m.cards[card]++ // 카드 레벨을 1 올립니다.
	}
	if card == 4 && m.nextZapTick == 0 { // C05 를 처음 얻었다면
		m.nextZapTick = r.matchTick + zapInterval // 첫 발동 시각을 정합니다.
	}
	if card == 9 && m.nextMeteorTick == 0 { // C10 을 처음 얻었다면
		m.nextMeteorTick = r.matchTick + meteorInterval // 첫 발동 시각을 정합니다.
	}
	m.pending = nil                                                                                  // 대기 중인 선택지를 비웁니다.
	r.dirty = true                                                                                   // 방송하라고 표시합니다.
	log.Printf("[성장] 방 %d 플레이어 %d 카드 %s 선택 (레벨 %d)", r.id, m.playerID, cardIDs[card], m.cards[card]) // 기록을 남깁니다.
	if m.levelUpQueue > 0 {                                                                          // 선택 중에 쌓인 레벨업이 있다면
		m.levelUpQueue--        // 1회 차감하고
		r.issueChoicesLocked(m) // 다음 카드 후보를 발급합니다.
	}
}

// 레벨 3 이 아닌 카드 중 무작위로 최대 3장을 뽑아 본인에게만 보내는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) issueChoicesLocked(m *Member) {
	pool := make([]int, 0, numCards) // 아직 최대 레벨이 아닌 카드 후보 목록입니다.
	for i := 0; i < numCards; i++ {  // 카드 10종을 살펴봅니다.
		if m.cards[i] < maxCardLevel { // 최대 레벨이 아니라면
			pool = append(pool, i) // 후보에 넣습니다.
		}
	}
	if len(pool) == 0 { // 후보가 하나도 없다면
		m.levelUpQueue = 0 // 쌓인 레벨업도 의미가 없으니 비웁니다.
		return             // 발급하지 않습니다.
	}
	mrand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] }) // 후보를 무작위로 섞습니다.
	if len(pool) > choiceCount {                                                     // 3장보다 많다면
		pool = pool[:choiceCount] // 앞의 3장만 씁니다.
	}
	m.pending = pool                             // 선택 대기 상태로 저장합니다.
	m.pendingUntil = r.matchTick + choiceTimeout // 10초 안에 고르지 않으면 자동 선택됩니다.
	r.sendChoicesLocked(m)                       // 본인에게만 보냅니다.
}

// 대기 중인 카드 선택지를 "본인에게만" 전송하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) sendChoicesLocked(m *Member) {
	if m.client == nil || len(m.pending) == 0 { // 연결이 없거나 보낼 선택지가 없다면
		return // 보내지 않습니다. (재접속하면 다시 보내 줍니다)
	}
	ids := make([]string, 0, len(m.pending)) // 카드 ID 목록입니다.
	for _, idx := range m.pending {          // 후보마다
		ids = append(ids, cardIDs[idx]) // ID 글자로 바꿉니다. (순서가 곧 card_index 입니다)
	}
	data := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_LevelUpChoices{LevelUpChoices: &LevelUpChoices{
			TargetPlayerId: m.playerID, // 받는 사람 번호입니다.
			CardIds:        ids,        // 카드 후보 ID 목록입니다.
		}},
	})
	if data != nil { // 포장에 성공했다면
		m.client.Enqueue(data) // 이 사람의 우편함에만 넣습니다. (다른 사람에게는 보내지 않습니다)
	}
}

// 선택 제한시간이 지난 사람의 0번 카드를 자동 선택하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepAutoPickLocked() {
	for _, m := range r.members { // 모든 사람을 살펴봅니다.
		if m.eliminated { // 영구 탈락자는 대기 중인 선택지를 모두 정리합니다.
			m.pending = nil
			m.levelUpQueue = 0
			continue
		}
		if m.isDead { // Phase 1 부활 대기 중에는 자동 선택 타이머를 일시 유예하고 부활 시 다시 띄워 줍니다.
			continue
		}
		if len(m.pending) > 0 && r.matchTick >= m.pendingUntil { // 선택 대기 중이고 시간이 지났다면
			r.applyCardLocked(m, 0) // 0번 카드를 자동 선택합니다.
		}
	}
}

// ---------- 경험치·보석 ----------

// 경험치를 더하고 레벨업을 처리하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) addExpLocked(m *Member, amount int32) {
	m.exp += amount          // 경험치를 더합니다.
	for m.exp >= m.nextExp { // 필요 경험치를 넘었다면 (한 번에 여러 레벨도 가능)
		m.exp -= m.nextExp                                                  // 필요 경험치만큼 차감합니다.
		m.level++                                                           // 레벨을 올립니다.
		m.nextExp = int32(float64(m.nextExp)*expGrowth + 0.5)               // 다음 필요 경험치를 1.3배로 늘립니다.
		log.Printf("[성장] 방 %d 플레이어 %d 레벨 %d 달성", r.id, m.playerID, m.level) // 기록을 남깁니다.
		if len(m.pending) == 0 {                                            // 선택 대기 중이 아니라면
			r.issueChoicesLocked(m) // 바로 카드 후보를 발급합니다.
		} else {
			m.levelUpQueue++ // 대기 중이면 줄에 세웁니다.
		}
	}
	r.dirty = true // 방송하라고 표시합니다.
}

// 위치 (x, z) 주변에 보석 count 개를 떨어뜨리고 모두에게 알리는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) dropGemsLocked(x, z float32, count int) {
	for i := 0; i < count; i++ { // 개수만큼 반복합니다.
		ang := mrand.Float64() * 2 * math.Pi // 무작위 방향입니다.
		rad := mrand.Float64() * 1.2         // 무작위 거리입니다. (최대 1.2m)
		r.nextGemID++                        // 새 보석 번호를 만듭니다.
		g := &gem{
			id:  r.nextGemID,                                          // 보석 번호입니다.
			x:   clampF32(x+float32(math.Cos(ang)*rad), mapLimitXF32), // 흩어진 좌우 위치입니다.
			z:   clampF32(z+float32(math.Sin(ang)*rad), mapLimitZF32), // 앞뒤 위치입니다.
			exp: gemExp,                                               // 경험치량(25)입니다.
		}
		r.gems = append(r.gems, g) // 서버 메모리에 보석을 등록합니다.
		data := marshalServerMessage(&ServerMessage{
			Payload: &ServerMessage_SpawnGem{SpawnGem: &SpawnGem{
				GemId:     g.id,                           // 보석 번호입니다.
				Position:  &Vector3{X: g.x, Y: 0, Z: g.z}, // 보석 위치입니다.
				ExpAmount: g.exp,                          // 경험치량입니다.
			}},
		})
		if data != nil { // 포장에 성공했다면
			r.broadcastLocked(data, 0) // 모두에게 1회 알립니다.
		}
	}
}

// 보석 근처에 온 사람이 보석을 줍게 하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepGemsLocked() {
	kept := r.gems[:0]         // 남을 보석 목록입니다.
	for _, g := range r.gems { // 모든 보석을 살펴봅니다.
		var best *Member              // 주울 사람입니다.
		bd := gemPickupRadius         // 지금까지 찾은 가장 가까운 거리입니다.
		for _, m := range r.members { // 모든 사람을 살펴봅니다.
			if m.isDead { // 죽은 사람은 못 줍습니다.
				continue // 건너뜁니다.
			}
			d := dist2D(float64(m.x), float64(m.z), float64(g.x), float64(g.z)) // 보석까지의 거리입니다.
			if d <= bd {                                                        // 가장 가깝다면
				bd = d   // 거리를 갱신합니다.
				best = m // 주울 사람을 갱신합니다.
			}
		}
		if best == nil { // 주울 사람이 없다면
			kept = append(kept, g) // 보석을 남깁니다.
			continue               // 다음 보석으로 넘어갑니다.
		}
		data := marshalServerMessage(&ServerMessage{
			Payload: &ServerMessage_CollectGem{CollectGem: &CollectGem{GemId: g.id, CollectorId: best.playerID}}, // 누가 어떤 보석을 주웠는지 알립니다.
		})
		if data != nil { // 포장에 성공했다면
			r.broadcastLocked(data, 0) // 모두에게 알립니다.
		}
		r.addExpLocked(best, g.exp) // 경험치를 올립니다.
	}
	r.gems = kept // 남은 보석 목록으로 교체합니다.
}

// ---------- 피해·사망·킬 보상 ----------

// 킬 보상(C08 회복, C06 버프)을 주는 함수입니다. speedBuff 가 true 일 때만 C06 이 적용됩니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) killRewardLocked(killerID int64, speedBuff bool) {
	if killerID == 0 { // 쏜 사람이 없다면 (자기장 등)
		return // 보상이 없습니다.
	}
	k, ok := r.members[killerID] // 처치한 사람을 찾습니다.
	if !ok || k.isDead {         // 방에 없거나 죽어 있다면
		return // 보상이 없습니다.
	}
	if l := k.cards[7]; l > 0 { // C08 생명력 흡수가 있다면
		k.hp += float32(c08Heal[l-1] * playerMaxHP) // 최대 체력 비율만큼 회복합니다.
		if k.hp > playerMaxHP {                     // 최대 체력을 넘으면
			k.hp = playerMaxHP // 최대치로 맞춥니다.
		}
	}
	if speedBuff && k.cards[5] > 0 { // C06 전투 광분이 있고 버프 대상 처치라면
		k.buffUntilTick = r.matchTick + buffTicks // 4초 버프를 시작(또는 연장)합니다.
	}
}

// 플레이어에게 피해를 주고, 체력이 0 이하면 사망 처리하는 함수입니다. killerID 는 처치한 사람 번호이며 없으면 0 입니다.
func (r *Room) applyDamageLocked(target *Member, dmg float32, killerID int64) {
	if target.isDead { // 이미 죽은 사람이라면
		return // 아무것도 하지 않습니다.
	}
	target.hp -= dmg   // 체력을 깎습니다.
	if target.hp > 0 { // 아직 살아 있다면
		return // 끝냅니다.
	}
	target.hp = 0                                     // 체력을 0 으로 맞춥니다.
	target.isDead = true                              // 사망 상태로 바꿉니다.
	if killerID != 0 && killerID != target.playerID { // 다른 사람이 처치했다면
		if killer, ok := r.members[killerID]; ok { // 처치한 사람이 방에 있다면
			killer.kills++ // 킬 수를 올립니다.
		}
		r.killRewardLocked(killerID, true) // 플레이어 처치 보상(C06, C08)을 줍니다.
	}
	spec := getGameModeSpec(r.mode)
	if phaseForModeTick(spec, r.matchTick) == 1 && target.respawnsLeft > 0 { // Phase 1 이고 부활 횟수가 남았다면
		target.respawnsLeft--                                                  // 부활 횟수를 줄입니다.
		target.respawnAtTick = r.matchTick + respawnDelayTicks                 // 3초 뒤 부활을 예약합니다.
		log.Printf("[전투] 방 %d 플레이어 %d 사망 (3초 후 부활 예정)", r.id, target.playerID) // 기록을 남깁니다.
	} else {
		target.eliminated = true                                                                        // 영구 탈락 처리합니다.
		target.eliminatedAt = r.matchTimeLocked()                                                       // 탈락 시각을 기록합니다.
		target.pending = nil                                                                            // 영구 탈락 시 대기 중인 레벨업 카드 선택을 정리합니다.
		target.levelUpQueue = 0                                                                         // 쌓인 레벨업 대기열도 함께 비웁니다.
		log.Printf("[전투] 방 %d 플레이어 %d 영구 탈락 (생존 시간 %.1f초)", r.id, target.playerID, target.eliminatedAt) // 기록을 남깁니다.
	}
}

// 몬스터에게 피해를 주고, 체력이 0 이하면 처치 처리하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) damageMobLocked(mb *mob, dmg float32, killerID int64) {
	if !mb.alive { // 이미 죽었다면
		return // 아무것도 하지 않습니다.
	}
	mb.hp -= dmg                                   // 체력을 깎습니다.
	if mb.kind == mobBoss && mb.hp <= bossRageHP { // 보스 체력이 50% 이하가 되면
		mb.enraged = true // 광폭화합니다.
	}
	if mb.hp <= 0 { // 체력이 0 이하라면
		r.killMobLocked(mb, killerID) // 처치 처리합니다.
	}
}

// 몬스터 처치 처리(폭발, 보석 드랍, 킬 보상, 리스폰 예약)를 하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) killMobLocked(mb *mob, killerID int64) {
	if !mb.alive { // 이미 죽었다면
		return // 아무것도 하지 않습니다.
	}
	mb.alive = false // 죽은 상태로 바꿉니다.
	mb.hp = 0        // 체력을 0 으로 맞춥니다.
	switch mb.kind { // 종류별로 처리합니다.
	case mobBox: // 에너지 캡슐이라면
		for _, p := range r.members { // [과부하 폭발] 모든 사람을 살펴봅니다.
			if p.isDead { // 죽은 사람은 제외합니다.
				continue // 건너뜁니다.
			}
			if dist2D(float64(p.x), float64(p.z), float64(mb.x), float64(mb.z)) <= boxBlastRadius { // 폭발 반경 안이라면
				r.applyDamageLocked(p, boxBlastDamage, killerID) // 고정 피해 15 를 줍니다. (파괴한 사람이 킬 주체)
			}
		}
		r.dropGemsLocked(mb.x, mb.z, boxGems)        // 보석 2개를 떨어뜨립니다.
		mb.respawnAt = r.matchTick + mobRespawnTicks // 20초 뒤 리스폰을 예약합니다.
	case mobDrone: // 경비 드론이라면
		r.dropGemsLocked(mb.x, mb.z, droneGems)      // 보석 3개를 떨어뜨립니다.
		mb.respawnAt = r.matchTick + mobRespawnTicks // 20초 뒤 리스폰을 예약합니다.
		r.killRewardLocked(killerID, false)          // 처치 보상은 C08 만 적용됩니다.
	case mobBoss: // 아레나 워든이라면
		mb.bossState = bossStateIdle            // 진행 중이던 돌진/전조 상태를 정리합니다.
		mb.stateUntil = 0                       // 상태 종료 틱을 비웁니다.
		mb.dashHit = nil                        // 돌진 피격 목록을 비웁니다.
		r.dropGemsLocked(mb.x, mb.z, bossGems)  // 보석 10개를 주변에 떨어뜨립니다.
		r.killRewardLocked(killerID, true)      // 보스 처치 보상(C06, C08)을 줍니다.
		log.Printf("[보스] 방 %d 아레나 워든 처치", r.id) // 기록을 남깁니다.
	}
	r.dirty = true // 방송하라고 표시합니다.
}

// ---------- 범위 공격 도우미 ----------

// 원 (cx, cz, rad) 안에 몸이 걸치는 "적"(주인 제외 살아있는 플레이어 + 살아있는 몬스터)을 모으는 함수입니다.
func (r *Room) enemiesInRangeLocked(ownerID int64, cx, cz, rad float64) ([]*Member, []*mob) {
	var ps []*Member              // 범위 안 플레이어 목록입니다.
	var ms []*mob                 // 범위 안 몬스터 목록입니다.
	for _, p := range r.members { // 모든 플레이어를 살펴봅니다.
		if p.playerID == ownerID || p.isDead { // 주인이거나 죽은 사람이면
			continue // 건너뜁니다.
		}
		if dist2D(float64(p.x), float64(p.z), cx, cz) <= rad+playerRadius { // 몸 반경까지 포함해 닿는다면
			ps = append(ps, p) // 목록에 넣습니다.
		}
	}
	for _, mb := range r.mobs { // 모든 몬스터를 살펴봅니다.
		if !mb.alive { // 죽은 몬스터는 제외합니다.
			continue // 건너뜁니다.
		}
		if dist2D(float64(mb.x), float64(mb.z), cx, cz) <= rad+float64(mb.radius) { // 몸 반경까지 포함해 닿는다면
			ms = append(ms, mb) // 목록에 넣습니다.
		}
	}
	return ps, ms // 두 목록을 돌려줍니다.
}

// ---------- 투사체 ----------

// 투사체 충돌 후보 1개의 양식입니다. (맞은 대상과 선분 위 위치)
type hitCand struct {
	t  float64 // 선분 위에서 닿은 위치(0~1)입니다. 작을수록 먼저 맞습니다.
	p  *Member // 맞은 플레이어입니다. (몬스터면 nil)
	mb *mob    // 맞은 몬스터입니다. (플레이어면 nil)
	id int64   // 대상 번호입니다. (중복 타격 방지용)
}

// 투사체를 1틱만큼 이동시키고 충돌(수호 구체 상쇄, 관통 포함)을 검사하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepProjectilesLocked() {
	alive := r.projectiles[:0]        // 살아남을 투사체를 모을 목록입니다.
	for _, p := range r.projectiles { // 모든 투사체를 처리합니다.
		oldX, oldZ := p.x, p.z // 이동 전 위치를 기억합니다.
		p.x += p.dx * p.step   // 방향 × 틱당 이동 거리만큼 이동합니다.
		p.z += p.dz * p.step   // 앞뒤도 이동합니다.
		p.traveled += p.step   // 날아간 거리를 누적합니다.

		absorbed := false             // 수호 구체에 막혔는지 나타냅니다.
		for _, o := range r.members { // [C09] 모든 사람의 구체를 확인합니다.
			if o.playerID == p.ownerID || o.isDead || o.cards[8] == 0 { // 쏜 본인이거나 죽었거나 C09 가 없다면
				continue // 건너뜁니다.
			}
			for _, pos := range orbPositions(o, r.tick) { // [14.5단계] 방 전체 틱 기준으로 이 사람의 구체 위치를 구합니다.
				if _, ok := segmentCircleHit(float64(oldX), float64(oldZ), float64(p.x), float64(p.z), pos[0], pos[1], orbRadius+float64(p.radius)); ok { // 투사체 경로가 구체와 닿는다면
					absorbed = true // 막혔다고 표시합니다.
					break           // 더 볼 필요가 없습니다.
				}
			}
			if absorbed { // 이미 막혔다면
				break // 더 볼 필요가 없습니다.
			}
		}
		if absorbed { // 막혔다면
			continue // 투사체는 소멸합니다.
		}

		cands := []hitCand{}          // 이번 틱에 닿은 후보 목록입니다.
		for _, m := range r.members { // 플레이어 후보를 모읍니다.
			if m.playerID == p.ownerID || m.isDead || p.hit[m.playerID] { // 쏜 본인/죽은 사람/이미 맞힌 사람이면
				continue // 건너뜁니다.
			}
			if t, ok := segmentCircleHit(float64(oldX), float64(oldZ), float64(p.x), float64(p.z), float64(m.x), float64(m.z), playerRadius+float64(p.radius)); ok { // 닿았다면
				cands = append(cands, hitCand{t: t, p: m, id: m.playerID}) // 후보에 넣습니다.
			}
		}
		if !p.hostile { // 플레이어 투사체만 몬스터를 맞힙니다.
			for _, mb := range r.mobs { // 몬스터 후보를 모읍니다.
				if !mb.alive || p.hit[mb.id] { // 죽었거나 이미 맞힌 몬스터면
					continue // 건너뜁니다.
				}
				if t, ok := segmentCircleHit(float64(oldX), float64(oldZ), float64(p.x), float64(p.z), float64(mb.x), float64(mb.z), float64(mb.radius)+float64(p.radius)); ok { // 닿았다면
					cands = append(cands, hitCand{t: t, mb: mb, id: mb.id}) // 후보에 넣습니다.
				}
			}
		}
		sort.Slice(cands, func(i, j int) bool { return cands[i].t < cands[j].t }) // 가까운(먼저 닿는) 순서로 정렬합니다.

		destroyed := false        // 투사체가 소멸했는지 나타냅니다.
		for _, c := range cands { // 먼저 닿은 순서대로 처리합니다.
			if p.hit == nil { // 맞힌 목록이 아직 없다면
				p.hit = map[int64]bool{} // 새로 만듭니다.
			}
			p.hit[c.id] = true // 이 대상은 이미 맞혔다고 기록합니다. (중복 타격 방지)
			if c.p != nil {    // 플레이어를 맞혔다면
				killerID := p.ownerID
				if p.hostile {
					killerID = 0
				}
				r.applyDamageLocked(c.p, p.damage, killerID) // 피해를 줍니다.
			} else { // 몬스터를 맞혔다면
				r.damageMobLocked(c.mb, p.damage, p.ownerID) // 피해를 줍니다.
			}
			if p.pierceLeft > 0 { // 관통 횟수가 제한되어 있다면
				p.pierceLeft--         // 1 줄입니다.
				if p.pierceLeft == 0 { // 다 썼다면
					destroyed = true // 소멸합니다.
					break            // 더 맞히지 않습니다.
				}
			}
		}
		if destroyed { // 소멸했다면
			continue // alive 에 넣지 않습니다.
		}
		if p.traveled >= p.maxRange || absF32(p.x) > mapLimitXF32 || absF32(p.z) > mapLimitZF32 { // 사거리나 맵 경계에 닿았다면
			continue // 소멸합니다.
		}
		alive = append(alive, p) // 아직 날아가는 중이므로 살려 둡니다.
	}
	r.projectiles = alive // 살아남은 투사체 목록으로 교체합니다.
}

// ---------- 스킬 카드 효과 (C05, C09, C10) ----------

// C09 수호 구체의 접촉 피해를 주는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepOrbsLocked() {
	for _, m := range r.members { // 모든 사람을 살펴봅니다.
		l := m.cards[8]         // C09 레벨입니다.
		if l == 0 || m.isDead { // 카드가 없거나 죽었다면
			continue // 건너뜁니다.
		}
		if m.orbReady == nil { // 대상별 쿨타임 표가 없다면
			m.orbReady = map[int64]uint32{} // 새로 만듭니다.
		}
		for _, pos := range orbPositions(m, r.tick) { // [14.5단계] 방 전체 틱 기준으로 구체마다 위치를 구합니다.
			for _, p := range r.members { // 다른 플레이어를 확인합니다.
				if p.playerID == m.playerID || p.isDead { // 본인이거나 죽었다면
					continue // 건너뜁니다.
				}
				if r.matchTick < m.orbReady[p.playerID] { // 이 대상은 아직 쿨타임이라면 (쿨타임은 매치 틱 기준입니다)
					continue // 건너뜁니다.
				}
				if dist2D(float64(p.x), float64(p.z), pos[0], pos[1]) <= orbRadius+playerRadius { // 구체와 닿았다면
					r.applyDamageLocked(p, float32(c09Damage[l-1]), m.playerID) // 접촉 피해를 줍니다.
					m.orbReady[p.playerID] = r.matchTick + orbHitCooldown       // 0.5초 쿨타임을 겁니다.
				}
			}
			for _, mb := range r.mobs { // 몬스터를 확인합니다.
				if !mb.alive || r.matchTick < m.orbReady[mb.id] { // 죽었거나 쿨타임이라면
					continue // 건너뜁니다.
				}
				if dist2D(float64(mb.x), float64(mb.z), pos[0], pos[1]) <= orbRadius+float64(mb.radius) { // 구체와 닿았다면
					r.damageMobLocked(mb, float32(c09Damage[l-1]), m.playerID) // 접촉 피해를 줍니다.
					m.orbReady[mb.id] = r.matchTick + orbHitCooldown           // 0.5초 쿨타임을 겁니다.
				}
			}
		}
	}
}

// C05 정전기 방출과 C10 유성 낙하(예약·폭발)를 처리하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepSkillsLocked() {
	for _, m := range r.members { // 모든 사람을 살펴봅니다.
		if m.isDead { // 죽은 사람은 스킬을 못 씁니다.
			continue // 건너뜁니다.
		}
		if l := m.cards[4]; l > 0 && r.matchTick >= m.nextZapTick { // [C05] 카드가 있고 발동 시간이 되었다면
			ps, ms := r.enemiesInRangeLocked(m.playerID, float64(m.x), float64(m.z), c05Radius[l-1]) // 반경 안의 적을 모읍니다.
			for _, p := range ps {                                                                   // 플레이어에게
				r.applyDamageLocked(p, float32(c05Damage[l-1]), m.playerID) // 고정 피해를 줍니다.
			}
			for _, mb := range ms { // 몬스터에게
				r.damageMobLocked(mb, float32(c05Damage[l-1]), m.playerID) // 고정 피해를 줍니다.
			}
			m.nextZapTick = r.matchTick + zapInterval // 다음 발동은 3초 뒤입니다.
		}
		if l := m.cards[9]; l > 0 && r.matchTick >= m.nextMeteorTick { // [C10] 카드가 있고 발동 시간이 되었다면
			ps, ms := r.enemiesInRangeLocked(m.playerID, float64(m.x), float64(m.z), meteorRange) // 반경 15m 안의 적을 모읍니다.
			total := len(ps) + len(ms)                                                            // 후보 수입니다.
			if total > 0 {                                                                        // 후보가 있다면
				pick := mrand.Intn(total) // 무작위로 하나를 고릅니다.
				var tx, tz float32        // 목표 위치입니다.
				if pick < len(ps) {       // 플레이어를 골랐다면
					tx, tz = ps[pick].x, ps[pick].z // 그 위치를 목표로 합니다.
				} else { // 몬스터를 골랐다면
					tx, tz = ms[pick-len(ps)].x, ms[pick-len(ps)].z // 그 위치를 목표로 합니다.
				}
				r.meteors = append(r.meteors, &meteor{
					x: tx, z: tz, // 폭발 위치입니다.
					at:      r.tick + meteorDelay,    // [14.5단계] 방 전체 틱 기준으로 1.5초(30틱) 뒤에 터집니다.
					ownerID: m.playerID,              // 발동한 사람입니다.
					damage:  float32(c10Damage[l-1]), // 폭발 피해입니다.
					radius:  meteorRadius,            // 폭발 반경입니다.
				})
			}
			m.nextMeteorTick = r.matchTick + meteorInterval // 다음 발동은 5초 뒤입니다. (발동 간격은 매치 틱 기준입니다)
		}
	}
	remaining := r.meteors[:0]     // 아직 안 터진 유성 목록입니다.
	for _, mt := range r.meteors { // 예약된 유성을 확인합니다.
		if r.tick < mt.at { // [14.5단계] 아직 터질 방 전체 틱이 아니라면
			remaining = append(remaining, mt) // 남깁니다.
			continue                          // 다음으로 넘어갑니다.
		}
		if mt.hostile { // [19.1단계] 보스 유성은 플레이어에게만 피해를 줍니다.
			for _, p := range r.members {
				if p.isDead {
					continue
				}
				if dist2D(float64(p.x), float64(p.z), float64(mt.x), float64(mt.z)) <= float64(mt.radius)+playerRadius {
					r.applyDamageLocked(p, mt.damage, 0)
				}
			}
			continue
		}
		ps, ms := r.enemiesInRangeLocked(mt.ownerID, float64(mt.x), float64(mt.z), float64(mt.radius)) // 폭발 반경 안의 적을 모읍니다.
		for _, p := range ps {                                                                         // 플레이어에게
			r.applyDamageLocked(p, mt.damage, mt.ownerID) // 광역 피해를 줍니다.
		}
		for _, mb := range ms { // 몬스터에게
			r.damageMobLocked(mb, mt.damage, mt.ownerID) // 광역 피해를 줍니다.
		}
	}
	r.meteors = remaining // 안 터진 유성만 남깁니다.
}

// ---------- 몬스터 소환·AI ----------

// 새 몬스터를 만들어 돌려주는 함수입니다.
func (r *Room) newMobLocked(kind int, x, z float32, hp, radius float32) *mob {
	r.nextMobID++ // 새 몬스터 번호를 만듭니다.
	return &mob{
		id: mobIDBase + r.nextMobID, kind: kind, // 번호와 종류입니다.
		x: x, z: z, homeX: x, homeZ: z, // 현재 위치와 복귀 위치입니다.
		hp: hp, maxHP: hp, radius: radius, alive: true, // 체력, 반경, 생존 상태입니다.
	}
}

// 상자·드론을 배치하는 함수입니다. (매치 시작 때 1번 호출, 모드별 초기 안전 구역 및 배치 규칙을 반영합니다)
func (r *Room) spawnMobsLocked() {
	spec := getGameModeSpec(r.mode)
	r.mobs = r.mobs[:0] // 기존 몬스터를 비웁니다.
	if spec.spawnBoxes {
		for _, s := range boxSpots { // 상자 위치마다
			if absF32(s[0]) > spec.initBoundX-1.0 || absF32(s[1]) > spec.initBoundZ-1.0 {
				continue // 스피드 듀얼 등 축소 자기장 밖 상자는 배치하지 않습니다.
			}
			r.mobs = append(r.mobs, r.newMobLocked(mobBox, s[0], s[1], boxHP, boxRadius)) // 상자를 만듭니다.
		}
	}
	if spec.spawnDrones {
		for _, s := range droneSpots { // 드론 위치마다
			if absF32(s[0]) > spec.initBoundX-1.0 || absF32(s[1]) > spec.initBoundZ-1.0 {
				continue
			}
			r.mobs = append(r.mobs, r.newMobLocked(mobDrone, s[0], s[1], droneHP, droneRadius)) // 드론을 만듭니다.
		}
	}
}

// 보스 이동·돌진 도착 좌표를 리시 반경(bossLeash) 및 맵 경계 안으로 클램프하는 함수입니다.
func clampBossPoint(x, z float32) (float32, float32) {
	d := math.Hypot(float64(x), float64(z))
	if d > bossLeash {
		scale := bossLeash / d
		x = float32(float64(x) * scale)
		z = float32(float64(z) * scale)
	}
	x = clampF32(x, mapLimitXF32-bossRadius)
	z = clampF32(z, mapLimitZF32-bossRadius)
	return x, z
}

// 플레이어를 (fromX, fromZ) 반대 방향으로 dist 만큼 밀어내고 맵 경계 안으로 클램프하는 함수입니다.
func knockbackPlayer(p *Member, fromX, fromZ, fallbackDX, fallbackDZ, dist float32) {
	dx := float64(p.x - fromX)
	dz := float64(p.z - fromZ)
	d := math.Hypot(dx, dz)
	if d < 1e-6 {
		dx, dz = float64(fallbackDX), float64(fallbackDZ)
		d = math.Hypot(dx, dz)
	}
	if d < 1e-6 {
		return
	}
	p.x = clampF32(p.x+float32(dx/d)*dist, mapLimitXF32)
	p.z = clampF32(p.z+float32(dz/d)*dist, mapLimitZF32)
}

// 보스가 target 방향으로 부채꼴 레이저 탄막을 발사하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) bossFireSpreadLocked(b *mob, target *Member, spreadCd uint32) {
	n := bossSpreadCount
	if b.enraged {
		n = bossRageSpreadCount
	}
	b.nextSpread = r.matchTick + spreadCd
	if len(r.projectiles)+n > maxProjectiles {
		return
	}
	dx := float64(target.x - b.x)
	dz := float64(target.z - b.z)
	length := math.Hypot(dx, dz)
	if length < 1e-6 {
		return
	}
	dx /= length
	dz /= length
	step := float32(bossBulletSpeed * fixedDeltaTime)
	for i := 0; i < n; i++ {
		ang := -bossSpreadHalfAngle + 2*bossSpreadHalfAngle*float64(i)/float64(n-1)
		cs, sn := math.Cos(ang), math.Sin(ang)
		rx := dx*cs - dz*sn
		rz := dx*sn + dz*cs
		r.nextProjID++
		r.projectiles = append(r.projectiles, &projectile{
			id:         r.nextProjID,
			ownerID:    b.id,
			hostile:    true,
			x:          b.x,
			z:          b.z,
			dx:         float32(rx),
			dz:         float32(rz),
			step:       step,
			maxRange:   bossBulletRange,
			radius:     bossBulletRadius,
			damage:     bossBulletDamage,
			pierceLeft: 1,
		})
	}
	r.dirty = true
}

// 보스가 target 방향으로 돌진 전조 상태를 시작하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) bossStartTelegraphLocked(b *mob, target *Member, dist float64, dashCd uint32) bool {
	dx := float64(target.x - b.x)
	dz := float64(target.z - b.z)
	d := math.Hypot(dx, dz)
	if d < 1e-6 {
		return false
	}
	dashLen := dist + 2.0
	if dashLen > bossDashMaxDist {
		dashLen = bossDashMaxDist
	}
	tx, tz := clampBossPoint(b.x+float32(dx/d*dashLen), b.z+float32(dz/d*dashLen))
	cdx, cdz := float64(tx-b.x), float64(tz-b.z)
	cd := math.Hypot(cdx, cdz)
	if cd < 1e-6 {
		b.nextDash = r.matchTick + dashCd/4
		return false
	}
	b.dashDirX = float32(cdx / cd)
	b.dashDirZ = float32(cdz / cd)
	b.dashTargetX = tx
	b.dashTargetZ = tz
	b.dashHit = nil
	b.bossState = bossStateTelegraph
	b.stateUntil = r.matchTick + bossTelegraphTicks
	r.dirty = true
	return true
}

// 보스 돌진 상태를 1틱 진행하고 경로상 플레이어에게 피해 및 넉백을 주는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) bossStepDashLocked(b *mob, dashCd uint32) {
	oldX, oldZ := b.x, b.z
	step := float32(bossDashSpeed * fixedDeltaTime)
	moveToward(&b.x, &b.z, b.dashTargetX, b.dashTargetZ, step)
	if b.dashHit == nil {
		b.dashHit = map[int64]bool{}
	}
	for _, p := range r.members {
		if p.isDead || b.dashHit[p.playerID] {
			continue
		}
		if _, hit := segmentCircleHit(float64(oldX), float64(oldZ), float64(b.x), float64(b.z), float64(p.x), float64(p.z), bossRadius+playerRadius); hit {
			b.dashHit[p.playerID] = true
			r.applyDamageLocked(p, bossDashDamage, 0)
			knockbackPlayer(p, b.x, b.z, b.dashDirX, b.dashDirZ, bossDashKnockback)
		}
	}
	r.dirty = true
	rem := dist2D(float64(b.x), float64(b.z), float64(b.dashTargetX), float64(b.dashTargetZ))
	if rem < 1e-4 || r.matchTick >= b.stateUntil {
		b.bossState = bossStateIdle
		b.stateUntil = 0
		b.nextDash = r.matchTick + dashCd
		b.recoverUntil = r.matchTick + bossDashRecover
		b.dashHit = nil
	}
}

// 보스가 리시 반경 내 가장 가까운 플레이어 위치에 유성 낙하를 예약하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) bossCastMeteorLocked(b *mob, meteorCd uint32) {
	type candDist struct {
		p *Member
		d float64
	}
	var cands []candDist
	for _, p := range r.members {
		if p.isDead {
			continue
		}
		if dist2D(float64(p.x), float64(p.z), 0, 0) > bossLeash {
			continue
		}
		d := dist2D(float64(p.x), float64(p.z), float64(b.x), float64(b.z))
		cands = append(cands, candDist{p: p, d: d})
	}
	if len(cands) == 0 {
		return
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].d < cands[j].d })
	count := bossMeteorCount
	if b.enraged {
		count = bossRageMeteorCount
	}
	if len(cands) < count {
		count = len(cands)
	}
	for i := 0; i < count; i++ {
		r.meteors = append(r.meteors, &meteor{
			x:       cands[i].p.x,
			z:       cands[i].p.z,
			at:      r.tick + bossMeteorDelay,
			ownerID: b.id,
			damage:  bossMeteorDamage,
			radius:  bossMeteorRadius,
			hostile: true,
		})
	}
	b.nextMeteor = r.matchTick + meteorCd
	r.dirty = true
}

// 아레나 워든이 한 틱 동안 행동하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepBossLocked(b *mob) {
	speed := float32(bossSpeed)         // 기본 속도입니다.
	slamCd := uint32(bossSlamTicks)     // 기본 강타 주기입니다.
	spreadCd := uint32(bossSpreadTicks) // 기본 탄막 주기입니다.
	dashCd := uint32(bossDashTicks)     // 기본 돌진 주기입니다.
	meteorCd := uint32(bossMeteorTicks) // 기본 유성 주기입니다.
	if b.enraged {                      // 광폭화 상태라면
		speed = bossRageSpeed          // 속도가 빨라집니다.
		slamCd = bossRageTicks         // 강타 주기가 짧아집니다.
		spreadCd = bossRageSpreadTicks // 탄막 주기가 짧아집니다.
		dashCd = bossRageDashTicks     // 돌진 주기가 짧아집니다.
		meteorCd = bossRageMeteorTicks // 유성 주기가 짧아집니다.
	}

	if b.bossState == bossStateDash { // 돌진 중이면 돌진 스텝만 실행합니다.
		r.bossStepDashLocked(b, dashCd)
		return
	}
	if b.bossState == bossStateTelegraph { // 돌진 전조 중이면 정지하고 타이머를 확인합니다.
		if r.matchTick >= b.stateUntil {
			d := dist2D(float64(b.x), float64(b.z), float64(b.dashTargetX), float64(b.dashTargetZ))
			dashTicks := uint32(math.Ceil(d/(bossDashSpeed*fixedDeltaTime))) + 2
			b.bossState = bossStateDash
			b.stateUntil = r.matchTick + dashTicks
			b.dashHit = nil
			r.dirty = true
		}
		return
	}
	if r.matchTick < b.recoverUntil { // 돌진 종료 후 경직 중이면 대기합니다.
		return
	}

	step := speed * fixedDeltaTime // 한 틱에 움직일 거리입니다.

	var target *Member            // 추격할 대상입니다.
	best := math.MaxFloat64       // 지금까지 찾은 가장 가까운 거리입니다.
	for _, p := range r.members { // 모든 사람을 살펴봅니다.
		if p.isDead { // 죽은 사람은 제외합니다.
			continue // 건너뜁니다.
		}
		if dist2D(float64(p.x), float64(p.z), 0, 0) > bossLeash { // 중앙 기준 8m 밖이라면
			continue // 추격 대상이 아닙니다.
		}
		d := dist2D(float64(p.x), float64(p.z), float64(b.x), float64(b.z)) // 보스까지의 거리입니다.
		if d < best {                                                       // 가장 가깝다면
			best = d   // 거리를 갱신합니다.
			target = p // 대상을 갱신합니다.
		}
	}
	if target == nil { // 추격할 대상이 없다면
		moveToward(&b.x, &b.z, 0, 0, step) // 중앙 (0, 0) 으로 복귀합니다.
		return                             // 끝냅니다.
	}

	// 우선순위: 강타 -> 돌진 전조 -> 유성 낙하 -> 부채꼴 탄막
	if best <= bossReach+0.01 && r.matchTick >= b.nextAtk { // 공격 거리에 있고 쿨타임이 끝났다면
		for _, p := range r.members { // [근접 강타] 모든 사람을 살펴봅니다.
			if p.isDead { // 죽은 사람은 제외합니다.
				continue // 건너뜁니다.
			}
			if dist2D(float64(p.x), float64(p.z), float64(b.x), float64(b.z)) <= bossSlamRadius { // 강타 반경 안이라면
				r.applyDamageLocked(p, bossSlamDamage, 0) // 피해 30 을 줍니다. (처치 주체는 없음)
			}
		}
		b.nextAtk = r.matchTick + slamCd // 다음 강타 가능 틱을 정합니다.
	} else if best >= bossDashMinDist && r.matchTick >= b.nextDash {
		if r.bossStartTelegraphLocked(b, target, best, dashCd) {
			return
		}
	} else if r.matchTick >= b.nextMeteor {
		r.bossCastMeteorLocked(b, meteorCd)
	} else if best >= bossReach && best <= bossLeash && r.matchTick >= b.nextSpread {
		r.bossFireSpreadLocked(b, target, spreadCd)
	}

	if best > bossReach+0.01 { // 아직 공격 거리 밖이라면
		move := step                        // 이동할 거리입니다.
		if float64(move) > best-bossReach { // 한 걸음에 공격 거리 안으로 들어온다면
			move = float32(best - bossReach) // 공격 거리에서 멈추도록 줄입니다.
		}
		moveToward(&b.x, &b.z, target.x, target.z, move) // 대상 쪽으로 이동합니다.
	}
}

// 경비 드론이 한 틱 동안 행동하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepDroneLocked(d *mob) {
	if d.fuseAt != 0 { // 자폭 타이머가 돌고 있다면
		if r.matchTick >= d.fuseAt { // 폭발할 시간이 되었다면
			for _, p := range r.members { // 모든 사람을 살펴봅니다.
				if p.isDead { // 죽은 사람은 제외합니다.
					continue // 건너뜁니다.
				}
				if dist2D(float64(p.x), float64(p.z), float64(d.x), float64(d.z)) <= droneBlastRadius { // 폭발 반경 안이라면
					r.applyDamageLocked(p, droneBlastDamage, 0) // 피해 20 을 줍니다.
				}
			}
			d.fuseAt = 0          // 타이머를 끕니다.
			r.killMobLocked(d, 0) // 드론은 파괴되고 보석 3개를 떨어뜨립니다. (킬 보상 없음)
		}
		return // 타이머 중에는 움직이지 않습니다.
	}
	var target *Member            // 추격할 대상입니다.
	best := math.MaxFloat64       // 지금까지 찾은 가장 가까운 거리입니다.
	for _, p := range r.members { // 모든 사람을 살펴봅니다.
		if p.isDead { // 죽은 사람은 제외합니다.
			continue // 건너뜁니다.
		}
		if dist2D(float64(p.x), float64(p.z), float64(d.homeX), float64(d.homeZ)) > droneAggroRadius { // 스폰 지점 기준 6m 밖이라면
			continue // 감지하지 못합니다.
		}
		dd := dist2D(float64(p.x), float64(p.z), float64(d.x), float64(d.z)) // 드론까지의 거리입니다.
		if dd < best {                                                       // 가장 가깝다면
			best = dd  // 거리를 갱신합니다.
			target = p // 대상을 갱신합니다.
		}
	}
	if target == nil { // 감지한 대상이 없다면
		moveToward(&d.x, &d.z, d.homeX, d.homeZ, droneSpeed*fixedDeltaTime) // 스폰 지점으로 복귀합니다.
		return                                                              // 끝냅니다.
	}
	if best <= droneFuseRange { // 1.5m 이내로 접근했다면
		d.fuseAt = r.matchTick + droneFuseTicks // 1초 뒤 자폭하도록 타이머를 켭니다.
		return                                  // 끝냅니다.
	}
	moveToward(&d.x, &d.z, target.x, target.z, droneSpeed*fixedDeltaTime) // 대상을 추격합니다.
}

// 몬스터 전체를 한 틱 진행시키는 함수입니다. (리스폰, 보스 소환, AI) (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepMobsLocked() {
	spec := getGameModeSpec(r.mode)
	if spec.spawnBoss && !r.bossSpawned && r.matchTick >= spec.phase1EndTick { // Phase 2 진입 시 보스 소환
		r.bossSpawned = true // 소환했다고 표시합니다.
		boss := r.newMobLocked(mobBoss, 0, 0, bossHP, bossRadius)
		boss.nextSpread = r.matchTick + bossInitSpreadDelay
		boss.nextDash = r.matchTick + bossInitDashDelay
		boss.nextMeteor = r.matchTick + bossInitMeteorDelay
		r.mobs = append(r.mobs, boss)            // 맵 중앙 (0, 0) 에 보스를 소환합니다.
		log.Printf("[보스] 방 %d 아레나 워든 등장!", r.id) // 기록을 남깁니다.
	}
	for _, mb := range r.mobs { // 모든 몬스터를 살펴봅니다.
		if !mb.alive { // 죽은 몬스터라면
			if mb.kind != mobBoss && r.matchTick >= mb.respawnAt { // 상자·드론이고 리스폰 시간이 되었다면
				mb.alive = true                 // 되살립니다.
				mb.hp = mb.maxHP                // 체력을 채웁니다.
				mb.x, mb.z = mb.homeX, mb.homeZ // 원래 자리에 놓습니다.
				mb.fuseAt = 0                   // 자폭 타이머를 지웁니다.
			}
			continue // 죽은 동안에는 행동하지 않습니다.
		}
		switch mb.kind { // 종류별로 행동합니다.
		case mobDrone:
			r.stepDroneLocked(mb) // 드론 AI 를 실행합니다.
		case mobBoss:
			r.stepBossLocked(mb) // 보스 AI 를 실행합니다.
		}
	}
}

// ---------- 플레이어 이동 / 자기장 / 부활 ----------

// 방의 모든 플레이어의 "이동 입력 1개"를 처리하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
// 죽었거나 매치가 끝난 사람도 입력 번호는 처리하지만 위치는 움직이지 않습니다.
func (r *Room) stepPlayersLocked() {
	for _, m := range r.members { // 모든 사람을 돌아봅니다.
		if m.client == nil { // 연결이 끊겨 재접속을 기다리는 사람이라면
			m.inputQueue = m.inputQueue[:0] // 쌓인 입력을 버리고
			continue                        // 제자리에 둔 채 넘어갑니다.
		}
		if len(m.inputQueue) == 0 { // 처리할 입력이 없다면
			continue // 이번 틱에는 이동하지 않습니다.
		}
		in := m.inputQueue[0]                             // 맨 앞 입력 1개를 꺼냅니다.
		copy(m.inputQueue, m.inputQueue[1:])              // 나머지를 한 칸씩 당깁니다.
		m.inputQueue = m.inputQueue[:len(m.inputQueue)-1] // 줄 길이를 1 줄입니다.

		canMove := !m.isDead && !r.ended         // 살아 있고 매치가 안 끝났을 때만 움직일 수 있습니다.
		if canMove && (in.x != 0 || in.z != 0) { // 움직일 수 있고 방향이 있다면
			step := moveStepPerTick * m.moveMult(r.matchTick) // 이번 틱 이동량입니다. (기본 0.25m × 속도 배율)
			m.x = clampF32(m.x+in.x*step, mapLimitXF32)       // 좌우 위치를 갱신합니다.
			m.z = clampF32(m.z+in.z*step, mapLimitZF32)       // 앞뒤 위치를 갱신합니다.
		}
		m.processedSeq = in.seq // 위치를 바꾼 순간에 "여기까지 처리했다"는 번호를 같이 기록합니다.
		r.dirty = true          // 방송하라고 표시합니다.
	}
}

// [30단계] 빈 슬롯을 음수 ID(-1, -2, ...) 서버 권위 AI 봇으로 채우는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) fillBotsLocked() int {
	spec := getGameModeSpec(r.mode)
	if len(r.members) >= spec.maxPlayers {
		return 0
	}
	var used [maxRoomPlayers]bool
	for _, mm := range r.members {
		if mm.spawnIndex >= 0 && mm.spawnIndex < maxRoomPlayers {
			used[mm.spawnIndex] = true
		}
	}
	added := 0
	for len(r.members) < spec.maxPlayers {
		idx := 0
		for idx < spec.maxPlayers-1 && used[idx] {
			idx++
		}
		used[idx] = true
		r.nextBotID--
		botID := r.nextBotID
		sp := spawnPointForMode(r.mode, idx)
		strafe := float32(1.0)
		if (-botID)%2 == 0 {
			strafe = -1.0
		}
		bot := &Member{
			playerID:       botID,
			isBot:          true,
			client:         nil,
			x:              sp[0],
			y:              0,
			z:              sp[1],
			spawnIndex:     idx,
			hp:             playerMaxHP,
			respawnsLeft:   spec.maxRespawns,
			level:          1,
			nextExp:        baseNextExp,
			botStrafeSign:  strafe,
			botStrafeUntil: 40 + uint32((-botID)*13%40),
		}
		r.members[botID] = bot
		added++
		enter := marshalServerMessage(&ServerMessage{
			Payload: &ServerMessage_Enter{Enter: &PlayerEnter{
				PlayerId: bot.playerID,
				Position: &Vector3{X: bot.x, Y: bot.y, Z: bot.z},
			}},
		})
		if enter != nil {
			r.broadcastLocked(enter, botID)
		}
	}
	if added > 0 {
		r.dirty = true
		log.Printf("[AI 봇] 방 %d(%s) AI 봇 %d기 충원 완료 (총 %d/%d명)", r.id, spec.name, added, len(r.members), spec.maxPlayers)
	}
	return added
}

// [30단계] 서버 권위 AI 봇들의 20Hz 이동·파밍·교전·자동 카드 선택을 수행하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepBotsLocked() {
	if !r.started || r.ended {
		return
	}
	spec := getGameModeSpec(r.mode)
	bx, bz := safeBoundsForModeTick(spec, r.matchTick)

	for _, m := range r.members {
		if !m.isBot || m.isDead {
			continue
		}

		// 1) 레벨업 카드 대기 중이면 즉시 0번 카드를 선택해 성장합니다.
		if len(m.pending) > 0 {
			r.applyCardLocked(m, 0)
		}

		// 2) 가장 가까운 살아 있는 적(실유저/다른 봇)을 탐색합니다.
		var enemy *Member
		enemyDist := math.MaxFloat64
		for _, o := range r.members {
			if o == m || o.isDead {
				continue
			}
			d := dist2D(float64(o.x), float64(o.z), float64(m.x), float64(m.z))
			if d < enemyDist {
				enemyDist = d
				enemy = o
			}
		}

		// 3) 주변 경험치 보석과 파괴 가능한 몬스터(캡슐/드론)를 탐색합니다.
		var nearGem *gem
		gemDist := 10.0
		for _, g := range r.gems {
			if absF32(g.x) > bx-1.5 || absF32(g.z) > bz-1.5 {
				continue
			}
			d := dist2D(float64(g.x), float64(g.z), float64(m.x), float64(m.z))
			if d < gemDist {
				gemDist = d
				nearGem = g
			}
		}

		var nearMob *mob
		mobDist := 11.0
		for _, mb := range r.mobs {
			if !mb.alive {
				continue
			}
			if absF32(mb.x) > bx-1.0 || absF32(mb.z) > bz-1.0 {
				continue
			}
			d := dist2D(float64(mb.x), float64(mb.z), float64(m.x), float64(m.z))
			if d < mobDist {
				mobDist = d
				nearMob = mb
			}
		}

		// 4) 이동 방향 결정: 안전 구역 복귀 > 적 교전 거리 유지/선회 > 보석 파밍 > 몹 접근 > 안전 구역 순찰
		var dirX, dirZ float64
		marginX := bx - 2.0
		marginZ := bz - 2.0
		if marginX < 1.0 {
			marginX = bx * 0.5
		}
		if marginZ < 1.0 {
			marginZ = bz * 0.5
		}

		if absF32(m.x) > marginX || absF32(m.z) > marginZ {
			// 자기장 가장자리·외부라면 중앙 쪽으로 즉시 복귀합니다.
			dirX = -float64(m.x)
			dirZ = -float64(m.z)
		} else if enemy != nil && enemyDist <= 18.0 {
			if r.matchTick >= m.botStrafeUntil {
				if m.botStrafeSign >= 0 {
					m.botStrafeSign = -1.0
				} else {
					m.botStrafeSign = 1.0
				}
				m.botStrafeUntil = r.matchTick + uint32(35+mrand.Intn(45))
			}
			toX := float64(enemy.x - m.x)
			toZ := float64(enemy.z - m.z)
			if enemyDist > 1e-4 {
				nx := toX / enemyDist
				nz := toZ / enemyDist
				sx := -nz * float64(m.botStrafeSign)
				sz := nx * float64(m.botStrafeSign)
				if enemyDist > 9.0 {
					dirX = nx*0.85 + sx*0.35
					dirZ = nz*0.85 + sz*0.35
				} else if enemyDist < 5.0 {
					dirX = -nx*0.65 + sx*0.75
					dirZ = -nz*0.65 + sz*0.75
				} else {
					dirX = sx
					dirZ = sz
				}
			}
		} else if nearGem != nil {
			dirX = float64(nearGem.x - m.x)
			dirZ = float64(nearGem.z - m.z)
		} else if nearMob != nil && mobDist > 4.5 {
			dirX = float64(nearMob.x - m.x)
			dirZ = float64(nearMob.z - m.z)
		} else {
			roamDist := dist2D(float64(m.x), float64(m.z), float64(m.botRoamX), float64(m.botRoamZ))
			if r.matchTick >= m.botRoamUntil || roamDist < 2.0 || absF32(m.botRoamX) > marginX || absF32(m.botRoamZ) > marginZ {
				m.botRoamX = (mrand.Float32()*2 - 1) * marginX * 0.85
				m.botRoamZ = (mrand.Float32()*2 - 1) * marginZ * 0.85
				m.botRoamUntil = r.matchTick + uint32(55+mrand.Intn(55))
			}
			dirX = float64(m.botRoamX - m.x)
			dirZ = float64(m.botRoamZ - m.z)
		}

		if dLen := math.Hypot(dirX, dirZ); dLen > 1e-4 {
			// AI 봇 이동 속도는 실유저 기본 속도의 88%로 조절해 자연스럽고 공정한 교전을 만듭니다.
			step := moveStepPerTick * m.moveMult(r.matchTick) * 0.88
			m.x = clampF32(m.x+float32(dirX/dLen)*step, mapLimitXF32)
			m.z = clampF32(m.z+float32(dirZ/dLen)*step, mapLimitZF32)
			r.dirty = true
		}

		// 5) 사격 판단: 사거리 내 적 우선, 없으면 몬스터를 향해 약간의 인간적인 오차를 두고 발사합니다.
		if r.matchTick >= m.attackReadyTick {
			var aimX, aimZ float64
			shouldShoot := false
			if enemy != nil && enemyDist <= 14.0 {
				aimX = float64(enemy.x - m.x)
				aimZ = float64(enemy.z - m.z)
				shouldShoot = true
			} else if nearMob != nil && mobDist <= 11.0 {
				aimX = float64(nearMob.x - m.x)
				aimZ = float64(nearMob.z - m.z)
				shouldShoot = true
			}
			if shouldShoot {
				spread := (mrand.Float64()*2.0 - 1.0) * 0.11 // 약 ±6도 자연 조준 오차
				cs, sn := math.Cos(spread), math.Sin(spread)
				rx := aimX*cs - aimZ*sn
				rz := aimX*sn + aimZ*cs
				if r.fireAttackLocked(m, rx, rz, false) {
					// 봇 연사 템포를 실유저보다 살짝 여유 있게(+3~6틱) 유지합니다.
					m.attackReadyTick += uint32(3 + mrand.Intn(4))
				}
			}
		}
	}
}

// 자기장 밖에 있는 사람에게 주기적으로 피해를 주는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepZoneLocked() {
	if r.matchTick%zoneDamageIntervalTicks != 0 { // 피해 간격(1초)이 아니라면
		return // 이번 틱에는 피해가 없습니다.
	}
	spec := getGameModeSpec(r.mode)
	bx, bz := safeBoundsForModeTick(spec, r.matchTick) // 지금 가로·세로 안전 구역 반변 길이입니다.
	dmg := float32(zoneDamagePhase12)                  // 기본 피해입니다.
	if phaseForModeTick(spec, r.matchTick) == 3 {      // Phase 3 라면
		dmg = zoneDamagePhase3 // 피해가 2배입니다.
	}
	for _, m := range r.members { // 모든 사람을 검사합니다.
		if m.isDead { // 죽은 사람이라면
			continue // 건너뜁니다.
		}
		if math.Abs(float64(m.x)) > float64(bx) || math.Abs(float64(m.z)) > float64(bz) { // 안전 구역 밖이라면
			r.applyDamageLocked(m, dmg, 0) // 쏜 사람 없이 피해를 줍니다.
		}
	}
}

// 현재 안전 구역 안에 있는 스폰 포인트 중 하나를 무작위로 고르는 함수입니다. 없으면 맵 중앙입니다.
func (r *Room) pickRespawnLocked() (float32, float32) {
	spec := getGameModeSpec(r.mode)
	bx, bz := safeBoundsForModeTick(spec, r.matchTick) // 지금 가로·세로 안전 구역 반변 길이입니다.
	candidates := make([]int, 0, maxRoomPlayers)       // 후보 번호 목록입니다.
	for i, sp := range spawnPoints {                   // 모든 스폰 포인트를 살펴봅니다.
		if absF32(sp[0]) <= bx && absF32(sp[1]) <= bz { // 안전 구역 안이라면
			candidates = append(candidates, i) // 후보에 넣습니다.
		}
	}
	if len(candidates) == 0 { // 후보가 없다면
		return 0, 0 // 맵 중앙에서 부활합니다.
	}
	idx := candidates[mrand.Intn(len(candidates))]  // 후보 중 하나를 무작위로 고릅니다.
	return spawnPoints[idx][0], spawnPoints[idx][1] // 그 위치를 돌려줍니다.
}

// 부활 시간이 된 사람을 되살리는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepRespawnLocked() {
	for _, m := range r.members { // 모든 사람을 검사합니다.
		if m.isDead && !m.eliminated && r.matchTick >= m.respawnAtTick { // 죽었고 탈락이 아니며 부활 시각이 되었다면
			m.x, m.z = r.pickRespawnLocked()                     // 부활 위치를 골라 옮깁니다.
			m.hp = playerMaxHP                                   // 체력을 100% 로 채웁니다.
			m.isDead = false                                     // 되살아납니다.
			if len(m.pending) > 0 {                              // 사망 전에 미처 고르지 못한 카드 선택지가 있다면
				m.pendingUntil = r.matchTick + choiceTimeout // 부활 시점부터 선택 제한시간을 다시 부여하고
				r.sendChoicesLocked(m)                       // 클라이언트에 선택 팝업을 안전하게 다시 전송합니다.
			}
			log.Printf("[전투] 방 %d 플레이어 %d 부활", r.id, m.playerID) // 기록을 남깁니다.
		}
	}
}

// ---------- 매치 시작 / 종료 / 한 틱 진행 ----------

// 매치를 시작하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) startMatchLocked() {
	spec := getGameModeSpec(r.mode)
	if r.botFillEnabled && spec.fillBotsOnStart && len(r.members) < spec.maxPlayers {
		r.fillBotsLocked()
	}
	r.started = true                  // 매치 시작 표시를 켭니다.
	r.matchID = generateMatchID(r.id) // [25단계] 이번 매치 고유 ID 를 발급합니다.
	r.settlementStarted = false       // [25단계] 정산 가드를 초기화합니다.
	r.matchTick = 0                   // 매치 틱을 0 으로 시작합니다.
	r.startPlayers = len(r.members)   // 시작 인원을 기록합니다.
	r.departed = nil                  // 이전 이탈 기록을 비웁니다.
	for _, m := range r.members {     // 모든 사람을 초기 상태로 만듭니다.
		m.hp = playerMaxHP                   // 체력을 가득 채웁니다.
		m.isDead = false                     // 생존 상태입니다.
		m.eliminated = false                 // 탈락이 아닙니다.
		m.respawnsLeft = spec.maxRespawns    // 모드별 부활 횟수를 채웁니다.
		m.kills = 0                          // 킬 수를 0 으로 합니다.
		m.attackReadyTick = 0                // 바로 공격할 수 있게 합니다.
		m.level = 1                          // 레벨 1 에서 시작합니다.
		m.exp = 0                            // 경험치 0 입니다.
		m.nextExp = baseNextExp              // 다음 레벨 필요 경험치 100 입니다.
		m.cards = [numCards]int{}            // 카드를 모두 비웁니다.
		m.pending = nil                      // 선택 대기를 비웁니다.
		m.levelUpQueue = 0                   // 쌓인 레벨업을 비웁니다.
		m.buffUntilTick = 0                  // 버프를 끕니다.
		m.nextZapTick = 0                    // C05 타이머를 비웁니다.
		m.nextMeteorTick = 0                 // C10 타이머를 비웁니다.
		m.orbReady = nil                     // C09 쿨타임 표를 비웁니다.
		sp := spawnPointForMode(r.mode, m.spawnIndex)
		m.x = sp[0]                          // 모드별 스폰 포인트로 옮깁니다.
		m.z = sp[1]                          // 앞뒤 위치도 옮깁니다.
	}
	r.projectiles = r.projectiles[:0] // 투사체를 비웁니다.
	r.gems = r.gems[:0]               // 보석을 비웁니다.
	r.meteors = r.meteors[:0]         // 유성 예약을 비웁니다.
	r.bossSpawned = false             // 보스를 아직 소환하지 않은 상태로 합니다.
	r.spawnMobsLocked()               // 모드 규칙에 맞춰 상자·드론을 배치합니다.
	r.dirty = true                    // 방송하라고 표시합니다.
	log.Printf("[매치] 방 %d(%s) 매치 시작! (총 %d명, 실유저 %d명)", r.id, spec.name, r.startPlayers, r.connectedCountLocked())
}

// 매치 종료 조건을 검사하고, 끝났다면 MatchEnd 를 방송하고 보상 정산을 시작하는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) checkMatchEndLocked() {
	if r.ended {
		return // 이미 종료 처리된 매치는 다시 종료/정산하지 않습니다.
	}
	spec := getGameModeSpec(r.mode)
	contenders := 0               // 아직 탈락하지 않은 사람(봇 포함) 수입니다.
	var last *Member              // 마지막으로 확인한 생존 후보입니다.
	for _, m := range r.members { // 모든 사람을 살펴봅니다.
		if !m.eliminated { // 영구 탈락이 아니라면
			contenders++ // 생존 후보로 셉니다. (부활 대기 중인 사람도 포함)
			last = m     // 기억해 둡니다.
		}
	}
	timeUp := r.matchTick >= spec.durationTicks            // 모드별 제한 시간이 지났는지 확인합니다.
	lastStanding := r.startPlayers >= 2 && contenders <= 1 // 2명 이상으로 시작했고 생존 후보가 1명 이하인지 확인합니다.
	practiceHumanOut := r.mode == GameMode_GAME_MODE_BOT_PRACTICE && !r.hasAliveHumanContenderLocked()
	if !timeUp && !lastStanding && !practiceHumanOut {
		return // 매치를 계속합니다.
	}
	if r.matchID == "" {
		r.matchID = generateMatchID(r.id)
	}
	var winner int64                    // 우승자 번호입니다. (가려지지 않으면 0)
	if contenders == 1 && last != nil { // 생존 후보가 정확히 1명이라면
		winner = last.playerID // 그 사람이 우승자입니다.
	}
	nowSec := r.matchTimeLocked() // 지금 매치 시각(초)입니다.
	type rankRow struct {
		playerID    int64
		surviveTime float32
		kills       int32
	}
	rows := make([]rankRow, 0, len(r.members)+len(r.departed)) // 현재 방 멤버 + 중도 이탈자 기록을 모두 합칩니다.
	targets := make(map[int64]*Client, len(r.members))         // 정산 완료 후 개인 푸시를 받을 접속자 스냅샷입니다.
	for _, m := range r.members {
		st := nowSec
		if m.eliminated {
			st = m.eliminatedAt
		}
		rows = append(rows, rankRow{playerID: m.playerID, surviveTime: st, kills: m.kills})
		if m.client != nil && !m.isBot {
			targets[m.playerID] = m.client
		}
		m.pending = nil // 매치 종료 시 대기 중인 카드 선택을 모두 정리합니다.
		m.levelUpQueue = 0
	}
	for _, d := range r.departed {
		rows = append(rows, rankRow{playerID: d.PlayerId, surviveTime: d.SurviveTime, kills: d.Kills})
	}
	sort.Slice(rows, func(i, j int) bool { // 생존 시간 > 킬 수 > 번호 순으로 정렬합니다.
		if rows[i].surviveTime != rows[j].surviveTime {
			return rows[i].surviveTime > rows[j].surviveTime
		}
		if rows[i].kills != rows[j].kills {
			return rows[i].kills > rows[j].kills
		}
		return rows[i].playerID < rows[j].playerID
	})
	totalPlayers := len(rows)
	rankings := make([]*RankEntry, 0, totalPlayers) // 패킷과 DB 정산에 쓸 순위·보상 목록입니다.
	for i, row := range rows {
		rank := int32(i + 1)
		coinsDelta, trophiesDelta := calculateModeMatchReward(r.mode, row.playerID, rank, totalPlayers, row.kills, row.surviveTime)
		rankings = append(rankings, &RankEntry{
			Rank:          rank,
			PlayerId:      row.playerID,
			SurviveTime:   row.surviveTime,
			Kills:         row.kills,
			CoinsDelta:    coinsDelta,
			TrophiesDelta: trophiesDelta,
		})
	}
	if snap := r.snapshotLocked(); snap != nil { // 마지막 상태를 먼저 보냅니다.
		r.broadcastLocked(snap, 0) // 방송합니다.
	}
	r.dirty = false // 이번 틱에 또 보낼 필요가 없습니다.
	end := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_MatchEnd{MatchEnd: &MatchEnd{
			WinnerId: winner,
			Rankings: rankings,
			MatchId:  r.matchID,
		}},
	})
	if end != nil { // 포장에 성공했다면
		r.broadcastLocked(end, 0) // 매치 종료를 알립니다.
	}
	r.ended = true // 매치 종료 표시를 켭니다.
	if !r.settlementStarted && db != nil {
		r.settlementStarted = true
		// 20Hz 게임 루프와 방 락을 블로킹하지 않도록 DB 정산은 비동기 고루틴으로 실행합니다.
		go settleMatchRewardsAsync(r.matchID, rankings, targets)
	}
	if r.connectedCountLocked() == 0 {
		r.closeRequested = true // 접속 중인 유저가 0명이면 정리 대기(10초) 없이 즉시 방을 닫습니다.
	}
	log.Printf("[매치] 방 %d(%s/%s) 종료! 우승자=%d, 시간 종료=%v, 실접속=%d명", r.id, spec.name, r.matchID, winner, timeUp, r.connectedCountLocked())
}

// "딱 1틱"만큼 방 전체를 진행시키는 함수입니다. (방 열쇠를 쥔 상태에서 호출)
func (r *Room) stepLocked() {
	r.stepPlayersLocked() // 모든 플레이어의 이동 입력을 1개씩 처리합니다.

	if r.ended { // 매치가 이미 끝났다면
		r.endTicks++                                                     // 종료 후 흐른 틱을 셉니다.
		if r.connectedCountLocked() == 0 || r.endTicks >= endLingerTicks { // 접속자가 전원 나갔거나 정리 대기 시간이 지났다면
			r.closeRequested = true // 방을 닫아야 한다고 표시합니다.
		}
		return // 더 진행할 것이 없습니다.
	}
	spec := getGameModeSpec(r.mode)
	if !r.started { // 아직 대기실 상태라면
		n := r.connectedCountLocked() // 실제로 연결 중인 실유저 수만 셉니다. (끊긴 유령 인원으로 1인 시작 방지)
		if n == 0 {
			r.lobbyTicks = 0
			r.soloWaitTicks = 0
			return
		}
		if spec.instantBotStart && n >= spec.minHumanStart {
			r.startMatchLocked()
			return
		}
		if n >= spec.minHumanStart { // 최소 실유저 인원 이상이라면
			r.lobbyTicks++
			r.soloWaitTicks = 0
		} else {
			r.lobbyTicks = 0
			if r.botFillEnabled && spec.soloBotFillTicks > 0 {
				r.soloWaitTicks++
			} else {
				r.soloWaitTicks = 0
			}
		}
		readyByPlayers := n >= spec.maxPlayers || (n >= spec.minHumanStart && r.lobbyTicks >= spec.lobbyWaitTicks)
		readyBySoloBotFill := r.botFillEnabled && spec.soloBotFillTicks > 0 && n >= 1 && r.soloWaitTicks >= spec.soloBotFillTicks
		if readyByPlayers || readyBySoloBotFill {
			r.startMatchLocked() // 매치를 시작합니다. (부족 인원은 AI 봇 자동 충원)
		}
		return // 이번 틱은 여기까지입니다.
	}

	if !r.hasHumanMemberLocked() {
		r.closeRequested = true // 실유저가 모두 퇴장한 좀비 봇 방은 즉시 종료합니다.
		return
	}

	r.matchTick++             // 매치 틱을 1 올립니다. (match_time 이 0.05초 늘어납니다)
	r.stepBotsLocked()        // [30단계] 서버 권위 AI 봇 이동·파밍·교전을 진행합니다.
	r.stepMobsLocked()        // 몬스터 리스폰·보스 소환·AI 를 진행합니다.
	r.stepProjectilesLocked() // 투사체를 이동시키고 충돌을 검사합니다.
	r.stepOrbsLocked()        // C09 수호 구체 접촉 피해를 처리합니다.
	r.stepSkillsLocked()      // C05 정전기, C10 유성을 처리합니다.
	r.stepGemsLocked()        // 보석 획득과 레벨업을 처리합니다.
	r.stepAutoPickLocked()    // 선택 시간이 지난 카드를 자동 선택합니다.
	r.stepZoneLocked()        // 자기장 밖 사람에게 피해를 줍니다.
	r.stepRespawnLocked()     // 부활 시간이 된 사람을 되살립니다.
	r.dirty = true            // 매치 시간이 매 틱 바뀌므로 항상 방송합니다.
	r.checkMatchEndLocked()   // 종료 조건을 검사합니다.
}

// 방마다 독립적으로 돌아가는 "서버 틱 고루틴"입니다. 밀렸을 때는 최대 3틱까지만 따라잡습니다.
func (r *Room) run() {
	next := time.Now().Add(tickInterval) // 첫 번째 틱의 마감 시각입니다.
	timer := time.NewTimer(tickInterval) // 마감 시각에 울리는 타이머입니다.
	defer timer.Stop()                   // 함수가 끝나면 타이머를 끕니다.
	for {                                // 방이 사라질 때까지 반복합니다.
		select {
		case <-timer.C: // 타이머가 울렸다면
			now := time.Now() // 지금 시각입니다.
			steps := 0        // 이번에 처리한 틱 수입니다.
			doClose := false  // 방을 닫아야 하는지 표시합니다.

			r.mu.Lock()                                        // 방 열쇠를 잠급니다.
			for !now.Before(next) && steps < maxCatchUpTicks { // 마감이 지난 틱이 있고 상한 전이라면
				r.tick++                      // 틱 번호를 올립니다.
				r.stepLocked()                // 딱 1틱만큼 방 전체를 진행합니다.
				next = next.Add(tickInterval) // 다음 마감 시각을 0.05초 뒤로 전진시킵니다.
				steps++                       // 처리한 틱 수를 올립니다.
			}
			if !now.Before(next) { // 상한까지 처리했는데도 마감이 지나 있다면
				log.Printf("[경고] 방 %d 의 서버 틱이 많이 밀려 따라잡기를 포기하고 기준 시각을 초기화합니다. (밀림 %v)", r.id, now.Sub(next)) // 기록을 남깁니다.
				next = now.Add(tickInterval)                                                                 // 기준 시각을 리셋합니다.
			}
			if r.dirty { // 칠판이 바뀌었다면
				r.dirty = false            // 표시를 끕니다.
				snap := r.snapshotLocked() // 사진을 찍어 패킷으로 만듭니다.
				if snap != nil {           // 성공했다면
					r.broadcastLocked(snap, 0) // 모두에게 배송합니다.
				}
			}
			if r.closeRequested && !r.closing { // 방을 닫아야 하고 아직 시작 전이라면
				r.closing = true // 닫기 작업을 시작했다고 표시합니다.
				doClose = true   // 열쇠를 푼 뒤에 닫도록 표시합니다.
			}
			r.mu.Unlock() // 방 열쇠를 풉니다.

			if doClose { // 방을 닫아야 한다면
				go roomManager.closeRoom(r) // 별도 고루틴에서 닫습니다. (열쇠 순서 위반 방지)
			}
			timer.Reset(time.Until(next)) // 다음 마감까지 남은 시간으로 타이머를 맞춥니다.
		case <-r.stop: // 방이 없어졌다는 신호가 왔다면
			return // 틱 고루틴을 끝냅니다.
		}
	}
}

// ---------- 방 배정 / 재접속 / 퇴장 ----------

// 접속자를 기본 모드(배틀로얄) 방에 배정하는 호환 함수입니다.
func (rm *RoomManager) Join(c *Client) (*Room, bool) {
	return rm.JoinWithMode(c, GameMode_GAME_MODE_BATTLE_ROYALE)
}

// [30단계] 접속자를 지정한 게임 모드(배틀로얄 / 봇 연습전 / 스피드 듀얼)의 독립 매칭 큐 방에 배정합니다.
// 두 번째 반환값이 true 면 "재접속으로 원래 방에 복귀했다"는 뜻입니다.
func (rm *RoomManager) JoinWithMode(c *Client, mode GameMode) (*Room, bool) {
	rm.mu.Lock()         // 관리자 열쇠를 잠급니다.
	defer rm.mu.Unlock() // 함수가 끝나면 풉니다.

	if room, ok := rm.playerRooms[c.playerID]; ok { // [재접속 확인] 원래 속해 있던 방이 있다면
		room.mu.Lock()                   // 방 열쇠를 잠급니다.
		if !room.ended && !room.closed { // 이미 종료되거나 닫힌 방으로는 복귀시키지 않습니다.
			if m, exists := room.members[c.playerID]; exists { // 자리가 아직 남아 있다면
				if m.graceTimer != nil { // 유예 타이머가 돌고 있다면
					m.graceTimer.Stop() // 멈춥니다.
					m.graceTimer = nil  // 기록을 지웁니다.
				}
				m.client = c                                    // 새 연결을 이 자리에 다시 연결합니다.
				m.inputQueue = m.inputQueue[:0]                 // 옛 입력 줄을 비웁니다.
				m.receivedSeq = 0                               // 입력 번호를 처음부터 다시 셉니다.
				m.processedSeq = 0                              // 처리된 번호도 초기화합니다.
				m.windowStart = time.Now()                      // 패킷 빈도 측정을 새로 시작합니다.
				m.windowCount = 0                               // 패킷 수를 0 으로 되돌립니다.
				room.dirty = true                               // 방송하라고 표시합니다.
				if snap := room.snapshotLocked(); snap != nil { // 최신 칠판 사진을 보냅니다.
					c.Enqueue(snap) // 우편함에 넣습니다.
				}
				for _, g := range room.gems { // 지금 맵에 있는 보석들도 다시 알려 줍니다.
					data := marshalServerMessage(&ServerMessage{
						Payload: &ServerMessage_SpawnGem{SpawnGem: &SpawnGem{GemId: g.id, Position: &Vector3{X: g.x, Y: 0, Z: g.z}, ExpAmount: g.exp}},
					})
					if data != nil { // 포장에 성공했다면
						c.Enqueue(data) // 이 사람에게만 보냅니다.
					}
				}
				if !m.isDead && !m.eliminated { // 살아 있을 때만 대기 중인 카드 선택지를 다시 보내 줍니다.
					room.sendChoicesLocked(m)
				}
				room.mu.Unlock()  // 방 열쇠를 풉니다.
				return room, true // 원래 방으로 복귀했다고 알립니다.
			}
		}
		room.mu.Unlock()                   // 자리가 없거나 이미 종료된 방이라면 방 열쇠를 풉니다.
		delete(rm.playerRooms, c.playerID) // 낡은 소속 기록을 지우고 새 대기실로 배정합니다.
	}

	spec := getGameModeSpec(mode)
	var target *Room // 배정할 방입니다.
	if !spec.instantBotStart {
		// 봇 연습전은 1인 전용 방이므로 다른 유저와 합치지 않고 항상 새 방을 생성합니다.
		for _, room := range rm.rooms { // 먼저 만들어진 같은 모드의 방부터 찾습니다.
			room.mu.Lock() // 방 열쇠를 잠급니다.
			available := room.mode == spec.mode && len(room.members) < spec.maxPlayers && !room.started && !room.ended && !room.closed
			room.mu.Unlock() // 방 열쇠를 풉니다.
			if available {   // 입장 가능하다면
				target = room // 이 방으로 정합니다.
				break         // 더 찾지 않습니다.
			}
		}
	}
	if target == nil { // 입장 가능한 방이 없다면
		target = &Room{
			id:             rm.nextRoomID,
			mode:           spec.mode,
			botFillEnabled: true,
			members:        map[int64]*Member{},
			stop:           make(chan struct{}),
		}
		rm.nextRoomID++                                                                  // 다음 방 번호를 올립니다.
		rm.rooms = append(rm.rooms, target)                                              // 방 목록에 추가합니다.
		go target.run()                                                                  // 이 방 전용 고정 틱 고루틴을 시작합니다.
		log.Printf("방 %d(%s, 정원 %d명)가 새로 만들어졌습니다.", target.id, spec.name, spec.maxPlayers) // 기록을 남깁니다.
	}

	target.mu.Lock()                    // 방 열쇠를 잠급니다.
	var used [maxRoomPlayers]bool       // 사용 중인 스폰 포인트 표시판입니다.
	for _, mm := range target.members { // 방의 모든 사람을 살펴봅니다.
		if mm.spawnIndex >= 0 && mm.spawnIndex < maxRoomPlayers { // 번호가 정상이라면
			used[mm.spawnIndex] = true // 사용 중으로 표시합니다.
		}
	}
	idx := 0                                   // 고른 스폰 번호입니다.
	for idx < spec.maxPlayers-1 && used[idx] { // 사용 중인 번호를 건너뛰며
		idx++ // 빈 번호를 찾습니다.
	}
	spawn := spawnPointForMode(spec.mode, idx) // 고른 스폰 포인트 좌표입니다.
	member := &Member{
		playerID:     c.playerID,       // 플레이어 번호입니다.
		client:       c,                // 연결된 접속자입니다.
		x:            spawn[0],         // 시작 좌우 위치입니다.
		y:            0,                // 시작 높이입니다.
		z:            spawn[1],         // 시작 앞뒤 위치입니다.
		windowStart:  time.Now(),       // 패킷 빈도 측정을 시작합니다.
		spawnIndex:   idx,              // 배정받은 스폰 번호입니다.
		hp:           playerMaxHP,      // 체력을 가득 채웁니다.
		respawnsLeft: spec.maxRespawns, // 모드별 부활 횟수를 채웁니다.
		level:        1,                // 레벨 1 입니다.
		nextExp:      baseNextExp,      // 다음 레벨 필요 경험치입니다.
	}
	target.members[c.playerID] = member // 칠판에 이 사람을 적습니다.
	rm.playerRooms[c.playerID] = target // 소속 장부에 적습니다.
	target.dirty = true                 // 방송하라고 표시합니다.
	enter := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_Enter{Enter: &PlayerEnter{
			PlayerId: member.playerID,                                 // 새로 들어온 사람의 번호입니다.
			Position: &Vector3{X: member.x, Y: member.y, Z: member.z}, // 서버가 정한 입장 위치입니다.
		}},
	})
	if enter != nil { // 포장에 성공했다면
		target.broadcastLocked(enter, c.playerID) // 본인을 제외한 모두에게 알립니다.
	}
	// 봇 연습전은 대기 시간 없이 AI 봇 5기를 즉시 충원해 매치를 바로 시작합니다.
	if spec.instantBotStart && !target.started {
		target.startMatchLocked()
	}
	if snap := target.snapshotLocked(); snap != nil { // 방 전체 칠판 사진을 새 사람에게 보냅니다.
		c.Enqueue(snap) // 우편함에 넣습니다.
	}
	target.mu.Unlock()   // 방 열쇠를 풉니다.
	return target, false // 신규 입장이라고 알립니다.
}

// [30단계] 대기실(!started) 상태일 때 클라이언트가 보낸 JoinQueueReq 의 게임 모드로 방을 전환합니다.
// 이미 같은 모드이거나 매치가 시작된 경우에는 기존 방을 그대로 유지합니다.
func (rm *RoomManager) SwitchMode(current *Room, c *Client, newMode GameMode) *Room {
	if current == nil || c == nil {
		return current
	}
	spec := getGameModeSpec(newMode)
	rm.mu.Lock()
	current.mu.Lock()
	m, exists := current.members[c.playerID]
	if !exists || m.client != c || current.started || current.ended || current.closed || current.mode == spec.mode {
		current.mu.Unlock()
		rm.mu.Unlock()
		return current
	}
	rm.removeLocked(current, c.playerID)
	current.mu.Unlock()
	rm.mu.Unlock()

	nextRoom, _ := rm.JoinWithMode(c, spec.mode)
	return nextRoom
}

// 연결이 갑자기 끊겼을 때 호출됩니다.
// 진행 중인 매치에서는 15초 재접속 유예를 보장하고, 대기실(!started) 또는 이미 종료된 방(ended)에서는 즉시 정리합니다.
func (rm *RoomManager) Detach(room *Room, c *Client) {
	rm.mu.Lock()                      // 열쇠 순서(관리자 -> 방)를 항상 일관되게 지킵니다.
	defer rm.mu.Unlock()              // 함수가 끝나면 풉니다.
	room.mu.Lock()                    // 방 열쇠를 잠급니다.
	defer room.mu.Unlock()            // 함수가 끝나면 풉니다.
	m, ok := room.members[c.playerID] // 이 사람의 기록을 찾습니다.
	if !ok || m.client != c {         // 기록이 없거나 이미 새 연결로 교체되었다면
		return // 할 일이 없습니다.
	}
	if !room.started || room.ended { // 매치 시작 전 대기실이거나 이미 끝난 방이라면 유예 없이 즉시 정리합니다.
		log.Printf("플레이어 %d 연결 끊김(대기/종료 방 %d) -> 유예 없이 즉시 퇴장 처리합니다.", c.playerID, room.id)
		rm.removeLocked(room, c.playerID)
		return
	}
	m.client = nil                                        // 접속자 칸을 비웁니다. (기록과 마지막 위치는 남깁니다)
	m.inputQueue = m.inputQueue[:0]                       // 처리 대기 입력을 버립니다.
	playerID := c.playerID                                // 타이머 안에서 쓸 번호를 복사해 둡니다.
	m.graceTimer = time.AfterFunc(graceDuration, func() { // 15초 뒤 실행될 타이머를 시작합니다.
		rm.expire(room, playerID, m) // 안 돌아오면 완전히 퇴장시킵니다.
	})
	log.Printf("플레이어 %d 연결 끊김 -> 방 %d 에서 %v 동안 자리를 유지합니다.", playerID, room.id, graceDuration) // 기록을 남깁니다.
}

// 유예 시간이 끝났을 때 타이머가 호출하는 함수입니다. 아직도 돌아오지 않았다면 완전히 퇴장시킵니다.
func (rm *RoomManager) expire(room *Room, playerID int64, m *Member) {
	rm.mu.Lock()                                        // 관리자 열쇠를 먼저 잠급니다.
	defer rm.mu.Unlock()                                // 함수가 끝나면 풉니다.
	room.mu.Lock()                                      // 그다음 방 열쇠를 잠급니다.
	defer room.mu.Unlock()                              // 함수가 끝나면 풉니다.
	if room.members[playerID] != m || m.client != nil { // 기록이 바뀌었거나 이미 재접속했다면
		return // 아무것도 하지 않습니다.
	}
	log.Printf("플레이어 %d 가 유예 시간 안에 돌아오지 않아 방 %d 에서 퇴장 처리합니다.", playerID, room.id) // 기록을 남깁니다.
	rm.removeLocked(room, playerID)                                               // 완전히 퇴장시킵니다.
}

// 연결이 정상적으로 닫혔을 때 또는 도배로 쫓겨날 때 유예 없이 즉시 퇴장시키는 함수입니다.
func (rm *RoomManager) LeaveNow(room *Room, c *Client) {
	rm.mu.Lock()                      // 관리자 열쇠를 잠급니다.
	defer rm.mu.Unlock()              // 함수가 끝나면 풉니다.
	room.mu.Lock()                    // 방 열쇠를 잠급니다.
	defer room.mu.Unlock()            // 함수가 끝나면 풉니다.
	m, ok := room.members[c.playerID] // 이 사람의 기록을 찾습니다.
	if !ok || m.client != c {         // 기록이 없거나 이미 교체되었다면
		return // 할 일이 없습니다.
	}
	log.Printf("플레이어 %d 가 방 %d 에서 즉시 퇴장합니다.", c.playerID, room.id) // 기록을 남깁니다.
	rm.removeLocked(room, c.playerID)                              // 즉시 퇴장시킵니다.
}

// 방의 모든 멤버/타이머/장부/틱 고루틴을 완전히 정리하는 내부 도우미입니다. (관리자 열쇠와 방 열쇠를 모두 쥔 상태에서만 호출)
// 반환된 접속자 목록은 열쇠를 푼 뒤에 c.Close() 로 닫아야 합니다.
func (rm *RoomManager) destroyRoomLocked(room *Room) []*Client {
	clients := make([]*Client, 0, len(room.members))
	for id, m := range room.members {
		if m.graceTimer != nil {
			m.graceTimer.Stop()
			m.graceTimer = nil
		}
		if m.client != nil {
			clients = append(clients, m.client)
		}
		if rm.playerRooms[id] == room {
			delete(rm.playerRooms, id)
		}
		delete(room.members, id)
	}
	remaining := make([]*Room, 0, len(rm.rooms))
	for _, r := range rm.rooms {
		if r != room {
			remaining = append(remaining, r)
		}
	}
	rm.rooms = remaining
	if !room.closed {
		room.closed = true
		close(room.stop)
	}
	return clients
}

// 플레이어를 방에서 완전히 지우는 내부 함수입니다. (관리자 열쇠와 방 열쇠를 모두 쥔 상태에서만 호출)
func (rm *RoomManager) removeLocked(room *Room, playerID int64) {
	m := room.members[playerID]          // 지울 기록을 가져옵니다.
	if m != nil && m.graceTimer != nil { // 유예 타이머가 돌고 있다면
		m.graceTimer.Stop() // 멈춥니다.
		m.graceTimer = nil
	}
	if m != nil && room.started && !room.ended { // 매치 진행 중 이탈했다면 순위표 누락 방지를 위해 기록을 보존합니다.
		st := room.matchTimeLocked()
		if m.eliminated {
			st = m.eliminatedAt
		}
		room.departed = append(room.departed, &RankEntry{
			PlayerId: m.playerID, SurviveTime: st, Kills: m.kills,
		})
	}
	delete(room.members, playerID)   // 칠판에서 지웁니다.
	if rm.playerRooms[playerID] == room {
		delete(rm.playerRooms, playerID) // 소속 장부에서도 지웁니다.
	}
	room.dirty = true // 방송하라고 표시합니다.
	leave := marshalServerMessage(&ServerMessage{
		Payload: &ServerMessage_Leave{Leave: &PlayerLeave{PlayerId: playerID}}, // 퇴장 알림입니다.
	})
	if leave != nil { // 포장에 성공했다면
		room.broadcastLocked(leave, playerID) // 남은 연결자들에게 알립니다.
	}

	if (len(room.members) == 0 || !room.hasHumanMemberLocked()) && !room.closed { // 방이 비었거나 실유저가 0명(AI 봇만 잔류)이라면 즉시 삭제합니다.
		rm.destroyRoomLocked(room)
		log.Printf("방 %d 가 실유저 0명이 되어 즉시 삭제되었습니다.", room.id)
		return
	}

	// 매치 진행 중 이탈로 1명 이하가 남았다면 다음 틱을 기다리지 않고 즉시 조기 종료를 판정합니다.
	if room.started && !room.ended {
		room.checkMatchEndLocked()
	}

	// 매치가 종료된 상태에서 실접속자가 0명이라면 10초(endLingerTicks)를 기다리지 않고 즉시 방을 해제합니다.
	if room.ended && room.connectedCountLocked() == 0 && !room.closed {
		rm.destroyRoomLocked(room)
		log.Printf("방 %d 가 매치 종료 후 접속자 0명이 되어 즉시 삭제되었습니다.", room.id)
	}
}

// 매치가 끝난 방을 닫는 함수입니다. 모든 접속자의 연결을 끊어, 유니티의 자동 재접속이 새 방으로 들어가게 합니다.
func (rm *RoomManager) closeRoom(room *Room) {
	rm.mu.Lock()   // 관리자 열쇠를 먼저 잠급니다.
	room.mu.Lock() // 그다음 방 열쇠를 잠급니다.
	clients := rm.destroyRoomLocked(room)
	room.mu.Unlock() // 방 열쇠를 풉니다.
	rm.mu.Unlock()   // 관리자 열쇠를 풉니다.

	for _, c := range clients { // 열쇠를 푼 뒤에 연결을 끊습니다.
		c.Close() // 연결을 끊습니다.
	}
	log.Printf("방 %d 가 매치 종료 후 닫혔습니다. (접속자 %d명 연결 종료)", room.id, len(clients)) // 기록을 남깁니다.
}

// ===================== 웹소켓 · HTTP =====================

// 일반 HTTP 연결을 WebSocket 연결로 "업그레이드"해 주는 도구입니다.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // 모바일 앱은 Origin 을 보내지 않으며 인증은 토큰으로 합니다.
}

// [보안] 웹소켓 접속 요청에서 토큰을 꺼내는 함수입니다. (헤더 우선, 허용 시에만 ?token= 보조)
func extractToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization")) // 헤더 값을 꺼냅니다.
	if header != "" {                                          // 헤더가 있다면
		const prefix = "bearer "                                                          // "Bearer " 로 시작해야 합니다.
		if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) { // 형식이 맞다면
			return strings.TrimSpace(header[len(prefix):]) // 토큰 부분만 돌려줍니다.
		}
		return "" // 형식이 틀리면 인증 실패입니다.
	}
	if allowQueryToken { // 쿼리 방식이 허용되어 있다면
		return r.URL.Query().Get("token") // 주소의 ?token=... 값을 돌려줍니다.
	}
	return "" // 그 외에는 토큰이 없는 것으로 봅니다.
}

// 입력값 하나가 정상인지 검사하는 함수입니다.
func isValidInput(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= maxInputMagnitude // 숫자이고 유한하며 너무 크지 않아야 합니다.
}

// 서버가 켜져 있는지 브라우저로 확인하기 위한 간단한 안내 화면 함수입니다.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("게임 서버가 정상 작동 중입니다!")) // 서버 동작 중이라는 글자를 보여 줍니다.
}

// 로그인 요청(HTTP)을 처리하는 함수입니다. 유니티가 /login 주소로 보냅니다.
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { // POST 가 아니라면
		http.Error(w, "POST 방식만 사용할 수 있습니다", http.StatusMethodNotAllowed) // 거절합니다.
		return                                                            // 끝냅니다.
	}
	ip := getClientIP(r)         // [보안] 진짜 접속자 IP 를 알아냅니다.
	if !loginLimiter.Allow(ip) { // [보안] 허용량을 넘었다면
		log.Printf("[보안] 로그인 요청 횟수 초과로 차단합니다: IP=%s", ip)                       // 차단 기록을 남깁니다.
		w.Header().Set("Retry-After", "1")                                      // "1초 뒤에 다시 시도하세요"라고 알립니다.
		http.Error(w, "요청이 너무 많습니다. 잠시 후 다시 시도하세요", http.StatusTooManyRequests) // 429 를 돌려줍니다.
		return                                                                  // DB 를 건드리지 않고 끝냅니다.
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 최대 1MB까지만 읽습니다.
	if err != nil {                                        // 읽기에 실패했다면
		http.Error(w, "요청을 읽을 수 없습니다", http.StatusBadRequest) // 거절합니다.
		return                                                // 끝냅니다.
	}
	req := &LoginRequest{}                             // 빈 로그인 요청 양식입니다.
	if err := proto.Unmarshal(body, req); err != nil { // 개봉에 실패했다면
		http.Error(w, "패킷 형식이 올바르지 않습니다", http.StatusBadRequest) // 거절합니다.
		return                                                   // 끝냅니다.
	}
	res := &LoginResponse{} // 돌려줄 로그인 응답 양식입니다.
	if req.DeviceId == "" { // 기기 ID 가 비어 있다면
		res.Success = false              // 실패로 표시합니다.
		res.Message = "디바이스 ID가 비어 있습니다" // 이유를 적습니다.
	} else if len(req.DeviceId) > maxDeviceIDLength { // 기기 ID 가 너무 길다면
		res.Success = false             // 실패로 표시합니다.
		res.Message = "디바이스 ID가 너무 깁니다" // 이유를 적습니다.
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)              // DB 작업 제한시간을 정합니다.
		defer cancel()                                                          // 함수가 끝나면 정리합니다.
		profile, dbErr := getOrCreatePlayer(ctx, req.DeviceId, req.GetNickname()) // [PostgreSQL] 유저 프로필을 조회하거나 기본 재화/아이템으로 가입시킵니다.
		if dbErr != nil {                                          // 실패했다면
			log.Println("[DB] 유저 조회/가입 실패:", dbErr)                                   // 이유를 기록합니다.
			http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable) // 503 을 돌려줍니다.
			return                                                                    // 끝냅니다.
		}
		token, tokenErr := issueToken(ctx, profile.ID) // [Redis] 새 토큰을 발급합니다.
		if tokenErr != nil {                           // 실패했다면
			log.Println("[Redis] 토큰 발급 실패:", tokenErr)                                // 이유를 기록합니다.
			http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable) // 503 을 돌려줍니다.
			return                                                                    // 끝냅니다.
		}
		res.Success = true               // 성공으로 표시합니다.
		res.PlayerId = profile.ID        // 플레이어 번호를 담습니다.
		res.SessionToken = token         // 세션 토큰을 담습니다.
		res.Message = "로그인 성공"           // 안내 문구입니다.
		res.Profile = profile.toProto()  // [24단계] 경제·재화·장착 프로필을 함께 동기화합니다.
		log.Printf("로그인: IP=%s, 기기=%s, 플레이어번호=%d, 코인=%d, 젬=%d, 트로피=%d, 장착=(%s/%s), 해금=%d개, 토큰 유효시간=%v",
			ip, req.DeviceId, profile.ID, profile.Coins, profile.Gems, profile.Trophies,
			profile.EquippedCharacter, profile.EquippedSkin, len(profile.UnlockedItems), tokenTTL) // 기록을 남깁니다. (토큰은 기록하지 않습니다)
	}
	out, err := proto.Marshal(res) // 응답을 포장합니다.
	if err != nil {                // 실패했다면
		http.Error(w, "응답 생성 실패", http.StatusInternalServerError) // 서버 내부 오류로 알립니다.
		return                                                    // 끝냅니다.
	}
	w.Header().Set("Content-Type", "application/x-protobuf") // 프로토콜 버퍼 데이터라고 표시합니다.
	w.Write(out)                                             // 응답을 보냅니다.
}

// [27단계] 로비 프로필·최근 10경기 전적·트로피 TOP 10 리더보드 조회(HTTP POST + Protobuf) 핸들러입니다.
func lobbyProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST 방식만 사용할 수 있습니다", http.StatusMethodNotAllowed)
		return
	}
	ip := getClientIP(r)
	if !lobbyLimiter.Allow(ip) {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "요청이 너무 많습니다. 잠시 후 다시 시도하세요", http.StatusTooManyRequests)
		return
	}
	token := extractToken(r)
	if token == "" {
		http.Error(w, "세션 토큰이 필요합니다", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	playerID, valid, err := validateToken(ctx, token)
	if err != nil {
		log.Println("[Redis] 로비 프로필 토큰 조회 실패:", err)
		http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable)
		return
	}
	if !valid {
		http.Error(w, "유효하지 않거나 만료된 세션 토큰입니다", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		http.Error(w, "요청을 읽을 수 없습니다", http.StatusBadRequest)
		return
	}
	req := &GetLobbyProfileReq{}
	if len(body) > 0 {
		if err := proto.Unmarshal(body, req); err != nil {
			http.Error(w, "패킷 형식이 올바르지 않습니다", http.StatusBadRequest)
			return
		}
	}

	historyLimit := clampQueryLimit(req.GetHistoryLimit(), defaultHistoryLimit, maxHistoryLimit)
	leaderboardLimit := clampQueryLimit(req.GetLeaderboardLimit(), defaultLeaderboardLimit, maxLeaderboardLimit)

	profile, err := loadPlayerProfileByID(ctx, db, playerID)
	if err != nil {
		log.Printf("[DB] 로비 프로필 조회 실패(player=%d): %v", playerID, err)
		http.Error(w, "프로필을 조회할 수 없습니다", http.StatusServiceUnavailable)
		return
	}

	history, err := loadRecentMatchHistory(ctx, db, playerID, historyLimit)
	if err != nil {
		log.Printf("[DB] 최근 전적 조회 실패(player=%d): %v", playerID, err)
		history = []*MatchHistoryEntry{}
	}

	leaderboard, myGlobalRank, err := loadTrophyLeaderboard(ctx, db, playerID, profile.Trophies, leaderboardLimit)
	if err != nil {
		log.Printf("[DB] 리더보드 조회 실패(player=%d): %v", playerID, err)
		leaderboard = []*LeaderboardEntry{}
	}

	res := &GetLobbyProfileRes{
		Success:       true,
		Message:       "조회 성공",
		Profile:       profile.toProto(),
		RecentMatches: history,
		Leaderboard:   leaderboard,
		MyGlobalRank:  myGlobalRank,
	}
	out, err := proto.Marshal(res)
	if err != nil {
		http.Error(w, "응답 생성 실패", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
	w.Write(out)
}

// [28단계] 캐릭터 및 스킨 장착 변경(HTTP POST + Protobuf, Bearer 인증) 핸들러입니다.
func lobbyEquipHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST 방식만 사용할 수 있습니다", http.StatusMethodNotAllowed)
		return
	}
	ip := getClientIP(r)
	if !lobbyLimiter.Allow(ip) {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "요청이 너무 많습니다. 잠시 후 다시 시도하세요", http.StatusTooManyRequests)
		return
	}
	token := extractToken(r)
	if token == "" {
		http.Error(w, "세션 토큰이 필요합니다", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	playerID, valid, err := validateToken(ctx, token)
	if err != nil {
		log.Println("[Redis] 장착 변경 토큰 조회 실패:", err)
		http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable)
		return
	}
	if !valid {
		http.Error(w, "유효하지 않거나 만료된 세션 토큰입니다", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		http.Error(w, "요청을 읽을 수 없습니다", http.StatusBadRequest)
		return
	}
	req := &EquipItemReq{}
	if err := proto.Unmarshal(body, req); err != nil {
		http.Error(w, "패킷 형식이 올바르지 않습니다", http.StatusBadRequest)
		return
	}

	profile, rejectMsg, dbErr := equipPlayerItem(ctx, db, playerID, req.GetCharacterId(), req.GetSkinId())
	if dbErr != nil {
		log.Printf("[DB] 장착 변경 실패(player=%d): %v", playerID, dbErr)
		http.Error(w, "장착 정보를 저장할 수 없습니다", http.StatusServiceUnavailable)
		return
	}

	res := &EquipItemRes{
		Success: rejectMsg == "",
		Message: rejectMsg,
		Profile: profile.toProto(),
	}
	if res.Success {
		res.Message = "장착이 완료되었습니다"
		log.Printf("[장착 변경] 플레이어=%d -> 캐릭터=%s, 스킨=%s", playerID, profile.EquippedCharacter, profile.EquippedSkin)
	} else {
		log.Printf("[장착 거절] 플레이어=%d 요청=(%s/%s) 사유=%s", playerID, req.GetCharacterId(), req.GetSkinId(), rejectMsg)
	}

	out, err := proto.Marshal(res)
	if err != nil {
		http.Error(w, "응답 생성 실패", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
	w.Write(out)
}

// [29단계] 상점 아이템(캐릭터/스킨) 구매 트랜잭션(HTTP POST + Protobuf, Bearer 인증) 핸들러입니다.
func lobbyPurchaseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST 방식만 사용할 수 있습니다", http.StatusMethodNotAllowed)
		return
	}
	ip := getClientIP(r)
	if !lobbyLimiter.Allow(ip) {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "요청이 너무 많습니다. 잠시 후 다시 시도하세요", http.StatusTooManyRequests)
		return
	}
	token := extractToken(r)
	if token == "" {
		http.Error(w, "세션 토큰이 필요합니다", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	playerID, valid, err := validateToken(ctx, token)
	if err != nil {
		log.Println("[Redis] 상점 구매 토큰 조회 실패:", err)
		http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable)
		return
	}
	if !valid {
		http.Error(w, "유효하지 않거나 만료된 세션 토큰입니다", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		http.Error(w, "요청을 읽을 수 없습니다", http.StatusBadRequest)
		return
	}
	req := &PurchaseItemReq{}
	if err := proto.Unmarshal(body, req); err != nil {
		http.Error(w, "패킷 형식이 올바르지 않습니다", http.StatusBadRequest)
		return
	}

	profile, itemDef, alreadyOwned, rejectMsg, dbErr := purchasePlayerItem(ctx, db, playerID, req.GetItemId())
	if dbErr != nil {
		log.Printf("[DB] 상점 구매 실패(player=%d, item=%s): %v", playerID, req.GetItemId(), dbErr)
		http.Error(w, "구매 처리를 완료할 수 없습니다", http.StatusServiceUnavailable)
		return
	}

	res := &PurchaseItemRes{
		Success:      rejectMsg == "",
		Message:      rejectMsg,
		ItemId:       strings.TrimSpace(req.GetItemId()),
		Currency:     itemDef.Currency,
		Profile:      profile.toProto(),
		AlreadyOwned: alreadyOwned,
	}
	if res.Success {
		res.ItemId = itemDef.ItemID
		res.PricePaid = itemDef.Price
		res.Message = itemDef.Name + " 구매가 완료되었습니다!"
		log.Printf("[상점 구매] 플레이어=%d 상품=%s 결제=%d %s -> 잔액(코인=%d, 보석=%d, 해금=%d개)",
			playerID, itemDef.ItemID, itemDef.Price, itemDef.Currency, profile.Coins, profile.Gems, len(profile.UnlockedItems))
	} else {
		log.Printf("[상점 거절] 플레이어=%d 상품=%s 중복=%v 사유=%s",
			playerID, req.GetItemId(), alreadyOwned, rejectMsg)
	}

	out, err := proto.Marshal(res)
	if err != nil {
		http.Error(w, "응답 생성 실패", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
	w.Write(out)
}

// 이동 입력 패킷(PlayerInput) 하나를 검증하고 방에 전달하는 도우미 함수입니다. true 면 도배이므로 내보내야 합니다.
func handleMoveInput(room *Room, client *Client, in *PlayerInput) bool {
	if in == nil || in.GetSequenceId() == 0 { // 비어 있거나 번호가 0 이라면
		return false // 무시합니다.
	}
	inputX := float64(in.GetInputX())                   // 좌우 입력값입니다.
	inputZ := float64(in.GetInputZ())                   // 앞뒤 입력값입니다.
	if !isValidInput(inputX) || !isValidInput(inputZ) { // 비정상 값이라면
		log.Printf("플레이어 %d 의 비정상 입력을 버립니다.", client.playerID) // 기록을 남깁니다.
		return false                                           // 버립니다.
	}
	return room.SetInput(client, float32(inputX), float32(inputZ), in.GetSequenceId()) // 방의 입력 줄에 세웁니다.
}

// 실시간 입력 처리(WebSocket)를 담당하는 함수입니다. 유니티가 /ws 주소로 접속합니다.
func wsHandler(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)     // [보안] 진짜 접속자 IP 를 알아냅니다.
	token := extractToken(r) // [보안] 요청에서 토큰을 꺼냅니다.
	if token == "" {         // 토큰이 없다면
		http.Error(w, "세션 토큰이 필요합니다", http.StatusUnauthorized) // 401 로 차단합니다.
		log.Println("웹소켓 차단: 토큰 없음 IP=" + ip)                  // 기록을 남깁니다.
		return                                                 // 끝냅니다.
	}
	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout) // Redis 조회 제한시간을 정합니다.
	playerID, valid, err := validateToken(ctx, token)          // [보안] 토큰을 조회합니다.
	cancel()                                                   // 정리합니다.
	if err != nil {                                            // Redis 에 문제가 있다면
		log.Println("[Redis] 토큰 조회 실패:", err)                                     // 이유를 기록합니다.
		http.Error(w, "서버 점검 중입니다. 잠시 후 다시 시도하세요", http.StatusServiceUnavailable) // 503 을 돌려줍니다.
		return                                                                    // 끝냅니다.
	}
	if !valid { // 없거나 만료된 토큰이라면
		http.Error(w, "유효하지 않거나 만료된 세션 토큰입니다", http.StatusUnauthorized) // 401 로 차단합니다.
		log.Println("웹소켓 차단: 잘못되었거나 만료된 토큰 IP=" + ip)                   // 기록을 남깁니다.
		return                                                          // 끝냅니다.
	}
	conn, err := upgrader.Upgrade(w, r, nil) // 일반 HTTP 연결을 WebSocket 으로 바꿉니다.
	if err != nil {                          // 실패했다면
		log.Println("WebSocket 연결 실패:", err) // 이유를 기록합니다.
		return                               // 끝냅니다.
	}
	conn.SetReadLimit(maxPacketSize)               // 받을 수 있는 패킷 최대 크기를 제한합니다.
	conn.SetReadDeadline(time.Now().Add(pongWait)) // "pongWait 안에 소식이 없으면 죽은 연결"이라는 기한입니다.
	conn.SetPongHandler(func(string) error {       // Pong 응답이 오면
		conn.SetReadDeadline(time.Now().Add(pongWait)) // 기한을 연장합니다.
		return nil                                     // 문제 없습니다.
	})
	client := newClient(conn, playerID) // 이 접속자의 정보를 만듭니다.
	go client.writePump()               // 전용 배달 고루틴을 시작합니다.

	activeMutex.Lock()                                  // 접속자 명단 열쇠를 잠급니다.
	if old, exists := activeClients[playerID]; exists { // 같은 플레이어가 이미 연결 중이라면
		old.Close()                                             // 이전 연결을 끊습니다.
		log.Printf("플레이어 %d 의 이전 연결을 종료합니다 (중복 접속).", playerID) // 기록을 남깁니다.
	}
	activeClients[playerID] = client // 새 연결을 등록합니다.
	activeMutex.Unlock()             // 열쇠를 풉니다.

	requestedMode := parseGameModeParam(r.URL.Query().Get("mode"))
	room, resumed := roomManager.JoinWithMode(client, requestedMode) // [30단계] 모드별 독립 매칭 큐로 방에 배정합니다.
	roomSpec := getGameModeSpec(room.mode)
	if resumed { // 재접속이라면
		log.Printf("플레이어 %d 재접속 복귀 -> 방 %d(%s, 현재 %d/%d명, IP=%s)", playerID, room.id, roomSpec.name, room.Count(), roomSpec.maxPlayers, ip)
	} else {
		log.Printf("플레이어 %d 입장 -> 방 %d(%s, 현재 %d/%d명, IP=%s)", playerID, room.id, roomSpec.name, room.Count(), roomSpec.maxPlayers, ip)
	}
	defer func() { // 이 함수가 끝날 때 실행할 정리 작업입니다.
		roomManager.Detach(room, client)       // 재접속 유예 타이머를 시작합니다.
		activeMutex.Lock()                     // 명단 열쇠를 잠급니다.
		if activeClients[playerID] == client { // 명단의 연결이 나 자신일 때만
			delete(activeClients, playerID) // 지웁니다.
		}
		activeMutex.Unlock()                  // 열쇠를 풉니다.
		client.Close()                        // 연결을 닫습니다.
		log.Printf("플레이어 %d 연결 종료", playerID) // 기록을 남깁니다.
	}()

	for { // 연결이 끊길 때까지 메시지를 기다립니다.
		msgType, data, err := conn.ReadMessage() // 메시지를 하나 받습니다.
		if err != nil {                          // 오류가 나면
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) { // 정상 종료(1000)라면
				roomManager.LeaveNow(room, client) // 유예 없이 즉시 퇴장시킵니다.
			}
			return // 반복을 끝냅니다.
		}
		conn.SetReadDeadline(time.Now().Add(pongWait)) // 살아 있으니 기한을 연장합니다.
		if msgType != websocket.BinaryMessage {        // 바이너리가 아니라면
			continue // 무시합니다.
		}
		kick := false                                                          // 이 패킷 때문에 접속을 끊어야 하는지 나타냅니다.
		cm := &ClientMessage{}                                                 // [이중 파싱 1단계] 새 포장지로 개봉을 시도합니다.
		if err := proto.Unmarshal(data, cm); err == nil && cm.Payload != nil { // 성공했고 내용이 들어 있다면
			switch p := cm.Payload.(type) { // 종류에 따라 처리합니다.
			case *ClientMessage_Input: // 이동 입력이라면
				kick = handleMoveInput(room, client, p.Input) // 이동 입력으로 처리합니다.
			case *ClientMessage_Attack: // 공격 입력이라면
				ax := float64(p.Attack.GetDirX())         // 발사 방향의 좌우 성분입니다.
				az := float64(p.Attack.GetDirZ())         // 앞뒤 성분입니다.
				if isValidInput(ax) && isValidInput(az) { // 정상 값이라면
					kick = room.SetAttack(client, ax, az, p.Attack.GetIsAutoAim()) // 공격으로 처리합니다.
				} else {
					log.Printf("플레이어 %d 의 비정상 공격 방향을 버립니다.", playerID) // 기록을 남깁니다.
				}
			case *ClientMessage_SelectCard: // 카드 선택이라면
				kick = room.SelectCard(client, p.SelectCard.GetCardIndex()) // 카드 선택으로 처리합니다.
			case *ClientMessage_JoinQueue: // [30단계] 게임 모드 매칭 큐 지정/전환 요청이라면
				if p.JoinQueue != nil {
					nextRoom := roomManager.SwitchMode(room, client, p.JoinQueue.GetGameMode())
					if nextRoom != nil && nextRoom != room {
						room = nextRoom
						newSpec := getGameModeSpec(room.mode)
						log.Printf("플레이어 %d 매칭 큐 전환 -> 방 %d(%s, 현재 %d/%d명)", playerID, room.id, newSpec.name, room.Count(), newSpec.maxPlayers)
					}
				}
			}
		} else { // [이중 파싱 2단계] 새 포장지로 읽히지 않으면
			legacy := &PlayerInput{}                              // 구버전 입력 양식을 준비합니다.
			if err := proto.Unmarshal(data, legacy); err != nil { // 이것도 실패하면
				log.Println("패킷 형식 오류:", err) // 기록합니다.
				continue                      // 버립니다.
			}
			kick = handleMoveInput(room, client, legacy) // 구버전 이동 입력으로 처리합니다.
		}
		if kick { // 도배로 내보내야 한다면
			log.Printf("[안티치트] 플레이어 %d 를 패킷 도배로 퇴장시킵니다. (IP=%s)", playerID, ip) // 기록을 남깁니다.
			roomManager.LeaveNow(room, client)                                  // 즉시 퇴장시킵니다.
			return                                                              // 함수를 끝냅니다.
		}
	}
}

// 프로그램이 시작되면 가장 먼저 실행되는 함수입니다.
func main() {
	allowQueryToken, _ = strconv.ParseBool(strings.TrimSpace(os.Getenv("ALLOW_QUERY_TOKEN"))) // 환경변수가 "true" 일 때만 쿼리 토큰을 켭니다.
	if allowQueryToken {                                                                      // 켜져 있다면
		log.Println("[경고] ALLOW_QUERY_TOKEN=true : 주소에 토큰이 노출되는 방식이 허용되어 있습니다. WebGL 테스트가 아니라면 끄세요.") // 경고를 남깁니다.
	}
	initStorage()             // 필수 환경변수를 검사하고 DB·Redis 에 연결합니다.
	go loginLimiter.janitor() // 오래된 IP 기록을 청소하는 고루틴을 시작합니다.
	go lobbyLimiter.janitor() // [27단계] 오래된 로비 조회 제한 기록을 청소하는 고루틴을 시작합니다.

	mux := http.NewServeMux()                             // 주소별 처리 함수를 등록할 안내판을 만듭니다.
	mux.HandleFunc("/", homeHandler)                      // 기본 주소입니다.
	mux.HandleFunc("/login", loginHandler)                // 로그인 주소입니다.
	mux.HandleFunc("/lobby/profile", lobbyProfileHandler) // [27단계] 로비 전적·리더보드 조회 주소입니다.
	mux.HandleFunc("/lobby/equip", lobbyEquipHandler)       // [28단계] 로비 캐릭터·스킨 장착 변경 주소입니다.
	mux.HandleFunc("/lobby/purchase", lobbyPurchaseHandler) // [29단계] 상점 아이템 구매 트랜잭션 주소입니다.
	mux.HandleFunc("/ws", wsHandler)                        // 실시간 주소입니다.

	addr := getEnv("GAME_LISTEN_ADDR", defaultListenAddr) // 접속을 기다릴 주소를 정합니다.
	server := &http.Server{
		Addr: addr, Handler: mux, ReadHeaderTimeout: headerReadTimeout, // 헤더를 너무 느리게 보내는 연결을 끊는 설정입니다.
	}
	log.Printf("서버 시작: %s (고정 틱 %v, 틱당 이동 %.2fm, 방 정원 %d명, 맵 ±%.0fm x ±%.0fm, 쿼리 토큰 허용=%v)",
		addr, tickInterval, moveStepPerTick, maxRoomPlayers, mapLimitX, mapLimitZ, allowQueryToken) // 시작 안내를 남깁니다.
	log.Fatal(server.ListenAndServe()) // 접속을 기다립니다. (암호화는 앞단의 Caddy 가 담당합니다)
}
