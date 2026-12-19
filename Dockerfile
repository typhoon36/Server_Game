# ============================================================
#  Dockerfile : Go 서버를 "빌드용 방"에서 만들고, 결과물만 "실행용 작은 방"에 옮겨 담습니다. (멀티 스테이지)
#  빌드용 방에는 Go 컴파일러가 들어 있어 크지만, 실행용 방에는 완성된 실행 파일만 있어 매우 작고 안전합니다.
# ============================================================

# ---------- [1단계] 빌드용 방 ----------
# Go 컴파일러가 들어 있는 최신 버전 이미지를 가져옵니다. (go.mod 요구 버전 자동 충족)
FROM golang:alpine AS builder

# 이 방에서 작업할 폴더를 정합니다.
WORKDIR /src

# 먼저 의존성 목록(go.mod, go.sum)만 복사합니다. (소스가 바뀌어도 라이브러리 다운로드를 다시 하지 않아 빌드가 빨라집니다)
COPY go.mod go.sum ./

# 필요한 외부 라이브러리를 내려받습니다.
RUN go mod download

# 나머지 소스코드(main.go, protocol.pb.go 등)를 전부 복사합니다.
COPY . .

# 실행 파일을 만듭니다.
#  CGO_ENABLED=0 : C 라이브러리 없이 "정적 실행 파일"로 만듭니다. (아주 작은 실행용 방에서도 돌아가게 하는 핵심 설정)
#  -trimpath     : 내 PC의 폴더 경로 정보를 실행 파일에서 지웁니다.
#  -ldflags      : -s -w 는 디버그 정보를 빼서 파일 크기를 줄입니다.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gameserver ./server

# ---------- [2단계] 실행용 작은 방 ----------
# 셸도 패키지 관리자도 거의 없는 최소 이미지입니다. (공격 대상이 적어 보안에 유리합니다)
# nonroot 판은 관리자 권한이 아닌 일반 사용자로 프로그램을 실행합니다.
FROM gcr.io/distroless/static-debian12:nonroot

# 실행 파일이 놓일 폴더를 정합니다.
WORKDIR /app

# 빌드용 방에서 만든 완성된 실행 파일만 복사해 옵니다.
COPY --from=builder /out/gameserver /app/gameserver

# 이 컨테이너가 8080 포트를 쓴다고 알려 주는 표시입니다. (실제 외부 공개는 compose 에서 정합니다)
EXPOSE 8080

# 컨테이너가 켜지면 실행할 명령입니다.
ENTRYPOINT ["/app/gameserver"]