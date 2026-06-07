
# 커넥티드 2조

## 프로젝트

- 프로젝트명: ContextAware Voice Home Hub for webOS
- 목표: 사용자 프로필, 음성 명령, 개인화 런처, IoT 상태 알림, 어르신 안심 모드를 결합한 webOS 첫화면 경험 구현
- 핵심 컨셉: TV 첫화면이 현재 사용자와 집 상태를 기준으로 앱/추천/광고/가전 알림/안심 카드를 재구성하는 홈 허브

## 문서

- [팀 조직도](document/01.팀%20조직도.md)
- [상세 프로젝트 제안서](document/02.프로젝트%20제안서.md)
- [시스템 아키텍처](document/03.아키텍처.md)
- [webOS TV 실습실 배포 가이드](docs/webos-tv-demo.md)
- [개발 로드맵](roadmap.md)

## 구현 범위 요약

- webOS 스타일 앱 런처 및 앱 리스트 관리
- 로그인 및 사용자별 개인화 홈 구성
- 사용자 프로필 기반 홈 개인화 및 리모컨 방향키 기반 선택 이동
- Push-to-Talk 기반 음성 명령, 로컬 우선 intent 처리, OpenAI Realtime fallback 준비
- 상황 카드와 원클릭 루틴 실행
- 자동 미디어 재생, 시계, 날씨, 볼륨 조절
- 구독 가전 상태 알림 및 홈 허브 이벤트 피드
- 어르신 전용 UI, TV 미사용 안부 확인, 보호자 알림, 응급상황 mock 신고 플로우
- 백엔드 API, 프론트엔드 UI, 테스트 코드 동시 구축

## 현재 상태

- 상세 제안서 확장 완료
- 백엔드, 프론트엔드, 테스트 에이전트용 로드맵 작성 완료
- Phase 0 백엔드/프론트엔드 스캐폴드 완료
- Phase 1 백엔드 홈 계약 구현: 로그인, 앱 순서/실행, IoT 이벤트, 음성 intent, 루틴, 추천/광고, 어르신 안심, 응급 mock API
- Phase 1 프론트엔드 구현: API 연동, 앱 편집, 추천 rail, 광고 슬롯, 알림 읽음, 음성/루틴 결과, 응급 카운트다운, 네트워크 fallback
- Phase 4 완료: OpenAI Realtime fallback adapter와 webOS build artifact smoke test

## 개발 실행

### Backend

```bash
cd backend
go test ./...
go run ./cmd/server
```

### Frontend

```bash
cd frontend
npm install
npm run dev
npm run build
npm run test:webos-smoke
```

Phase 0에서는 Go 백엔드가 외부 의존성 없이 동작하고, 프론트엔드는 Enact + Sandstone 구조와 webOS app metadata를 먼저 고정한다.
