# 서버 실행 및 요청 흐름

## 1. 서버 시작

프로그램은 `main()`에서 다음 순서로 시작합니다.

1. `ALLOW_QUERY_TOKEN` 환경변수를 읽습니다.
2. `initStorage()`에서 PostgreSQL과 Redis 연결을 준비합니다.
3. 로그인 요청 제한기의 오래된 IP 기록을 정리하는 janitor 고루틴을 시작합니다.
4. HTTP 라우트를 등록합니다.
5. `GAME_LISTEN_ADDR` 주소에서 HTTP 서버를 실행합니다.

현재 등록된 라우트는 다음과 같습니다.

| 경로 | 메서드 | 역할 |
|---|---|---|
| `/` | 제한 없음 | 서버 동작 안내 문자열 반환 |
| `/login` | POST | Protobuf 로그인 요청 처리 |
| `/ws` | WebSocket Upgrade | 실시간 게임 통신 |

## 2. 로그인 흐름

```mermaid
sequenceDiagram
    participant U as Unity
    participant G as Go Server
    participant P as PostgreSQL
    participant R as Redis
    U->>G: POST /login (LoginRequest)
    G->>G: IP Rate Limit 및 Device ID 검증
    G->>P: Device ID로 플레이어 조회 또는 생성
    P-->>G: Player ID
    G->>R: 새 세션 토큰 저장
    R-->>G: 저장 결과
    G-->>U: LoginResponse (Player ID, Session Token)
```

### 세부 동작

1. 요청은 POST만 허용합니다.
2. 접속 IP 기준 토큰 버킷 방식 제한기를 통과해야 합니다.
3. 요청 본문은 최대 1MB까지 읽습니다.
4. 본문을 `LoginRequest` Protobuf로 해석합니다.
5. `device_id`가 비어 있거나 128바이트를 초과하면 실패 응답을 반환합니다.
6. PostgreSQL에서 `device_id`로 플레이어를 찾습니다. 없으면 생성하고, 이미 있으면 마지막 로그인 시각을 갱신합니다.
7. Redis에 세션 토큰을 저장합니다.
8. `LoginResponse`를 Protobuf로 직렬화해 반환합니다.

플레이어 테이블은 `players(id, device_id, created_at, last_login_at)` 형태이며 `device_id`에 UNIQUE 제약이 있습니다.

## 3. WebSocket 인증 및 연결

클라이언트는 `/ws`에 접속할 때 `Authorization: Bearer <token>` 헤더를 보내는 방식이 기본입니다.

- 헤더 토큰을 우선 확인합니다.
- `ALLOW_QUERY_TOKEN=true`일 때만 `?token=...` 방식을 허용합니다.
- Redis에서 토큰을 조회해 플레이어 ID를 확인합니다.
- 인증 성공 후 WebSocket으로 업그레이드합니다.
- 수신 패킷 최대 크기는 4096바이트입니다.
- Ping/Pong으로 연결 상태를 확인합니다.
- 송신 전용 `writePump()` 고루틴을 실행합니다.

동일 플레이어의 기존 연결이 있으면 기존 Client를 닫고 새 연결을 등록합니다.

## 4. 방 입장과 재접속

`RoomManager.Join()`은 플레이어가 이미 방에 있는지 먼저 확인합니다.

### 재접속인 경우

- 기존 방의 재접속 유예 타이머를 중지합니다.
- 기존 Member에 새 Client를 연결합니다.
- 이전 이동 입력 큐와 입력 순서 번호를 초기화합니다.
- 현재 스냅샷을 전송합니다.
- 현재 바닥에 남아 있는 경험치 보석을 다시 전송합니다.
- 미완료 카드 선택지가 있으면 다시 전송합니다.

### 신규 입장인 경우

- 시작 전이고 정원이 남은 방을 찾습니다.
- 입장 가능한 방이 없으면 새 Room을 만듭니다.
- 새 Room의 `run()` 고루틴을 시작합니다.
- 사용하지 않는 스폰 포인트를 배정합니다.
- 기존 방원에게 PlayerEnter를 알리고, 신규 접속자에게 현재 스냅샷을 전송합니다.

방 정원은 최대 6명입니다.

## 5. 연결 종료와 재접속 유예

비정상적인 연결 종료는 즉시 방에서 제거하지 않고 재접속 유예 처리를 시작합니다. 유예 시간은 15초입니다.

정상 WebSocket 종료 코드(1000)를 읽은 경우에는 `LeaveNow()`로 즉시 퇴장 처리합니다.

재접속 유예가 끝나면 Member와 `playerRooms` 기록을 제거합니다. 방이 비면 Room의 stop 채널을 닫고 틱 고루틴을 종료합니다.

매치가 끝난 방은 종료 대기 후 `closeRoom()`에서 접속자 연결과 방 데이터를 정리합니다.

## 6. 클라이언트 패킷 처리

WebSocket은 바이너리 메시지만 처리합니다.

현재 서버는 우선 `ClientMessage`로 해석합니다.

- `input`: 이동 입력 처리
- `attack`: 공격 방향과 오토에임 여부 처리
- `select_card`: 카드 선택 처리

새 패킷 포장지로 해석되지 않는 경우에는 기존 `PlayerInput` 직접 패킷으로 한 번 더 해석하는 호환 경로가 있습니다.

## 7. Room 고정 틱

Room은 50ms 간격으로 게임 상태를 진행합니다. 즉 초당 20회입니다.

틱 처리에는 입력 처리, 매치 시작 대기, 플레이어 이동, 몬스터 AI, 투사체, 보석, 자기장, 부활, 카드 자동 선택, 매치 종료 판정 등이 포함됩니다. 상태가 변경되면 `dirty`를 표시하고, 틱 루프에서 `RoomSnapshot`을 만들어 연결된 플레이어들에게 방송합니다.

서버가 늦어졌을 때 따라잡는 틱 수는 최대 3회로 제한합니다. 과도하게 밀린 경우에는 기준 시각을 현재로 재설정합니다.
