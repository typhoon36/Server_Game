# 실행 및 배포 구성

## 1. 구성 파일

| 파일 | 역할 |
|---|---|
| `Dockerfile` | Go 서버 멀티 스테이지 빌드 |
| `docker-compose.yml` | Go 서버, Caddy, PostgreSQL, Redis 실행 |
| `Caddyfile` | HTTPS/WSS 요청을 Go 서버로 프록시 |
| `.gitignore` | `.env` 등 로컬 설정 파일 제외 |
| `go.mod` / `go.sum` | Go 모듈 및 의존성 버전 관리 |

## 2. Docker Compose 서비스

| 서비스 | 이미지/빌드 | 내부 역할 |
|---|---|---|
| `postgres` | `postgres:16-alpine` | 플레이어 데이터 저장 |
| `redis` | `redis:7-alpine` | 세션 토큰 저장 |
| `gameserver` | 현재 폴더의 Dockerfile | 게임 서버 |
| `caddy` | `caddy:2-alpine` | 외부 HTTPS/WSS 진입점 |

Compose 구성에서 외부 포트를 공개하는 서비스는 Caddy입니다.

- TCP 80: HTTP 및 인증서 발급 관련 요청
- TCP 443: HTTPS/WSS
- UDP 443: HTTP/3

PostgreSQL과 Redis는 `backend` Docker 네트워크에 연결되며 Compose 파일에 호스트 포트 매핑이 없습니다.

## 3. 환경변수

현재 소스 및 Compose 파일에서 확인되는 주요 환경변수입니다.

| 변수 | 사용 위치 | 설명 |
|---|---|---|
| `POSTGRES_DB` | Compose | 생성할 DB 이름 |
| `POSTGRES_USER` | Compose | DB 사용자 |
| `POSTGRES_PASSWORD` | Compose | DB 비밀번호 |
| `REDIS_PASSWORD` | Compose 및 Go | Redis 인증 비밀번호 |
| `DATABASE_URL` | Go 서버 | PostgreSQL 연결 문자열 |
| `REDIS_ADDR` | Go 서버 | Redis 주소. 기본값은 `127.0.0.1:6379` |
| `GAME_LISTEN_ADDR` | Go 서버 | HTTP 서버 주소. 기본값은 `:8080` |
| `SITE_ADDRESS` | Caddy | 인증서에 사용할 도메인 또는 localhost |
| `ALLOW_QUERY_TOKEN` | Go 서버 | true일 때 WebSocket 쿼리 토큰 허용 |

`DATABASE_URL`과 `REDIS_PASSWORD`는 Go 서버 시작 시 필수 값으로 검사됩니다.

`.env`는 비밀번호가 들어가는 로컬 설정 파일이므로 저장소에 커밋하지 않아야 합니다. 현재 `.gitignore`에도 `.env`가 등록되어 있습니다.

## 4. 실행 순서

저장소의 Compose 주석에 안내된 실행 명령은 다음과 같습니다.

```bash
docker compose up -d --build
```

Compose는 PostgreSQL과 Redis의 healthcheck가 healthy가 된 후 Go 서버를 시작하도록 설정되어 있습니다. Caddy는 Go 서버에 의존합니다.

## 5. Go 서버 컨테이너 빌드

Dockerfile은 멀티 스테이지 방식입니다.

1. `golang:alpine` 빌드 단계에서 모듈을 다운로드하고 Go 실행 파일을 빌드합니다.
2. `CGO_ENABLED=0`으로 정적 실행 파일을 만듭니다.
3. 최종 단계는 `gcr.io/distroless/static-debian12:nonroot`를 사용합니다.
4. 빌드 결과물 `/app/gameserver`만 최종 이미지로 복사해 실행합니다.

## 6. Caddy 동작

Caddyfile은 `{$SITE_ADDRESS}`를 사이트 주소로 사용하고, 모든 요청을 `gameserver:8080`으로 전달합니다.

- `SITE_ADDRESS=localhost`: 로컬 테스트용
- 실제 도메인: 도메인 DNS가 서버 공인 IP를 가리키고 80/443 포트가 외부에서 접근 가능해야 정식 인증서를 발급받을 수 있습니다.

## 7. 확인 사항

이 문서는 구성 파일을 읽어 정리한 것이며, 실제 Docker 빌드나 클라우드 배포를 실행해 검증한 결과는 아닙니다. 배포 전에는 `.env` 값, DNS, 방화벽, 볼륨 백업, 컨테이너 로그를 별도로 확인해야 합니다.
