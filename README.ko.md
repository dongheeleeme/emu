# emu — Android Emulator Wrapper CLI

Android Studio 없이 터미널에서 에뮬레이터와 앱을 빠르게 제어하는 CLI 도구.

[adb-idea](https://github.com/pbreault/adb-idea) 플러그인의 앱 관리 기능을 터미널로 가져오고,
[fish shell](https://fishshell.com/) 스타일의 다중 디바이스 선택을 지원합니다.

[EN](./README.md)

```
$ emu app kill
Auto-detected foreground app: com.example.myapp
Killed: com.example.myapp
```

## 특징

- **단일 바이너리** — Go로 컴파일된 네이티브 실행 파일
- **다중 디바이스 동시 제어** — fish-style 선택 (`1 3..5 all`)
- **포그라운드 앱 자동 감지** — 패키지명 없이 현재 화면의 앱을 바로 조작
- **ANDROID_HOME 자동 탐지** — 환경변수 미설정 시 기본 경로 폴백
- **파괴적 명령어 안전장치** — `wipe`, `clear`, `uninstall` 등은 확인 프롬프트 필수
- **컬러 로그 스트리밍** — 레벨별 색상 구분으로 logcat을 보기 쉽게 표시
- **동적 셸 자동완성** — bash, zsh, fish, PowerShell 지원. AVD 이름, 시리얼, 패키지명을 자동완성
- **준비 완료까지 대기** — `start`/`restart`/`cold`/`wipe`는 부팅이 끝나면, `stop`은 완전히 종료되면 반환
- **스크립트 친화적** — 모든 실패(다중 디바이스 부분 실패 포함)에 0이 아닌 종료 코드, 확인 프롬프트용 `--yes`, 터미널이 없을 때 명확한 에러

## 요구사항

### Android SDK 컴포넌트

`emu`는 내부적으로 `emulator`와 `adb` 바이너리를 사용합니다.
**Android Studio가 설치되어 있다면 이미 모든 컴포넌트가 포함**되어 있으므로 SDK 패키지 추가 설치는 필요 없습니다.

#### 환경변수 설정 (Android Studio 사용자 포함)

Android Studio는 `ANDROID_HOME` 환경변수를 **자동으로 설정하지 않습니다.**
`emu`는 환경변수가 없을 경우 아래 기본 경로를 자동 탐지합니다.

| OS              | 기본 SDK 경로                | 자동 탐지 |
| --------------- | ---------------------------- | :-------: |
| Linux           | `~/Android/Sdk`              |    ✅     |
| macOS           | `~/Library/Android/sdk`      |    ✅     |
| Windows         | `%LOCALAPPDATA%\Android\Sdk` |    ✅     |
| **커스텀 경로** | 사용자 지정                  |    ❌     |

SDK를 기본 경로에 설치했다면 별도 설정 없이 동작합니다.
**커스텀 경로에 설치했거나 탐지 실패 시**, `ANDROID_HOME`을 설정하세요.

```bash
# ~/.bashrc 또는 ~/.zshrc에 추가
export ANDROID_HOME=$HOME/Android/Sdk   # 본인의 SDK 경로로 변경
```

> **Tip:** Android Studio에서 SDK 경로 확인:
> `Settings → Languages & Frameworks → Android SDK → Android SDK Location`

#### Android Studio 없이 CLI만 설치하는 경우

Android Studio 없이 CLI만으로 구성하는 경우, 아래 컴포넌트를 수동 설치해야 합니다.

#### 필수 컴포넌트

| SDK 패키지                                | 설명                                    | `emu`에서 사용하는 바이너리                   |
| ----------------------------------------- | --------------------------------------- | --------------------------------------------- |
| `platform-tools`                          | ADB, fastboot 등 플랫폼 도구            | `adb` — 앱 관리, 스크린샷, 디바이스 통신 전반 |
| `emulator`                                | Android Emulator                        | `emulator` — AVD 시작/종료/목록 조회          |
| `platforms;android-{API}`                 | 대상 Android 플랫폼 (e.g. `android-35`) | 에뮬레이터 실행 시 필요한 플랫폼 라이브러리   |
| `system-images;android-{API};{TAG};{ABI}` | 에뮬레이터 시스템 이미지                | AVD 생성 시 필요 (아래 아키텍처 참조)         |

#### AVD 관리용 (에뮬레이터를 새로 생성하려는 경우)

| SDK 패키지             | 설명                                |
| ---------------------- | ----------------------------------- |
| `cmdline-tools;latest` | `sdkmanager`, `avdmanager` CLI 포함 |

#### 시스템 이미지 아키텍처 선택

| 머신                            | ABI         | 패키지 예시                                      |
| ------------------------------- | ----------- | ------------------------------------------------ |
| Intel Mac / Windows / Linux     | `x86_64`    | `system-images;android-35;google_apis;x86_64`    |
| Apple Silicon Mac (M1/M2/M3/M4) | `arm64-v8a` | `system-images;android-35;google_apis;arm64-v8a` |

> **Tip:** `google_atd` 이미지를 사용하면 `google_apis` 대비 약 40% 빠르게 부팅됩니다.
> 예: `system-images;android-35;google_atd;arm64-v8a`

#### 하드웨어 가속 (에뮬레이터 성능에 필수)

| OS          | 필요 설정                                                            |
| ----------- | -------------------------------------------------------------------- |
| **Windows** | BIOS에서 Intel VT-x 또는 AMD-V 활성화 → Hyper-V 또는 HAXM 설치       |
| **macOS**   | 기본 활성화 (Hypervisor.framework)                                   |
| **Linux**   | KVM 설치: `sudo apt install qemu-kvm` → `sudo usermod -aG kvm $USER` |

#### Android Studio 없이 전체 설치 (원커맨드)

```bash
# 1. Command Line Tools 다운로드 (https://developer.android.com/studio 하단)
mkdir -p ~/Android/Sdk/cmdline-tools
unzip commandlinetools-*.zip -d ~/Android/Sdk/cmdline-tools
mv ~/Android/Sdk/cmdline-tools/cmdline-tools ~/Android/Sdk/cmdline-tools/latest

# 2. 환경변수 설정 (~/.bashrc 또는 ~/.zshrc)
export ANDROID_HOME=$HOME/Android/Sdk
export PATH=$PATH:$ANDROID_HOME/cmdline-tools/latest/bin
export PATH=$PATH:$ANDROID_HOME/platform-tools
export PATH=$PATH:$ANDROID_HOME/emulator

# 3. 라이선스 수락
sdkmanager --licenses

# 4. 필수 패키지 설치 (API 레벨과 ABI는 환경에 맞게 변경)
sdkmanager \
  "platform-tools" \
  "emulator" \
  "platforms;android-35" \
  "system-images;android-35;google_apis;x86_64"

# 5. AVD 생성 (emu 사용 시)
emu create

# 또는 avdmanager 직접 사용
avdmanager create avd \
  -n "Pixel_8_API_35" \
  -k "system-images;android-35;google_apis;x86_64" \
  --device "pixel_8"
```

#### 최소 디스크 공간

| 항목                 | 약 크기         |
| -------------------- | --------------- |
| Command Line Tools   | ~150 MB         |
| platform-tools       | ~35 MB          |
| emulator             | ~300 MB         |
| platforms;android-35 | ~70 MB          |
| system-images (1개)  | ~1.2 GB         |
| AVD 데이터 (1개)     | ~2 GB           |
| **합계**             | **~3.5 – 4 GB** |

## 설치

### 바이너리 다운로드

[GitHub Releases](https://github.com/stringdong/emu/releases)에서 최신 버전을 다운로드하여 PATH에 추가하세요.

### 소스에서 빌드

```bash
git clone https://github.com/stringdong/emu.git
cd emu
make build    # → ./emu 바이너리 생성
make install  # → $GOPATH/bin에 설치
```

## 사용법

```bash
emu <command> [options]
emu app <subcommand> [options]
emu toggle <subcommand> [options]
```

## 에뮬레이터 명령어

| 명령어           | 설명                                          | 다중 선택 |
| ---------------- | --------------------------------------------- | :-------: |
| `create`         | 대화형 위저드로 AVD 생성                       |     —     |
| `delete [NAME…]` | AVD 삭제 (실행 중이면 자동 종료, `-y`로 확인 생략) |  ✅   |
| `list`           | AVD 목록 + 실행 상태 표시                      |     —     |
| `start [NAME…]`  | 에뮬레이터 시작 후 부팅 완료까지 대기 (`--no-wait`으로 생략) | ✅ |
| `stop [NAME\|SERIAL…]` | 에뮬레이터 종료 후 완전 종료까지 대기    |    ✅     |
| `stop --all`     | 전체 에뮬레이터 종료                           |    ✅     |
| `restart [NAME\|SERIAL…]` | 에뮬레이터 재시작 (stop → start)      |    ✅     |
| `cold [NAME…]`   | 콜드 부팅 (스냅샷 무시)                        |    ✅     |
| `wipe [NAME…]`   | 사용자 데이터 초기화 후 시작 (`-y`로 확인 생략) |    ✅     |
| `screenshot`     | 스크린샷 캡처                                  |    ✅     |
| `install <APK>`  | APK 설치                                       |    ✅     |

## 앱 관리 명령어 (adb-idea)

패키지명을 생략하면 **현재 화면에 보이는 앱**을 자동으로 대상으로 합니다.

| 명령어                    | 설명                     | adb 명령어            | 다중 선택 |
| ------------------------- | ------------------------ | --------------------- | :-------: |
| `app current`             | 포그라운드 앱 정보 표시  | `dumpsys window`      |    ✅     |
| `app info [PKG]`          | 앱 상세 정보 (버전, SDK, 권한, 경로) | `dumpsys package` |    ✅     |
| `app list`                | 설치된 서드파티 앱 목록  | `pm list packages -3` |     —     |
| `app kill [PKG]`          | 앱 강제 종료             | `am force-stop`       |    ✅     |
| `app start [PKG]`         | 앱 실행                  | `am start`            |    ✅     |
| `app restart [PKG]`       | 앱 재시작 (kill → start) | —                     |    ✅     |
| `app clear [PKG]`         | 앱 데이터 삭제           | `pm clear`            |    ✅     |
| `app clear-restart [PKG]` | 데이터 삭제 후 재시작    | —                     |    ✅     |
| `app uninstall [PKG]`     | 앱 삭제                  | `uninstall`           |    ✅     |
| `app deep-link <URI>`     | 딥링크 URI 열기          | `am start -a VIEW -d` |    ✅     |
| `app grant <PERM> [PKG]`  | 런타임 권한 부여         | `pm grant`            |    ✅     |
| `app revoke <PERM> [PKG]` | 런타임 권한 회수         | `pm revoke`           |    ✅     |

## 디버깅 & 로그

패키지명을 생략하면 포그라운드 앱을 자동 감지합니다.
로그 출력은 레벨별 색상으로 구분되어 표시됩니다.

| 명령어                  | 설명                                     |
| ----------------------- | ---------------------------------------- |
| `log [PKG]`             | 앱의 logcat 실시간 스트리밍              |
| `log [PKG] --level E`   | 특정 레벨 이상만 필터 (V/D/I/W/E/F)     |
| `log [PKG] --tag MyTag` | 특정 태그만 필터                         |
| `log --crash`           | 마지막 크래시 로그만 출력 (dump & exit)  |
| `log [PKG] --raw`       | `Authorization`/토큰 마스킹 해제 (기본은 마스킹) |

`log`는 앱이 재시작되어도 새 프로세스에 다시 연결하며, 앱이 아직 실행 중이 아니면 실행될 때까지 대기합니다.

## 퀵 토글

개발자 옵션의 설정을 터미널에서 즉시 토글합니다. 다중 디바이스를 지원합니다.

| 명령어                 | 설명                        | 다중 선택 |
| ---------------------- | --------------------------- | :-------: |
| `toggle layout-bounds` | 레이아웃 바운더리 표시 토글 |    ✅     |

## 다중 디바이스 선택

에뮬레이터가 여러 대 실행 중일 때, fish shell에서 영감을 받은 선택 문법을 지원합니다.

```
  #  Serial          AVD Name          State
  1  emulator-5554   Pixel_8_API_35    device
  2  emulator-5556   Pixel_6_API_34    device
  3  emulator-5558   Pixel_4_API_33    device

Enter IDs or ranges separated by spaces (e.g. '1', '1 3', '2..4', 'all')
Select emulator(s) (1-3):
```

| 입력       | 선택 결과          |
| ---------- | ------------------ |
| `1`        | #1만               |
| `1 3`      | #1, #3             |
| `2..5`     | #2, #3, #4, #5     |
| `1 3..5 7` | #1, #3, #4, #5, #7 |
| `all`      | 전체               |

다중 디바이스 실행 시 디바이스별 구분선과 성공/실패 요약을 표시합니다:

```
── emulator-5554 (Pixel_8_API_35)  [1/2] ──
Killed: com.example.myapp

── emulator-5556 (Pixel_6_API_34)  [2/2] ──
Killed: com.example.myapp

Summary: 2 succeeded
```

## 예시

```bash
# 대화형 위저드로 AVD 생성
emu create

# CLI 인자로 바로 AVD 생성
emu create --name MyPixel --image "system-images;android-35;google_apis;arm64-v8a" --device pixel_8

# AVD 삭제 (대화형)
emu delete

# AVD 직접 지정 삭제
emu delete Pixel_8_API_35

# 에뮬레이터 목록 확인
emu list

# 대화형으로 에뮬레이터 시작
emu start

# 이름으로 직접 시작
emu start Pixel_8_API_35

# 전체 에뮬레이터 종료
emu stop --all

# 현재 화면 앱 확인
emu app current

# 포그라운드 앱 강제 종료 (패키지명 자동 감지)
emu app kill

# 특정 앱 데이터 초기화 후 재시작
emu app clear-restart com.example.myapp

# 모든 에뮬레이터에 APK 설치
emu install app-debug.apk   # → 프롬프트에서 'all' 입력

# 스크린샷 촬영
emu screenshot -o capture.png

# 포그라운드 앱 로그 스트리밍
emu log

# 에러 레벨 이상만 필터링
emu log --level E

# 마지막 크래시 로그 확인
emu log --crash

# 레이아웃 바운더리 토글
emu toggle layout-bounds

# 딥링크 열기
emu app deep-link "myapp://profile/123"

# 카메라 권한 부여 (포그라운드 앱에)
emu app grant camera

# 특정 앱의 위치 권한 회수
emu app revoke location com.example.myapp

# 셸 자동완성 설치 (zsh)
echo 'source <(emu completion zsh)' >> ~/.zshrc
```

## 셸 자동완성

자동완성은 동적으로 동작합니다. `<TAB>`을 누르면 AVD 이름, 실행 중인 에뮬레이터 시리얼(`-s <TAB>`), 설치된 패키지명을 조회해 보여줍니다.

```bash
# Bash (bash-completion 패키지 필요)
echo 'source <(emu completion bash)' >> ~/.bashrc

# Zsh (compinit 이후)
echo 'source <(emu completion zsh)' >> ~/.zshrc

# Fish
emu completion fish > ~/.config/fish/completions/emu.fish

# PowerShell
emu completion powershell | Out-String | Invoke-Expression
```

## 권한 단축어

`app grant` / `app revoke`에서 전체 권한명 대신 단축어를 사용할 수 있습니다.

| 단축어         | 권한                                         |
| -------------- | -------------------------------------------- |
| `camera`       | `android.permission.CAMERA`                  |
| `location`     | `android.permission.ACCESS_FINE_LOCATION`    |
| `microphone`   | `android.permission.RECORD_AUDIO`            |
| `storage`      | `android.permission.READ_EXTERNAL_STORAGE`   |
| `contacts`     | `android.permission.READ_CONTACTS`           |
| `phone`        | `android.permission.READ_PHONE_STATE`        |
| `calendar`     | `android.permission.READ_CALENDAR`           |
| `notifications`| `android.permission.POST_NOTIFICATIONS`      |
| `bluetooth`    | `android.permission.BLUETOOTH_CONNECT`       |

전체 권한명도 그대로 사용 가능합니다: `emu app grant android.permission.CAMERA`

## 옵션

대부분의 명령어에서 공통으로 사용 가능한 옵션:

```
--serial, -s    특정 에뮬레이터 시리얼 지정 (프롬프트 생략)
--yes, -y       확인 프롬프트 생략 (wipe, delete, app clear/clear-restart/uninstall)
--no-wait       부팅 완료를 기다리지 않음 (start, restart, cold, wipe)
--help          명령어별 도움말
```

터미널이 없는 환경(CI, 파이프)에서 선택이나 확인이 필요하면 멈춰 있지 않고 원인을 설명하는 에러로 즉시 실패합니다.

## 테스트

```bash
make test        # 단위 테스트 + 하네스 e2e 테스트 (에뮬레이터 불필요)
make test-e2e    # e2e 테스트만 실행
```

e2e 테스트(`e2e/`)는 실제 `emu` 바이너리를 빌드해 상태를 가진 **가짜 Android SDK**(셸 스크립트 `adb`/`emulator`/`avdmanager`)에 대해 실행합니다. 느린 부팅, 느린 종료, 에뮬레이터 크래시, 실패하는 디바이스를 시뮬레이션하므로 하드웨어 없이 핵심 경로(start/stop/restart 대기, 종료 코드, 확인 프롬프트, 포그라운드 감지, 로그 마스킹, 자동완성, doctor)를 검증합니다. Windows에서는 건너뜁니다.

실제 에뮬레이터로도 스모크 테스트하려면:

```bash
EMU_E2E_REAL=1 EMU_E2E_AVD=<AVD 이름> make test-e2e-real
```

## 프로젝트 구조

```
├── main.go                  ← 진입점 + 에러 핸들링
├── cmd/
│   ├── root.go              ← Cobra 루트 명령어
│   ├── create.go, delete.go, list.go, start.go, stop.go
│   ├── restart.go, cold.go, wipe.go
│   ├── screenshot.go, install.go, log.go, doctor.go
│   ├── completion.go, complete.go ← 셸 자동완성 스크립트 + 동적 완성기
│   ├── app/
│   │   ├── app.go           ← 앱 서브커맨드
│   │   ├── helpers.go       ← 앱 관리 헬퍼
│   │   └── permissions.go   ← 권한 단축어 맵
│   └── toggle/
│       └── toggle.go, layoutbounds.go
├── e2e/                     ← E2E 테스트 (실제 바이너리 + 가짜 SDK)
└── internal/
    ├── errors/errors.go     ← CliError, UserCancelledError
    ├── types/types.go       ← 공용 타입 정의
    ├── exec/exec.go         ← 프로세스 실행 유틸리티
    ├── sdk/sdk.go           ← Android SDK 경로 탐지
    ├── selection/selection.go ← fish-style 다중 선택 파서
    ├── ui/ui.go             ← 테이블/서식 출력
    ├── prompt/prompt.go     ← 대화형 프롬프트
    └── device/device.go     ← 디바이스/AVD 관리 로직
```

## 라이선스

MIT
