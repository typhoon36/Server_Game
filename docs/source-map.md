# 소스 코드 안내 및 확인 사항

## 1. 현재 저장소에서 확인한 파일

| 경로 | 목적 | 비고 |
|---|---|---|
| `main.go` | 서버 전체 로직 | 현재 주요 구현이 한 파일에 모여 있음 |
| `protocol.proto` | 네트워크 메시지 정의 | 프로토콜 원본 |
| `protocol.pb.go` | Go용 생성 코드 | 직접 수정 대상이 아닌 생성 파일 |
| `go.mod` | Go 모듈 및 직접 의존성 | 모듈명 `gameserver` |
| `go.sum` | 의존성 체크섬 | Go 모듈 무결성 확인용 |
| `Dockerfile` | Go 서버 이미지 빌드 | 멀티 스테이지 |
| `docker-compose.yml` | 전체 서비스 실행 | Go, Caddy, PostgreSQL, Redis |
| `Caddyfile` | 리버스 프록시 설정 | HTTPS/WSS |
| `.gitignore` | Git 제외 파일 | `.env` 포함 |

## 2. main.go 읽는 순서

`main.go`는 길이가 긴 단일 파일이므로 다음 순서로 읽으면 기능을 이해하기 쉽습니다.

| 코드 영역/이름 | 담당 기능 |
|---|---|
| 상수 및 설정값 | 틱, 맵, 전투, 몬스터, 카드, DB 설정 |
| IP 추출 및 Rate Limiter | 클라이언트 IP 확인, 로그인 요청 제한 |
| `initStorage()` | PostgreSQL 및 Redis 준비 |
| `getOrCreatePlayer()` | 플레이어 조회 또는 생성 |
| `issueToken()`, `validateToken()` | Redis 세션 토큰 발급 및 검증 |
| `Client`, `writePump()` | WebSocket 접속별 송신 큐 |
| `Member`, `Room`, `RoomManager` | 방과 플레이어 상태 |
| 거리·이동·페이즈 함수 | 게임 수학 및 시간 계산 |
| `snapshotLocked()` | RoomSnapshot 생성 |
| `SetInput()` | 이동 입력 검증 및 큐 등록 |
| `SetAttack()` | 공격 입력 및 투사체 생성 |
| `SelectCard()` 및 카드 함수 | 카드 선택과 성장 |
| `stepGemsLocked()` | 보석 획득 및 경험치 |
| 피해·사망 함수 | 플레이어/몬스터 피해와 처치 |
| `stepProjectilesLocked()` | 투사체 이동 및 충돌 |
| 몬스터 AI 함수 | 캡슐, 드론, 보스 처리 |
| `Room.run()` | 고정 틱 게임 루프 |
| `RoomManager.Join()` 등 | 방 배정, 재접속, 퇴장, 방 종료 |
| `loginHandler()` | HTTP 로그인 |
| `wsHandler()` | WebSocket 인증 및 패킷 라우팅 |
| `main()` | 서버 시작 |

## 3. 주요 데이터 구조

### Client

WebSocket 연결 단위입니다. 실제 쓰기 작업을 `writePump()`로 모으고 송신 큐와 종료 채널을 보유합니다.

### Member

Room 안의 플레이어 상태입니다. 위치, 체력, 입력 큐, 입력 순서, 재접속 타이머, 부활 상태, 킬 수, 경험치, 카드 레벨 등을 보유합니다.

### Room

하나의 게임 방입니다. 플레이어와 게임 오브젝트 목록, 매치 진행 상태, 틱 상태, 잠금 및 종료 채널을 보유합니다.

### RoomManager

전체 방 목록과 플레이어별 소속 방을 관리합니다.

## 4. 현재 소스에서 확인이 필요한 사항

아래 항목은 결함이라고 단정하지 않고, 문서화 또는 클라이언트 연동 전에 실제 동작을 추가 확인해야 하는 항목으로 기록합니다.

1. **몬스터 네트워크 동기화**: 서버 내부에는 몬스터 상태가 있지만 `protocol.proto`의 `RoomSnapshot`에는 몬스터 상태 필드가 보이지 않습니다.
2. **송신 큐의 이벤트 유실 정책**: Client 송신 큐가 가득 차면 `Enqueue()`가 새 패킷을 버립니다. 스냅샷과 카드 선택/매치 종료 같은 이벤트를 같은 정책으로 처리해도 되는지 확인이 필요합니다.
3. **세션 토큰 교체의 원자성**: `issueToken()`은 기존 토큰 조회와 새 토큰 저장을 수행합니다. 같은 플레이어의 동시 로그인 상황에서 토큰 교체가 의도대로 직렬화되는지 확인이 필요합니다.
4. **Origin 검사**: WebSocket Upgrader의 `CheckOrigin`은 현재 모든 Origin을 허용하도록 작성되어 있습니다. 모바일 앱 인증과 브라우저 클라이언트 지원 범위에 맞는 정책인지 확인이 필요합니다.
5. **테스트 및 런타임 검증**: 저장소에서 `main_test.go`는 확인되지 않았으며, 이 문서 작성 과정에서 `go test`, `go test -race`, Docker 실행 테스트를 수행하지 않았습니다.

## 5. 의존성

`go.mod`에 직접 선언된 주요 라이브러리:

- `github.com/gorilla/websocket`
- `github.com/lib/pq`
- `github.com/redis/go-redis/v9`
- `google.golang.org/protobuf`

## 6. 문서 갱신 원칙

- 서버 동작이 바뀌면 `server-flow.md`와 관련 문서를 함께 갱신합니다.
- Protobuf 메시지나 필드가 바뀌면 `protocol.md`를 갱신합니다.
- 게임 밸런스 상수가 바뀌면 `gameplay.md`를 갱신합니다.
- Docker/환경변수/네트워크 구성이 바뀌면 `deployment.md`를 갱신합니다.
- 코드에서 확인하지 못한 기능은 구현된 것으로 적지 않습니다.
