# 네트워크 프로토콜

## 1. 기본 규칙

- 정의 파일: `protocol.proto`
- 문법: `proto3`
- Protobuf 패킷은 바이너리로 전송합니다.
- HTTP 로그인 응답의 Content-Type은 `application/x-protobuf`입니다.
- WebSocket에서는 Binary Message만 처리합니다.
- Unity C# 네임스페이스는 `GameProtocol`입니다.
- Go 생성 코드의 패키지는 `main`입니다.

Protobuf 필드 번호는 이미 배포된 클라이언트와의 호환성에 영향을 줍니다. 기존 필드 번호를 임의로 바꾸거나 재사용하지 않아야 합니다.

## 2. 로그인 패킷

| 메시지 | 방향 | 주요 필드 |
|---|---|---|
| `LoginRequest` | Unity → Server | `device_id` |
| `LoginResponse` | Server → Unity | `success`, `player_id`, `message`, `session_token` |

로그인 요청은 HTTP POST `/login`의 본문으로 전달됩니다.

## 3. 클라이언트 → 서버

### ClientMessage

WebSocket에서 사용하는 기본 패킷 포장지입니다. `oneof payload`이므로 한 패킷에는 아래 항목 중 하나가 들어갑니다.

| payload | 메시지 | 용도 |
|---|---|---|
| `input` | `PlayerInput` | 이동 방향과 입력 순서 번호 |
| `attack` | `PlayerAttack` | 공격 방향 및 오토에임 여부 |
| `select_card` | `SelectCard` | 서버가 제시한 카드 후보의 인덱스 선택 |

### PlayerInput

- `input_x`: 좌우 이동 입력
- `input_z`: 앞뒤 이동 입력
- `sequence_id`: 입력 순서 번호

서버는 입력 벡터의 길이가 1을 넘으면 정규화합니다. 중복되거나 오래된 입력 순서 번호는 버립니다.

### PlayerAttack

- `dir_x`, `dir_z`: 공격 방향
- `is_auto_aim`: 오토에임 요청 여부

명중 판정과 실제 피해는 서버가 수행합니다. 클라이언트가 명중 결과를 직접 전달하는 메시지는 아닙니다.

### SelectCard

- `card_index`: 서버가 보낸 `LevelUpChoices.card_ids` 배열의 인덱스

서버는 현재 대기 중인 선택지가 있는지, 인덱스가 유효한지 검사합니다.

## 4. 서버 → 클라이언트

### ServerMessage

서버가 보내는 패킷 포장지입니다.

| payload 번호 | payload | 메시지 | 용도 |
|---:|---|---|---|
| 1 | `snapshot` | `RoomSnapshot` | 방 전체 상태 |
| 2 | `enter` | `PlayerEnter` | 플레이어 입장 |
| 3 | `leave` | `PlayerLeave` | 플레이어 퇴장 |
| 4 | `correction` | `PositionCorrection` | 구버전 호환용 위치 보정 |
| 5 | `spawn_gem` | `SpawnGem` | 경험치 보석 생성 |
| 6 | `collect_gem` | `CollectGem` | 경험치 보석 획득 |
| 7 | `level_up_choices` | `LevelUpChoices` | 개인 카드 선택지 |
| 8 | `match_end` | `MatchEnd` | 매치 결과 |

### RoomSnapshot 구성

| 필드 | 내용 |
|---|---|
| `players` | 방 안 플레이어 상태 목록 |
| `server_tick` | 서버 틱 번호 |
| `projectiles` | 현재 투사체 목록 |
| `safe_bound` | 사각형 안전 구역의 반변 길이 |
| `match_time` | 매치 경과 시간(초) |
| `phase` | 현재 페이즈 |

`PlayerState`에는 플레이어 ID, 위치, 마지막 처리 입력 번호, 체력, 레벨, 경험치, 사망 여부, 보유 카드 ID가 포함됩니다.

### 성장 및 결과 메시지

- `SpawnGem`: 보석 ID, 위치, 획득 경험치
- `CollectGem`: 보석 ID, 획득 플레이어 ID
- `LevelUpChoices`: 대상 플레이어 ID와 카드 ID 후보 목록
- `MatchEnd`: 우승자 ID와 최종 순위 목록
- `RankEntry`: 순위, 플레이어 ID, 생존 시간, 킬 수

`LevelUpChoices`는 서버 코드에서 대상 플레이어 한 명에게만 전송합니다.

## 5. 구버전 호환

서버는 `ClientMessage` 파싱에 실패하거나 payload가 없는 경우 기존 `PlayerInput` 메시지 형식으로 다시 파싱합니다.

`MoveSync`와 `PositionCorrection`은 프로토콜에 남아 있지만 주석상 구버전 호환 목적이며, 현재 서버가 사용하지 않는다고 명시되어 있습니다.

## 6. 현재 프로토콜에서 확인되지 않는 데이터

서버 코드에는 몬스터(`mob`) 상태와 AI가 존재하지만 `protocol.proto`에는 몬스터 상태를 담는 별도 메시지나 `RoomSnapshot` 필드가 없습니다. 따라서 현재 확인한 프로토콜만으로는 몬스터의 위치·체력·생존 상태를 스냅샷으로 전달한다고 볼 수 없습니다.

또한 현재 스냅샷에는 C09 수호 구체와 C10 유성 장판의 별도 상태 메시지가 없습니다. 클라이언트에서 이 효과들을 표현하는 방식은 Unity 구현 및 서버의 추가 이벤트 전송 여부를 확인해야 합니다.
