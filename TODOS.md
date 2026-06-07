# TODOS

이 파일은 향후 별도 PR로 처리할 작업을 기록합니다. 본 PR scope 밖이지만 잊으면 안 되는 것.

---

## ProfileStore.Profiles() JSON re-read 캐싱

**What:** `backend/internal/service/profile_store.go`의 `Profiles()`/`AuthenticateProfile()`/`LoginByFace()`가 매 호출마다 `os.ReadFile` + `json.Unmarshal`을 수행. in-memory 캐싱 + 파일 mtime 기반 invalidate 추가.

**Why:** 현재 demo는 프로필 ~4개로 체감 안 되지만, `GET /api/v1/profiles`와 `POST /api/v1/auth/login`이 핫패스라 프로필 늘어나면 N제곱 IO. 발표용 데모에 즉시 영향은 없으나 운영 환경 패턴 아님.

**Pros:** 대량 프로필에서도 응답시간 일정. JSON 디코드 비용 제거.

**Cons:** 캐시 invalidate 누락 시 stale read 버그. 정확성 우선이면 sync.RWMutex + 파일 mtime 체크 패턴 필요.

**Context:** 본 fix는 in-memory mode 결함 fix로, 캐싱은 무관해 분리. 캐싱 도입 시 `Create`/`Update` 후 캐시 무효화 잊지 말 것. SQLite repo는 본 패턴 영향 없음 (DB 자체 캐시 사용).

**Depends on:** 없음.

---

## HomeService.Login (dead code) 제거

**What:** `backend/internal/service/home.go:78`의 `Login(profileID)` 메서드 삭제, `repositoryReader` 인터페이스에서 `Login` 제거. 호출자 없음.

**Why:** `AuthenticateProfile`로 대체됐는데 잔존 — `defaultPin = "0000"`을 박은 채 남아 있어 "공용 PIN으로 자동 로그인"이라는 잘못된 인상. 코드 읽는 사람 혼란.

**Pros:** -10~20 줄, 멘탈 모델 정리. dead code 분석기 만족.

**Cons:** 일점 수정 필요, 테스트가 Login을 참조하면 fix.

**Context:** 인메모리 결함 fix와 독립적이라 별도 PR 권장. commit message가 "fix: + chore: cleanup"으로 혼탁해지지 않도록 분리.

**Depends on:** 본 결함 fix PR 머지 후.
