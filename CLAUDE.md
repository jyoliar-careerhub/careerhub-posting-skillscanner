# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 프로젝트 개요

채용공고에서 정규식 기반으로 요구 스킬을 스캔하는 Go gRPC 클라이언트 서비스.
원격 gRPC 서버(CareerHub 백엔드)로부터 채용공고와 스킬 목록을 스트리밍 받아 매칭 후 결과를 다시 서버로 전송한다.

## 빌드 및 실행 명령어

```bash
make build          # Go 바이너리(myapp) 컴파일
make run            # 빌드 후 실행 (GRPC_ENDPOINT 환경변수 필요)
make test           # 전체 테스트 실행 (go test -p 1 -timeout 300s ./...)
make clean          # 바이너리 제거 및 go clean
```

**gRPC 재생성 타겟은 없다** — proto는 이 저장소에 없고, provider가 공표한 계약 모듈을 `go.mod`의 태그 핀으로 결합한다(아래 참조).

단일 테스트 실행:
```bash
go test -run TestFunctionName ./careerhub/posting_service/skillscanner/...
```

## 아키텍처

**진입점:** `careerhub/posting_service/skillscanner/main.go`
- 환경변수(`GRPC_ENDPOINT`)로 gRPC 서버에 연결
- 두 단계 스캔 수행: 새 스킬 기준 기존 공고 스캔 → 새 공고 기준 기존 스킬 스캔

**주요 패키지:**

| 패키지 | 역할 |
|--------|------|
| `app` | 핵심 비즈니스 로직. gRPC 스트림으로 공고/스킬 조회 후 매칭 결과 전송 |
| `regexp_utils` | 스킬명 정규식 매칭. 전처리(특수문자 이스케이프, 대소문자 무시), 단어 경계/접두어 매칭 지원 |
| `scanner_grpc` | **이 저장소에 없다.** provider가 공표한 계약 모듈 `github.com/jyoliar-careerhub/careerhub-posting-service/api/scanner`를 `go.mod`가 태그로 핀한다(ADR-0020 — 계약 원천은 provider 저장소). Go 패키지 이름이 `scanner_grpc`라 import에 별칭을 명시한다. 계약이 바뀌면 provider가 새 좌표를 공표하고 이 저장소는 핀을 올린다. 저장소가 private이라 `GOPRIVATE=github.com/jyoliar-careerhub/*`와 자격증명이 필요하다 |
| `vars` | 환경변수 로딩 |
| `logger` | stdout + HTTP API 이중 출력 로거 |

**정규식 매칭 전략:**
- `InitializeOnlyWordRegex`: 단어 경계 매칭 (예: "java"가 "javascript" 매칭 방지)
- `InitializePrefixRegex`: 접두어 매칭 (예: "java"가 "javascript" 매칭 허용)
- 특수문자(`+`, `(`, `)`) 이스케이프, 공백은 `\s*`로 변환, `(?i)` 대소문자 무시

**열거형 패턴:** `goutils`의 제네릭 `Enum[T]`을 사용한 타입 안전 열거형 (`ScanTarget`, `SkillFrom`)

## 의존성

- Go 1.21 / gRPC (`google.golang.org/grpc`) / Protocol Buffers
- `github.com/jae2274/goutils` — 로깅(`llog`), 에러 래핑(`terr`), 열거형, 유틸리티
- `github.com/stretchr/testify` — 테스트 어서션

## 환경변수

| 변수 | 설명 |
|------|------|
| `GRPC_ENDPOINT` | gRPC 서버 주소 (예: `localhost:50051`) |


## 문서 파일명 규칙

`docs/` 디렉토리의 문서 파일명은 `YYMMDDHHmm_제목.md` 형식으로 작성합니다. prefix는 문서 최초 생성 시각(KST)을 나타내며, 이를 통해 파일명 정렬만으로 생성 시간순 정렬이 가능합니다.

```
예시: 2603251254_refactoring-plan.md  (2026년 3월 25일 12시 54분 생성)
```

## 문서 작성 포맷

`docs/` 디렉토리에 계획서·분석서 등 문서를 작성할 때 아래 헤더를 반드시 포함합니다:

```markdown
# 문서 제목

**작성일**: YYYY-MM-DD HH:MM (KST)
**최종 수정일**: YYYY-MM-DD HH:MM (KST)
**대상 서비스**: 해당 문서가 다루는 서비스 목록 (쉼표 구분)

---
```

- 날짜와 시간은 한국 표준시(KST, UTC+9) 기준으로 기록합니다.
- 문서를 수정할 때마다 **최종 수정일**을 갱신합니다.
