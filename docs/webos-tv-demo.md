# webOS TV 실습실 배포 가이드

실습실 TV에 `ContextAware Voice Home Hub`를 올릴 때 쓰는 현재 기준 절차입니다.

## 접속 정보

| 항목 | 값 |
|---|---|
| Docker container | `flutter-webos-dev` |
| Docker image | `my-webos-env:v1` |
| webOS device name | `indb` |
| TV IP | `192.168.68.112` |
| SSH port | `9922` |
| SSH user | `prisoner` |
| SSH private key | `/root/.ssh/indb_webos` |
| Passphrase | `B01FED` |
| App ID | `com.yonsei.contextaware.homehub` |
| Backend laptop IP | `192.168.68.137` |

## 컨테이너 접속

호스트 터미널에서 webOS SDK 컨테이너에 들어갑니다.

```bash
docker exec -it flutter-webos-dev bash
```

컨테이너 안에서 TV로 직접 SSH 접속해야 할 때는 아래처럼 접속합니다.

```bash
ssh -i /root/.ssh/indb_webos -p 9922 prisoner@192.168.68.112
```

키 passphrase를 묻는 프롬프트가 나오면 `B01FED`를 입력합니다.

## ares device 설정

현재 컨테이너에는 `indb`가 아래 값으로 등록되어 있어야 합니다.

```bash
ares-setup-device -F
```

정상 등록 기준:

```text
name: indb
ip: 192.168.68.112
port: 9922
user: prisoner
privatekey: indb_webos
passphrase: B01FED
```

다시 등록해야 하면 컨테이너 안에서 실행합니다.

```bash
ares-setup-device
```

입력값:

```text
name: indb
host address: 192.168.68.112
port: 9922
username: prisoner
private key: /root/.ssh/indb_webos
passphrase: B01FED
description: lab webOS TV
```

연결 확인:

```bash
ares-device-info -d indb
```

## Backend 실행

TV는 노트북의 `localhost`에 접근할 수 없으므로 백엔드는 노트북 LAN IP 기준으로 열어야 합니다.

```bash
cd backend
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:3001,http://localhost:3002,http://192.168.68.137:3000,null go run ./cmd/server
```

확인:

```bash
curl -s http://192.168.68.137:8080/api/v1/profiles
```

## Frontend 빌드

webOS 패키지에는 TV가 접근 가능한 API 주소를 빌드 타임에 넣습니다.

```bash
cd frontend
VITE_HOME_HUB_API_BASE_URL=http://192.168.68.137:8080/api/v1 npm run build
```

`vite.config.ts`의 `base: './'`가 빠지면 TV 패키지에서 `/assets/...` 경로를 잘못 찾아 검은 화면이 날 수 있습니다.

## IPK 패키징 및 설치

호스트에서 실행합니다.

```bash
docker exec flutter-webos-dev bash -ic 'rm -rf /tmp/homehub-webos /tmp/homehub-ipk && mkdir -p /tmp/homehub-webos /tmp/homehub-ipk'
docker cp frontend/dist/. flutter-webos-dev:/tmp/homehub-webos/
docker exec flutter-webos-dev bash -ic 'ares-package --no-minify /tmp/homehub-webos -o /tmp/homehub-ipk'
docker exec flutter-webos-dev bash -ic 'ares-launch -d indb -c com.yonsei.contextaware.homehub 2>&1 || true'
docker exec flutter-webos-dev bash -ic 'ares-install -d indb /tmp/homehub-ipk/com.yonsei.contextaware.homehub_0.1.0_all.ipk'
docker exec flutter-webos-dev bash -ic 'ares-launch -d indb com.yonsei.contextaware.homehub'
```

정상 로그:

```text
Creating package com.yonsei.contextaware.homehub_0.1.0_all.ipk
Success
Installing package ...
Success
Launched application com.yonsei.contextaware.homehub
```

## Flutter webOS 샘플 앱 주의

`/workspace/blegatt_flutter`에서 `flutter-webos run -d indb`를 실행하면 BLE 샘플 앱이 올라갑니다. 홈 허브 시연에서는 이 경로가 아니라 `frontend/dist`를 `ares-package`로 패키징해서 설치해야 합니다.

## 자주 난 문제

- `SSHAuthFailError(All authentication methods failed)`: device user가 `root`가 아니라 `prisoner`인지 확인합니다.
- 화면이 검은색: `VITE_HOME_HUB_API_BASE_URL` 빌드값, `base: './'`, `frontend/public/appinfo.json` 포함 여부를 확인합니다.
- 앱은 뜨지만 터치가 안 됨: `appinfo.json`에 `"supportTouchMode": "full"`이 들어갔는지 확인합니다.
- 네트워크 fallback: 백엔드를 노트북 LAN IP로 실행했는지, `ALLOWED_ORIGINS`에 `null`이 포함됐는지 확인합니다.
- `ares-install` temp 삭제 오류: 컨테이너의 ares config에서 install temp dir를 `/media/developer/temp/ares`처럼 하위 폴더로 지정합니다.
