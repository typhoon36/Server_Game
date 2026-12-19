# 서버 아키텍처

## 1. 개요

현재 서버는 하나의 Go 프로그램 안에서 HTTP 로그인, WebSocket 통신, 방 관리, 게임 시뮬레이션을 처리하는 단일 서버 구조입니다.

실시간 게임 상태는 방(Room) 단위로 분리합니다. 각 방은 자체 고정 틱 고루틴을 실행하고, 방 내부 상태는 해당 방의 `sync.Mutex`로 보호합니다.

## 2. 구성 요소

| 구성 요소 | 역할 | 관련 구현 |
|---|---|---|
| HTTP Server | `/`, `/login`, `/ws` 요청 수신 | `main()` |
| Login Handler | 기기 ID 확인, 플레이어 생성·조회, 세션 발급 | `loginHandler()` |
| PostgreSQL | 플레이어 ID와 기기 ID 저장 | `initStorage()`, `getOrCreatePlayer()` |
| Redis | 세션 토큰과 플레이어 ID 매핑 저장 | `issueToken()`, `validateToken()` |
| WebSocket Handler | 토큰 인증, 연결 관리, 입력 패킷 수신 | `wsHandler()` |
| Client | 연결별 송신 큐와 종료 상태 관리 | `Client`, `writePump()` |
| RoomManager | 방 생성, 플레이어 배정, 재접속, 퇴장 | `RoomManager` |
| Room | 한 매치의 플레이어와 게임 오브젝트 상태 관리 | `Room` |
| Caddy | 외부 HTTPS/WSS 연결을 Go 서버로 프록시 | `Caddyfile` |

## 3. 전체 연결 구조

```mermaid
flowchart TD
    Unity[Unity Client] -->|HTTPS POST /login| Caddy[Caddy Reverse Proxy]
    Unity -->|WSS /ws| Caddy
    Caddy -->|HTTP :8080| Go[Go Game Server]
    Go -->|Player Data| PG[(PostgreSQL)]
    Go -->|Session Token| Redis[(Redis)]
    Go --> RM[RoomManager]
    RM --> R1[Room 1 Goroutine]
    RM --> R2[Room 2 Goroutine]
    R1 -->|Snapshots / Events| Client1[Room Clients]
    R2 -->|Snapshots / Events| Client2[Room Clients]
```

Caddy는 외부에서 들어오는 80/443 포트를 받고, 내부 Docker 네트워크의 `gameserver:8080`으로 요청을 전달합니다. PostgreSQL과 Redis는 Compose 내부 네트워크에 연결되며 호스트 포트를 직접 공개하지 않습니다.

## 4. 방과 동시성 모델

### RoomManager

`RoomManager`는 다음 정보를 관리합니다.

- `rooms`: 현재 생성된 방 목록
- `playerRooms`: 플레이어 ID에서 소속 Room으로 가는 매핑
- `nextRoomID`: 다음 방 번호

관리자 잠금과 방 잠금의 순서는 코드 주석에 `RoomManager -> Room`으로 명시되어 있습니다. 방 배정과 종료 과정에서 이 잠금 순서를 지키도록 작성되어 있습니다.

### Room

Room은 다음 상태를 보유합니다.

- 플레이어 목록(`members`)
- 플레이어 입력 대기열
- 투사체, 몬스터, 경험치 보석, 유성 목록
- 매치 시작·종료 상태
- 서버 틱 및 매치 틱
- 방 종료 신호 채널

각 Room의 `run()`이 고정 틱을 실행합니다. 틱에서 상태를 변경하거나 스냅샷을 만들 때 방 Mutex를 사용합니다.

### Client

각 WebSocket 접속은 `Client` 객체를 가집니다.

- `send`: 송신 패킷 큐
- `done`: 연결 종료 신호
- `closeOnce`: 중복 종료 방지

실제 WebSocket 쓰기는 `writePump()`가 담당합니다. 이는 Gorilla WebSocket에서 동시 쓰기를 한 곳으로 모으는 구조입니다.

## 5. 게임 상태의 소유권

서버는 플레이어의 확정 위치, 체력, 투사체 충돌, 몬스터 행동, 경험치와 카드 레벨을 계산합니다. 클라이언트는 입력 의도를 전송하고 서버가 계산한 상태를 수신하는 구조입니다.

현재 `RoomSnapshot`에는 플레이어, 투사체, 자기장, 매치 시간, 페이즈가 포함됩니다. 몬스터 상태 전체를 담는 스냅샷 메시지는 현재 `protocol.proto`에서 확인되지 않습니다. 몬스터 렌더링 동기화가 필요하다면 별도 프로토콜의 존재 여부를 확인해야 합니다.

## 6. 현재 구조의 범위

현재는 단일 Go 프로세스 안에서 RoomManager와 Room 상태를 관리합니다. 여러 서버 인스턴스 사이에서 방을 공유하거나 분산 배치하는 구조는 확인되지 않았습니다. 따라서 현재 아키텍처는 단일 서버 인스턴스를 전제로 이해해야 합니다.
