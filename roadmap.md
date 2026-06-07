# ContextAware Voice Home Hub for webOS Roadmap

## 1. 목적

이 문서는 백엔드, 프론트엔드, 테스트 에이전트가 같은 목표와 계약을 기준으로 작업하도록 만든 실행 로드맵이다. 최종 결과물은 단순 대시보드가 아니라 사용자 프로필을 인식하고, 음성 명령으로 루틴을 실행하며, IoT 가전 알림과 어르신 안심 신호까지 표시하는 webOS 첫화면 홈 허브다.

## 2. 제품 방향

- 제품명: ContextAware Voice Home Hub for webOS
- 핵심 가치: 사용자 프로필 개인화, 음성 명령, 상황 카드, 원클릭 루틴, 홈 IoT 허브, 어르신 안심 모드
- 데모 핵심 장면: 사용자 프로필 전환으로 홈 구성이 바뀌고, 음성 명령으로 루틴이 실행되며, 어르신 안심 모드에서 응급상황 mock 알림이 동작한다.
- 구현 우선순위: 데모 가능한 end-to-end 흐름을 먼저 완성한 뒤 세부 기능을 보강한다.
- 음성 구현 원칙: P0는 로컬 intent matcher와 transcript mock으로 처리하고, 클라우드 Realtime API는 P2 fallback으로 둔다.
- 안전 구현 원칙: 실제 119 자동 신고는 구현하지 않고, 확인 카운트다운과 보호자 알림 mock 이벤트로 검증한다.

## 3. 전체 개발 흐름

```mermaid
flowchart TD
    A["문서와 요구사항 확정"] --> B["백엔드 API 계약 정의"]
    B --> C["DB 모델 및 seed 데이터 구현"]
    B --> D["프론트엔드 화면 구조 구현"]
    C --> E["홈 구성 API 구현"]
    D --> F["앱 런처와 방향키 기반 선택 이동 구현"]
    E --> G["IoT 이벤트 API 구현"]
    F --> H["음성 명령과 루틴 구현"]
    G --> H
    H --> I["어르신 안심 모드 구현"]
    I --> J["프론트엔드 API 연동"]
    J --> K["API 테스트와 컴포넌트 테스트"]
    K --> L["E2E 데모 플로우 검증"]
    L --> M["발표용 시나리오와 polish"]
```

## 4. 권장 저장소 구조

```text
.
├── backend/
│   ├── app/
│   │   ├── api/
│   │   │   └── v1/
│   │   ├── core/
│   │   ├── models/
│   │   ├── schemas/
│   │   ├── services/
│   │   └── providers/
│   │       ├── voice/
│   │       └── notifications/
│   ├── tests/
│   └── migrations/
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   ├── hooks/
│   │   ├── services/
│   │   └── test/
│   └── e2e/
├── document/
└── roadmap.md
```

## 5. API 계약

모든 API는 `/api/v1` prefix를 사용한다. 응답은 아래 표준 포맷을 따른다.

```json
{
  "success": true,
  "data": {},
  "error": null
}
```

에러 응답은 내부 stack trace를 노출하지 않는다.

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request."
  }
}
```

| Method | Endpoint | 담당 | 우선순위 | 테스트 |
|---|---|---|---:|---|
| POST | `/api/v1/auth/login` | Backend | P0 | 필수 |
| GET | `/api/v1/profiles/me/home` | Backend | P0 | 필수 |
| GET | `/api/v1/apps` | Backend | P0 | 필수 |
| PATCH | `/api/v1/profiles/me/apps/order` | Backend | P0 | 필수 |
| POST | `/api/v1/apps/{app_id}/launch` | Backend | P1 | 필수 |
| GET | `/api/v1/devices` | Backend | P0 | 필수 |
| GET | `/api/v1/devices/events` | Backend | P0 | 필수 |
| POST | `/api/v1/devices/events` | Backend | P0 | 필수 |
| PATCH | `/api/v1/devices/events/{event_id}/read` | Backend | P1 | 필수 |
| GET | `/api/v1/recommendations` | Backend | P1 | 권장 |
| GET | `/api/v1/ads/home` | Backend | P1 | 권장 |
| POST | `/api/v1/voice/commands` | Backend | P1 | 필수 |
| POST | `/api/v1/voice/realtime/session` | Backend | P2 | 권장 |
| GET | `/api/v1/home/cards` | Backend | P1 | 필수 |
| GET | `/api/v1/routines` | Backend | P1 | 필수 |
| POST | `/api/v1/routines/{routine_id}/run` | Backend | P1 | 필수 |
| GET | `/api/v1/senior/checkins` | Backend | P1 | 필수 |
| POST | `/api/v1/senior/checkins/{checkin_id}/respond` | Backend | P1 | 필수 |
| POST | `/api/v1/emergency/events` | Backend | P1 | 필수 |
| POST | `/api/v1/emergency/events/{event_id}/cancel` | Backend | P1 | 필수 |
| POST | `/api/v1/notifications/guardian/mock` | Backend | P2 | 권장 |

## 6. 데이터 모델 작업 순서

```mermaid
erDiagram
    USERS ||--o{ PROFILES : owns
    PROFILES ||--o{ USER_APP_LAYOUTS : configures
    APPS ||--o{ USER_APP_LAYOUTS : placed_in
    PROFILES ||--o{ DEVICE_SUBSCRIPTIONS : subscribes
    DEVICES ||--o{ DEVICE_SUBSCRIPTIONS : linked_to
    DEVICES ||--o{ DEVICE_EVENTS : emits
    PROFILES ||--o{ HOME_CARDS : receives
    PROFILES ||--o{ ROUTINES : can_run
    ROUTINES ||--o{ ROUTINE_ACTIONS : includes
    PROFILES ||--o{ VOICE_COMMAND_LOGS : speaks
    PROFILES ||--o{ GUARDIANS : protected_by
    PROFILES ||--o{ SENIOR_CHECKINS : answers
    PROFILES ||--o{ EMERGENCY_EVENTS : triggers
    PROFILES ||--o{ RECOMMENDATIONS : receives
    MEDIA_CONTENTS ||--o{ RECOMMENDATIONS : targets
    PROFILES ||--o{ AD_IMPRESSIONS : sees
    ADS ||--o{ AD_IMPRESSIONS : displayed
```

1. `users`, `profiles`
2. `apps`, `user_app_layouts`
3. `devices`, `device_subscriptions`, `device_events`
4. `home_cards`, `routines`, `routine_actions`
5. `voice_command_logs`
6. `guardians`, `senior_checkins`, `emergency_events`
7. `media_contents`, `recommendations`
8. `ads`, `ad_impressions`

DB 구현 규칙:

- PK/FK는 SQLite 호환성을 고려해 string 36 길이 UUID를 기본으로 한다.
- schema, service, API router를 분리한다.
- create schema와 update schema를 분리한다.
- 비즈니스 로직은 API layer가 아니라 service layer에 둔다.
- pagination이 필요한 목록 API는 unbounded query를 피한다.

## 7. 백엔드 에이전트 작업

### 7.1. P0 작업

- 프로젝트 기본 서버 구조 생성
- `/api/v1/auth/login` 구현
- `/api/v1/profiles/me/home` 구현
- 앱 목록 조회 및 앱 순서 변경 구현
- 가전 목록, 가전 이벤트 조회, 가전 이벤트 생성 구현
- seed 데이터 작성
- API 테스트 작성

### 7.2. P1 작업

- 앱 실행 이벤트 기록
- 가전 이벤트 읽음 처리
- 음성 명령 intent 처리
- 상황 카드 조회
- 루틴 조회 및 실행
- 어르신 안부 확인 조회 및 응답
- 응급 이벤트 생성 및 취소
- 추천 콘텐츠 조회
- 홈 광고 슬롯 조회
- 에러 코드 표준화

### 7.3. 백엔드 완료 조건

- 모든 P0 API가 정상 응답한다.
- 모든 P0 API 테스트가 통과한다.
- 잘못된 입력은 validation error로 응답한다.
- stack trace가 API 응답에 노출되지 않는다.
- seed 데이터만으로 데모 플로우가 가능하다.
- 응급 명령은 즉시 외부 신고로 이어지지 않고 확인/취소 가능한 상태로 생성된다.

## 8. 프론트엔드 에이전트 작업

### 8.1. P0 화면

- Enact + Sandstone + TypeScript skeleton
- webOS `appinfo.json` 및 Simulator 실행 smoke test
- 로그인 또는 데모 프로필 선택 화면
- webOS 홈 shell
- 프로필별 앱 런처
- 자동 재생 미디어 영역
- 시계, 날씨, 볼륨 상태 영역
- 가전 알림 패널
- 리모컨, 키보드, 테스트 mock 입력 controller
- Push-to-Talk 음성 명령 패널
- 상황 카드와 루틴 실행 카드
- 어르신 전용 큰 글씨 홈 화면

### 8.2. P1 화면

- 앱 리스트 편집 모드
- 추천 콘텐츠 rail
- 광고 배너 슬롯
- 알림 읽음 처리
- 응급 확인 카운트다운
- 보호자 알림 mock 결과 화면
- Why This Home 설명 카드
- 네트워크 오류 fallback

### 8.3. 프론트엔드 상태 흐름

```mermaid
stateDiagram-v2
    [*] --> Boot
    Boot --> LoginRequired
    LoginRequired --> GuestHome
    LoginRequired --> ProfileHome
    ProfileHome --> HomeControlActive
    GuestHome --> HomeControlActive
    HomeControlActive --> AppSelected
    AppSelected --> AppLaunched
    HomeControlActive --> VoiceListening
    VoiceListening --> RoutineConfirm
    RoutineConfirm --> RoutineExecuted
    ProfileHome --> AppEditMode
    AppEditMode --> ProfileHome
    ProfileHome --> DeviceAlertVisible
    DeviceAlertVisible --> ProfileHome
    ProfileHome --> SeniorCheckinVisible
    SeniorCheckinVisible --> EmergencyConfirm
    EmergencyConfirm --> GuardianAlertMocked
```

### 8.4. 프론트엔드 완료 조건

- seed 데이터 기반으로 첫화면이 렌더링된다.
- 리모컨, 키보드, 테스트 mock 입력으로 현재 선택된 앱 타일이 좌우 이동한다.
- 앱 타일 선택과 실행 액션이 가능하다.
- Push-to-Talk 버튼으로 음성 명령 mock을 실행할 수 있다.
- 루틴 카드를 실행하면 action 결과가 표시된다.
- 어르신 프로필에서 큰 글씨 UI와 안부 확인 카드가 표시된다.
- 가전 이벤트가 UI에 표시된다.
- 모바일보다 TV 화면 비율을 우선 고려하되, 일반 브라우저에서도 깨지지 않는다.
- 핵심 컴포넌트 테스트가 존재한다.

## 9. 테스트 에이전트 작업

### 9.1. API 테스트

- `test_login_success`
- `test_login_invalid_credentials`
- `test_get_home_returns_profile_layout`
- `test_update_app_order_persists_positions`
- `test_create_device_event_returns_latest_event`
- `test_mark_device_event_read`
- `test_parse_voice_command_runs_routine`
- `test_guest_cannot_run_private_routine`
- `test_senior_checkin_missing_creates_guardian_alert`
- `test_emergency_event_can_be_cancelled_before_escalation`

### 9.2. 프론트엔드 테스트

- `renders_personalized_home`
- `moves_selection_with_direction_input_mock`
- `opens_app_edit_mode`
- `shows_device_alert`
- `shows_voice_command_panel`
- `runs_routine_from_voice_intent`
- `renders_senior_mode_large_text`
- `shows_emergency_countdown_and_cancel`
- `handles_empty_device_events`
- `shows_network_error_fallback`

### 9.3. E2E 테스트

```mermaid
sequenceDiagram
    participant E2E as E2E Test
    participant FE as Frontend
    participant BE as Backend

    E2E->>FE: Open app
    E2E->>FE: Select demo user
    FE->>BE: POST /api/v1/auth/login
    BE-->>FE: Auth token and profile
    FE->>BE: GET /api/v1/profiles/me/home
    BE-->>FE: Home data
    E2E->>FE: Send direction input left
    FE-->>E2E: Selection moves left
    E2E->>FE: Send direction input right
    FE-->>E2E: Selection moves right
    E2E->>BE: POST /api/v1/devices/events
    FE->>BE: GET /api/v1/devices/events
    BE-->>FE: Device alert
    FE-->>E2E: Alert visible
    E2E->>FE: Send voice command "영화 모드 실행"
    FE->>BE: POST /api/v1/voice/commands
    BE-->>FE: Routine intent
    FE->>BE: POST /api/v1/routines/{routine_id}/run
    BE-->>FE: Routine actions
    E2E->>FE: Switch to senior profile
    FE->>BE: GET /api/v1/profiles/me/home
    BE-->>FE: Senior home data
    E2E->>FE: Send emergency command "119 불러줘"
    FE->>BE: POST /api/v1/emergency/events
    BE-->>FE: Emergency countdown
    FE-->>E2E: Countdown visible
```

### 9.4. 테스트 완료 조건

- 백엔드 P0 API 테스트 통과
- 백엔드 P1 음성, 루틴, 어르신 안심 API 테스트 통과
- 프론트엔드 P0/P1 컴포넌트 테스트 통과
- E2E 데모 플로우 통과
- 실패 케이스가 최소 하나 이상 포함됨
- 테스트 이름은 기능과 시나리오를 함께 드러냄

## 10. 통합 마일스톤

```mermaid
gantt
    title ContextAware Voice Home Hub Development Plan
    dateFormat  YYYY-MM-DD
    section Planning
    상세 요구사항 정리           :done, req, 2026-05-11, 1d
    API 계약 확정                :api-contract, 2026-05-12, 2d
    section Backend
    DB 모델과 seed 데이터         :backend-db, after api-contract, 3d
    P0 API 구현                  :backend-api, after backend-db, 5d
    음성/루틴/안심 API            :voice-api, after backend-api, 3d
    백엔드 테스트                :backend-test, after backend-api, 2d
    section Frontend
    홈 shell과 앱 런처            :frontend-shell, after api-contract, 4d
    방향키 기반 선택 이동          :selection-control, after frontend-shell, 2d
    음성 패널과 루틴 카드          :voice-ui, after selection-control, 3d
    어르신 안심 화면              :senior-ui, after voice-ui, 3d
    API 연동과 알림 패널          :frontend-api, after voice-api, 3d
    section QA
    컴포넌트 테스트              :fe-test, after senior-ui, 2d
    E2E 데모 플로우              :e2e, after frontend-api, 3d
    section Demo
    발표 시나리오 polish          :demo, after e2e, 3d
```

## 11. 에이전트 간 계약

### 11.1. 백엔드가 프론트엔드에 보장할 것

- `/api/v1/profiles/me/home`은 홈 화면 렌더링에 필요한 앱, 추천, 광고, 가전 이벤트, 날씨, 상황 카드, 루틴, 안부 확인 mock 데이터를 한 번에 제공한다.
- API 응답 필드는 camelCase 또는 snake_case 중 하나로 통일한다. 프로젝트 시작 시 하나를 선택하고 전체에 적용한다.
- seed 데이터에 최소 4개 프로필, 8개 앱, 5개 가전 이벤트, 6개 콘텐츠, 3개 광고, 5개 루틴, 3개 보호자/기관 연락처 mock, 2개 안부 확인 시나리오를 포함한다.
- 음성 명령 API는 `intent`, `slots`, `confidence`, `source`, `requiresConfirmation`을 반환한다.
- 응급 이벤트 API는 실제 외부 신고를 수행하지 않고 `pending`, `cancelled`, `guardian_notified_mock`, `emergency_mocked` 상태만 반환한다.

### 11.2. 프론트엔드가 백엔드에 보장할 것

- API 호출은 service module에 모은다.
- 선택 이동 제어는 실제 webOS 리모컨 입력 provider와 브라우저 테스트 mock provider를 교체할 수 있게 만든다.
- 음성 입력은 Push-to-Talk UI로만 시작하고, 항상 듣는 방식은 사용하지 않는다.
- 응급 명령은 확인 카운트다운, 취소 버튼, 보호자 알림 mock 결과를 모두 표시한다.
- 앱 순서 변경은 API 계약에 맞는 배열 payload로 보낸다.

### 11.3. QA가 양쪽에 요구할 것

- seed 데이터로 재현 가능한 테스트 시나리오
- 로그인 실패, 빈 알림, 네트워크 실패 등 실패 상태
- 낮은 음성 confidence, 권한 없는 루틴, 응급 이벤트 취소, 안부 미응답 escalation 상태
- E2E 테스트에서 사용할 stable selector

## 12. 데모 스크립트

1. 데모 사용자인 "학생" 프로필로 로그인한다.
2. 학생 프로필에 맞는 앱, 추천 콘텐츠, 날씨, 시계가 표시되는지 보여준다.
3. 방향키 또는 mock 입력으로 선택된 앱 타일을 이동하고 앱 실행 이벤트를 발생시킨다.
4. "영화 모드 실행" 음성 명령 mock을 보내 루틴 카드와 action 결과를 보여준다.
5. 백엔드에 세탁 완료 이벤트를 생성하고 홈 화면 알림 패널에 표시되는 것을 보여준다.
6. 손님 프로필로 전환하여 개인 앱과 민감 알림이 숨겨지는 것을 보여준다.
7. 어르신 프로필로 전환하여 큰 글씨 UI, 안부 확인 카드, 약 복용 카드를 보여준다.
8. "119 불러줘" 응급 명령 mock을 보내 확인 카운트다운과 보호자 알림 mock 결과를 보여준다.

## 13. 리스크와 대응

| 리스크 | 영향 | 대응 |
|---|---|---|
| 실시간 얼굴 좌표 제어가 무거움 | 렉으로 인한 데모 품질 저하 | P0/P1에서 제외하고 리모컨 방향키/mock 입력 기반 선택 이동으로 대체한다. |
| 백엔드와 프론트엔드 계약 불일치 | 통합 지연 | `/api/v1/profiles/me/home` 응답 예시를 먼저 고정한다. |
| IoT 실기기 연동 불가 | 차별화 약화 | 가전 이벤트 mock API와 seed 데이터로 홈 허브 경험을 재현한다. |
| 클라우드 음성 API 비용 증가 | 지속 실행 불가 | Push-to-Talk, 로컬 intent matcher, transcript mock을 P0로 사용하고 클라우드는 P2 fallback으로 둔다. |
| 응급 음성 오인식 | 오신고 또는 불필요한 불안 | 확인 카운트다운, 취소 버튼, confidence threshold, 보호자 알림 mock 단계를 둔다. |
| 어르신 데이터 프라이버시 우려 | 신뢰도 저하 | 보호자에게 상세 시청 기록이 아니라 안전 상태와 응급 이벤트만 전달한다. |
| 테스트 범위 과다 | 일정 초과 | P0 API, P0 컴포넌트, E2E 데모 플로우를 우선한다. |
| 단순 대시보드처럼 보임 | 발표 임팩트 감소 | 프로필 전환, 음성 루틴, 어르신 응급 mock 플로우를 데모 첫 1분 안에 보여준다. |

## 14. 참고 근거 체크리스트

에이전트는 구현 결정을 바꿀 때 아래 근거와 맞는지 확인한다.

| 영역 | 참고 근거 | 구현 판단 |
|---|---|---|
| 클라우드 음성 | [OpenAI voice intelligence announcement](https://openai.com/index/advancing-voice-intelligence-with-new-models-in-the-api/) | GPT-Realtime-2 계열은 P2 fallback으로만 사용한다. |
| Realtime 연결 | [OpenAI Realtime API overview](https://platform.openai.com/docs/guides/realtime/overview), [OpenAI WebRTC guide](https://developers.openai.com/api/docs/guides/realtime-webrtc), [OpenAI client secrets API](https://platform.openai.com/docs/api-reference/realtime-sessions/create-secret-response) | 브라우저 기반 실시간 음성 실험은 WebRTC와 백엔드 client secret 발급을 우선 검토한다. |
| 비용 관리 | [OpenAI API pricing](https://platform.openai.com/docs/pricing/), [OpenAI Realtime cost guide](https://platform.openai.com/docs/guides/realtime-costs) | 항상 듣는 구조를 피하고 Push-to-Talk 및 transcript mock을 기본으로 한다. |
| 로컬 speech-to-intent | [Picovoice Rhino docs](https://picovoice.ai/docs/rhino/) | TV/IoT처럼 제한된 명령 도메인은 intent matcher 또는 Rhino류 구조로 처리한다. |
| 로컬 STT | [whisper.cpp GitHub](https://github.com/ggml-org/whisper.cpp/blob/master/README.md) | 로컬 STT는 TV 앱 내부보다 companion voice server 후보로 검토한다. |
| 어르신 안심 서비스 | [보건복지부 2024-04-04 보도자료](https://www.mohw.go.kr/board.es?act=view&bid=0027&list_no=1480948&mid=a10503010100&nPage=5&tag=), [보건복지부 2023-07-17 보도자료](https://www.mohw.go.kr/board.es?act=view&bid=0027&list_no=377296&mid=a10503010100&nPage=58&tag=) | 실제 신고 대신 보호자/기관 알림 mock과 응급 이벤트 상태 전이를 구현한다. |

## 15. Definition of Done

- 상세 제안서와 로드맵의 P0 기능이 구현되어 있다.
- 백엔드 P0 API 테스트가 통과한다.
- 음성 명령, 루틴 실행, 어르신 안심 플로우 P1 테스트가 통과한다.
- 프론트엔드 P0 컴포넌트 테스트가 통과한다.
- E2E 데모 플로우가 통과한다.
- 데모 시나리오가 3분 안에 설명 가능하다.
- 발표자가 "말로 조작하고, 가족/손님/어르신 상황에 맞게 바뀌는 webOS 안심 홈 허브"라는 메시지를 한 문장으로 전달할 수 있다.

## 16. 구현 진행 상태

### 16.1. Phase 0

- 완료: Go 백엔드 skeleton, Enact + Sandstone 프론트엔드 skeleton, webOS metadata, 기본 홈 API, 기본 타입체크/백엔드 테스트

### 16.2. Phase 1

- 완료: 백엔드 홈 계약 API 구현
- 완료: 앱 실행 이벤트, 앱 순서 변경, 가전 이벤트 생성/읽음 처리
- 완료: 음성 transcript mock intent 처리, 루틴 조회/실행
- 완료: 추천 콘텐츠, 광고 mock slot, Why This Home 카드 API 및 UI
- 완료: 어르신 안부 확인 조회/응답, 응급 이벤트 생성/취소 mock, 프론트 카운트다운 UI
- 완료: 프론트 API 연동, 앱 리스트 편집 모드, 알림 읽음 처리, 추천 rail, 광고 배너, 네트워크 fallback
- 검증 완료: `go test ./...`, `npm run test`, `npm run build`, dev server HTTP smoke
- 남은 검증: Playwright 또는 webOS Simulator 기반 컴포넌트/E2E 시각 검증 러너 도입

### 16.3. Phase 2

- 완료: 보호자 알림 mock API 구현
- 완료: 응급 카운트다운 만료 후 프론트엔드 보호자 알림 mock 결과 표시
- 완료: Playwright 기반 TV viewport E2E 데모 플로우 검증
- 검증 완료: `go test ./...`, `npm run test`, `npm run build`, `npm run test:e2e`
- 다음 후보: SQLite adapter, OpenAI Realtime fallback adapter

### 16.4. Phase 3

- 완료: SQLite migration runner와 schema 검증 테스트 추가
- 완료: Phase 1/2 도메인을 포함하도록 SQLite schema 확장
- 완료: seed 데이터를 SQLite로 적재하는 repository adapter 구현
- 완료: `DATABASE_PATH` 기반 서버 repository 전환 지원
- 검증 완료: `go test ./...`
- 다음 후보: OpenAI Realtime fallback adapter, webOS Simulator 실기기 smoke test

### 16.5. Phase 4

- 완료: OpenAI Realtime client secret provider와 `/api/v1/voice/realtime/session` 추가
- 완료: `OPENAI_API_KEY`가 없을 때 로컬 intent fallback을 명시적으로 반환
- 완료: Push-to-Talk 패널에 Realtime fallback 준비 상태 표시
- 완료: webOS `appinfo.json`, iLib manifest, Vite build artifact smoke script 추가
- 검증 완료: `go test ./...`, `npm run test`, `npm run build`, `npm run test:webos-smoke`, `npm run test:e2e`, TV viewport screenshot QA
- 다음 후보: 실제 webOS Simulator/기기 배포 smoke, OpenAI Realtime WebRTC 연결 실험

### 16.6. Phase 5

- 완료: 인메모리 모드에서 새로 만든 프로필이 mutation API(apps/order, app launch, routine run, emergency event, senior checkin respond)를 사용하지 못하던 결함 fix
- 완료: `MemoryRepository.CloneProfileHome(profileID, mode)`로 ProfileStore 생성 시점과 startup 시점에 home 슬롯을 deep-copy 복제
- 완료: `service.HomeCloner` interface를 도입해 SQLite repo에는 영향 없이 in-memory repo만 hydrate
- 완료: `CreateEmergencyEvent`가 `r.profiles`(seed-only) 대신 `r.homes`(clone 포함) 존재로 검증하도록 변경
- 완료: `cmd/server/main.go`에 `bootstrapMemoryHomes` startup hook 추가 — ProfileStore JSON에 남아 있는 비-seed 프로필을 재시작 시 다시 hydrate
- 완료: `templateProfileID`를 `repository/templates.go`로 추출해 sqlite/memory가 공유
- 완료: 5건 router regression test + 6건 CloneProfileHome unit test 추가
- 검증 완료: `go test ./...`
- 다음 후보: `ProfileStore.Profiles()` JSON re-read 캐싱, `HomeService.Login` dead code 제거 (TODOS.md 참조)
