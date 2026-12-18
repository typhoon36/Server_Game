# Server_Game 기술 문서

이 문서는 `typhoon36/Server_Game` 저장소의 현재 `main` 브랜치 소스를 읽고 정리한 기술 문서입니다.

- 저장소: https://github.com/typhoon36/Server_Game
- 기준 브랜치: `main`
- 확인 기준 커밋: `94d321b91a20bcc52b6e40db9667ddd5c3b69b27`
- 문서 작성 기준: 2026-12-18에 확인한 소스

> 이 문서는 현재 코드에서 확인되는 동작을 설명합니다. 기획서에만 존재하거나 Unity 클라이언트에서 구현되어야 하는 내용은 서버 구현으로 간주하지 않습니다.

## 문서 목록

| 문서 | 설명 |
|---|---|
| [architecture.md](architecture.md) | 서버 전체 구조, 구성 요소, 데이터 저장소 |
| [server-flow.md](server-flow.md) | 로그인부터 WebSocket 접속, 방 입장, 게임 루프까지의 실행 흐름 |
| [protocol.md](protocol.md) | Protobuf 메시지와 클라이언트·서버 통신 규칙 |
| [gameplay.md](gameplay.md) | 현재 서버에 구현된 매치, 이동, 전투, 몬스터, 성장 규칙 |
| [deployment.md](deployment.md) | Docker Compose, Caddy, PostgreSQL, Redis 실행 구성 |
| [source-map.md](source-map.md) | 주요 소스 파일과 코드 영역 안내, 확인이 필요한 사항 |

## 프로젝트 한눈에 보기

- 서버 언어: Go
- 실시간 통신: Gorilla WebSocket
- 패킷 직렬화: Protocol Buffers
- 영구 데이터: PostgreSQL
- 세션 저장: Redis
- 배포 구성: Docker Compose + Caddy
- 게임 진행: 방별 고정 틱 루프, 20Hz(50ms)
- 방 정원: 최대 6명

## 문서 읽는 순서

처음 보는 개발자는 `architecture.md` → `server-flow.md` → `protocol.md` → `gameplay.md` 순서로 읽는 것을 권장합니다. 서버를 실행하려는 경우에는 `deployment.md`를 확인하세요.

## 현재 소스에서 확인하지 못한 항목

- Unity 클라이언트 소스는 이 저장소에서 확인하지 못했습니다.
- 자동화 테스트 파일(`main_test.go`)은 현재 저장소 경로에서 확인되지 않았습니다.
- 빌드 및 실제 접속 테스트를 이 문서 작성 과정에서 실행하지 않았습니다.
- 서버 메모리에 존재하는 몬스터의 전체 상태를 전달하는 별도 Protobuf 메시지는 현재 `protocol.proto`에서 확인되지 않았습니다.
