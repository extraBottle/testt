# Frontend

ContextAware Voice Home Hub frontend.

## Stack

- Enact runtime components
- Sandstone
- TypeScript
- Vite dev/build toolchain
- webOS app metadata copied from `public/appinfo.json`

## Implemented Scope

- 홈 shell
- 방향키 기반 선택 이동 hook
- 앱 런처 및 앱 리스트 편집 모드
- Push-to-Talk transcript mock voice panel
- 음성 intent 결과 및 루틴 실행 결과 표시
- OpenAI Realtime fallback 준비 상태 표시
- 추천 콘텐츠 rail
- 광고 mock 배너 슬롯
- 가전 알림 읽음 처리
- Why This Home 설명 카드
- 어르신 안심 상태, 안부 확인 응답, 응급 확인 카운트다운
- 보호자 알림 mock을 전제로 한 응급 이벤트 생성/취소 플로우
- 응급 카운트다운 만료 후 보호자 알림 mock 결과 표시
- 네트워크 오류 fallback banner
- Playwright TV viewport E2E demo flow

## Commands

```bash
npm install
npm run dev
npm run build
npm run test:webos-smoke
npm run test:e2e
```

## webOS TV Demo Build

실습실 TV 패키징/설치 절차는 루트의 [webOS TV 실습실 배포 가이드](../docs/webos-tv-demo.md)를 기준으로 합니다.

TV에 올릴 때는 노트북 LAN IP의 백엔드를 빌드 타임 API 주소로 넣습니다.

```bash
VITE_HOME_HUB_API_BASE_URL=http://192.168.68.137:8080/api/v1 npm run build
```

그 다음 `frontend/dist`를 webOS SDK 컨테이너로 복사해 `ares-package`와 `ares-install -d indb`로 배포합니다.

## API Configuration

The frontend resolves the backend API base URL in this order:

1. `window.__HOME_HUB_API_BASE_URL__`
2. `localStorage.homeHubApiBaseUrl`
3. `VITE_HOME_HUB_API_BASE_URL`
4. `http://<current-hostname>:8080/api/v1`

For a webOS simulator or device pointed at a backend running on a laptop, set:

```js
localStorage.setItem('homeHubApiBaseUrl', 'http://<laptop-ip>:8080/api/v1');
```
