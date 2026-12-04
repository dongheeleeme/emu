# emu — Android Emulator Wrapper CLI

A CLI tool to quickly control Android emulators and apps from the terminal, without Android Studio.

Brings app management features from the [adb-idea](https://github.com/pbreault/adb-idea) plugin to the terminal, with [fish shell](https://fishshell.com/)-style multi-device selection.

[KO](./README.ko.md)

```
$ emu app kill
Auto-detected foreground app: com.example.myapp
Killed: com.example.myapp
```

## Features

- **Single binary** — Native executable compiled with Go
- **Multi-device control** — Fish-style selection (`1 3..5 all`)
- **Foreground app auto-detection** — Operate on the visible app without specifying a package name
- **ANDROID_HOME auto-discovery** — Falls back to default paths when env var is not set
- **Safety prompts** — Destructive commands like `wipe`, `clear`, `uninstall` require confirmation
- **Color-coded log streaming** — Logcat output with per-level color highlighting
- **Dynamic shell completions** — bash, zsh, fish and PowerShell; completes AVD names, serials and package names
- **Waits for readiness** — `start`/`restart`/`cold`/`wipe` return once the emulator has finished booting; `stop` returns once it has shut down
- **Script-friendly** — non-zero exit codes on any failure (including partial multi-device failures), `--yes` for confirmations, clean errors when there is no terminal

## Requirements

### Android SDK Components

`emu` uses `emulator` and `adb` binaries internally.
**If Android Studio is installed, all required components are already included** — no additional SDK packages are needed.

#### Environment Variable Setup (including Android Studio users)

Android Studio **does not automatically set** the `ANDROID_HOME` environment variable.
`emu` auto-detects the following default paths when the env var is missing:

| OS              | Default SDK Path               | Auto-detected |
| --------------- | ------------------------------ | :-----------: |
| Linux           | `~/Android/Sdk`                |      ✅       |
| macOS           | `~/Library/Android/sdk`        |      ✅       |
| Windows         | `%LOCALAPPDATA%\Android\Sdk`   |      ✅       |
| **Custom path** | User-specified                 |      ❌       |

If the SDK is installed at the default path, no configuration is needed.
**If installed at a custom path or auto-detection fails**, set `ANDROID_HOME`:

```bash
# Add to ~/.bashrc or ~/.zshrc
export ANDROID_HOME=$HOME/Android/Sdk   # Change to your SDK path
```

> **Tip:** Find the SDK path in Android Studio:
> `Settings → Languages & Frameworks → Android SDK → Android SDK Location`

#### Installing Without Android Studio

If setting up without Android Studio, the following components must be installed manually.

#### Required Components

| SDK Package                               | Description                              | Binary Used by `emu`                                   |
| ----------------------------------------- | ---------------------------------------- | ------------------------------------------------------ |
| `platform-tools`                          | ADB, fastboot, and other platform tools  | `adb` — app management, screenshots, device communication |
| `emulator`                                | Android Emulator                         | `emulator` — start/stop/list AVDs                      |
| `platforms;android-{API}`                 | Target Android platform (e.g. `android-35`) | Platform libraries required to run emulator          |
| `system-images;android-{API};{TAG};{ABI}` | Emulator system image                   | Required for AVD creation (see architecture below)     |

#### For AVD Management (creating new emulators)

| SDK Package            | Description                                |
| ---------------------- | ------------------------------------------ |
| `cmdline-tools;latest` | Includes `sdkmanager` and `avdmanager` CLI |

#### System Image Architecture Selection

| Machine                         | ABI         | Package Example                                  |
| ------------------------------- | ----------- | ------------------------------------------------ |
| Intel Mac / Windows / Linux     | `x86_64`    | `system-images;android-35;google_apis;x86_64`    |
| Apple Silicon Mac (M1/M2/M3/M4) | `arm64-v8a` | `system-images;android-35;google_apis;arm64-v8a` |

> **Tip:** Using `google_atd` images boots ~40% faster than `google_apis`.
> e.g. `system-images;android-35;google_atd;arm64-v8a`

#### Hardware Acceleration (essential for emulator performance)

| OS          | Required Setup                                                       |
| ----------- | -------------------------------------------------------------------- |
| **Windows** | Enable Intel VT-x or AMD-V in BIOS → Install Hyper-V or HAXM        |
| **macOS**   | Enabled by default (Hypervisor.framework)                            |
| **Linux**   | Install KVM: `sudo apt install qemu-kvm` → `sudo usermod -aG kvm $USER` |

#### Full Setup Without Android Studio

```bash
# 1. Download Command Line Tools (bottom of https://developer.android.com/studio)
mkdir -p ~/Android/Sdk/cmdline-tools
unzip commandlinetools-*.zip -d ~/Android/Sdk/cmdline-tools
mv ~/Android/Sdk/cmdline-tools/cmdline-tools ~/Android/Sdk/cmdline-tools/latest

# 2. Set environment variables (~/.bashrc or ~/.zshrc)
export ANDROID_HOME=$HOME/Android/Sdk
export PATH=$PATH:$ANDROID_HOME/cmdline-tools/latest/bin
export PATH=$PATH:$ANDROID_HOME/platform-tools
export PATH=$PATH:$ANDROID_HOME/emulator

# 3. Accept licenses
sdkmanager --licenses

# 4. Install required packages (adjust API level and ABI for your environment)
sdkmanager \
  "platform-tools" \
  "emulator" \
  "platforms;android-35" \
  "system-images;android-35;google_apis;x86_64"

# 5. Create an AVD (using emu)
emu create

# Or use avdmanager directly
avdmanager create avd \
  -n "Pixel_8_API_35" \
  -k "system-images;android-35;google_apis;x86_64" \
  --device "pixel_8"
```

#### Minimum Disk Space

| Item                 | Approx. Size    |
| -------------------- | --------------- |
| Command Line Tools   | ~150 MB         |
| platform-tools       | ~35 MB          |
| emulator             | ~300 MB         |
| platforms;android-35 | ~70 MB          |
| system-images (1)    | ~1.2 GB         |
| AVD data (1)         | ~2 GB           |
| **Total**            | **~3.5 – 4 GB** |

## Installation

### Download Binary

Download the latest release from [GitHub Releases](https://github.com/stringdong/emu/releases) and place it in your PATH.

### Building from Source

```bash
git clone https://github.com/stringdong/emu.git
cd emu
make build    # → generates ./emu binary
make install  # → installs to $GOPATH/bin
```

## Usage

```bash
emu <command> [options]
emu app <subcommand> [options]
emu toggle <subcommand> [options]
```

## Emulator Commands

| Command          | Description                                    | Multi-select |
| ---------------- | ---------------------------------------------- | :----------: |
| `create`         | Create AVD via interactive wizard              |      —       |
| `delete [NAME…]` | Delete AVD (auto-stops if running; `-y` skips confirm) | ✅   |
| `list`           | List all AVDs with running status              |      —       |
| `start [NAME…]`  | Start emulator(s) and wait until booted (`--no-wait` to skip) | ✅ |
| `stop [NAME\|SERIAL…]` | Stop emulator(s) and wait for shutdown   |     ✅       |
| `stop --all`     | Stop all emulators                             |     ✅       |
| `restart [NAME\|SERIAL…]` | Restart emulator(s) (stop → start)       |     ✅       |
| `cold [NAME…]`   | Cold boot (ignore snapshots)                   |     ✅       |
| `wipe [NAME…]`   | Wipe user data and start (`-y` skips confirm)  |     ✅       |
| `screenshot`     | Capture screenshot(s)                          |     ✅       |
| `install <APK>`  | Install APK                                    |     ✅       |

## App Management Commands (adb-idea)

When package name is omitted, the **foreground app** is automatically targeted.

| Command                    | Description                       | adb Command           | Multi-select |
| -------------------------- | --------------------------------- | --------------------- | :----------: |
| `app current`              | Show foreground app info          | `dumpsys window`      |     ✅       |
| `app info [PKG]`           | Show app details (version, SDK, permissions, paths) | `dumpsys package` | ✅ |
| `app list`                 | List installed third-party apps   | `pm list packages -3` |      —       |
| `app kill [PKG]`           | Force-stop app                    | `am force-stop`       |     ✅       |
| `app start [PKG]`          | Launch app                        | `am start`            |     ✅       |
| `app restart [PKG]`        | Restart app (kill → start)        | —                     |     ✅       |
| `app clear [PKG]`          | Clear app data                    | `pm clear`            |     ✅       |
| `app clear-restart [PKG]`  | Clear data and restart            | —                     |     ✅       |
| `app uninstall [PKG]`      | Uninstall app                     | `uninstall`           |     ✅       |
| `app deep-link <URI>`      | Open a deep link URI              | `am start -a VIEW -d` |     ✅       |
| `app grant <PERM> [PKG]`   | Grant a runtime permission        | `pm grant`            |     ✅       |
| `app revoke <PERM> [PKG]`  | Revoke a runtime permission       | `pm revoke`           |     ✅       |

## Debugging & Logs

When package name is omitted, the foreground app is auto-detected.
Log output is color-coded by level.

| Command                 | Description                                 |
| ----------------------- | ------------------------------------------- |
| `log [PKG]`             | Stream app logcat in real-time              |
| `log [PKG] --level E`   | Filter by minimum level (V/D/I/W/E/F)     |
| `log [PKG] --tag MyTag` | Filter by tag                              |
| `log --crash`           | Dump last crash logs and exit              |
| `log [PKG] --raw`       | Don't mask `Authorization`/token values (masked by default) |

`log` follows the app across restarts (it re-attaches to the new process) and waits for the app if it isn't running yet.

## Quick Toggles

Toggle developer options from the terminal. Multi-device supported.

| Command                | Description                  | Multi-select |
| ---------------------- | ---------------------------- | :----------: |
| `toggle layout-bounds` | Toggle layout bounds overlay |     ✅       |

## Multi-Device Selection

When multiple emulators are running, a fish shell-inspired selection syntax is supported:

```
  #  Serial          AVD Name          State
  1  emulator-5554   Pixel_8_API_35    device
  2  emulator-5556   Pixel_6_API_34    device
  3  emulator-5558   Pixel_4_API_33    device

Enter IDs or ranges separated by spaces (e.g. '1', '1 3', '2..4', 'all')
Select emulator(s) (1-3):
```

| Input      | Selection              |
| ---------- | ---------------------- |
| `1`        | #1 only                |
| `1 3`      | #1 and #3              |
| `2..5`     | #2, #3, #4, #5         |
| `1 3..5 7` | #1, #3, #4, #5, #7     |
| `all`      | All                    |

Multi-device operations show per-device separators and a success/failure summary:

```
── emulator-5554 (Pixel_8_API_35)  [1/2] ──
Killed: com.example.myapp

── emulator-5556 (Pixel_6_API_34)  [2/2] ──
Killed: com.example.myapp

Summary: 2 succeeded
```

## Examples

```bash
# Create AVD via interactive wizard
emu create

# Create AVD with CLI arguments
emu create --name MyPixel --image "system-images;android-35;google_apis;arm64-v8a" --device pixel_8

# Delete AVD (interactive)
emu delete

# Delete specific AVD
emu delete Pixel_8_API_35

# List emulators
emu list

# Start emulator (interactive)
emu start

# Start by name
emu start Pixel_8_API_35

# Stop all emulators
emu stop --all

# Show foreground app
emu app current

# Force-stop foreground app (auto-detected)
emu app kill

# Clear data and restart a specific app
emu app clear-restart com.example.myapp

# Install APK on all emulators
emu install app-debug.apk   # → enter 'all' at prompt

# Capture screenshot
emu screenshot -o capture.png

# Stream foreground app logs
emu log

# Filter by error level and above
emu log --level E

# Dump last crash logs
emu log --crash

# Toggle layout bounds
emu toggle layout-bounds

# Open a deep link
emu app deep-link "myapp://profile/123"

# Grant camera permission (to foreground app)
emu app grant camera

# Revoke location permission from a specific app
emu app revoke location com.example.myapp

# Install shell completions (zsh)
echo 'source <(emu completion zsh)' >> ~/.zshrc
```

## Shell Completions

Completion is dynamic: AVD names, running emulator serials (`-s <TAB>`) and installed package names are looked up when you press `<TAB>`.

```bash
# Bash (requires the bash-completion package)
echo 'source <(emu completion bash)' >> ~/.bashrc

# Zsh (after compinit)
echo 'source <(emu completion zsh)' >> ~/.zshrc

# Fish
emu completion fish > ~/.config/fish/completions/emu.fish

# PowerShell
emu completion powershell | Out-String | Invoke-Expression
```

## Permission Shorthands

`app grant` / `app revoke` accept shorthands instead of full permission names.

| Shorthand      | Permission                                   |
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

Full permission names also work: `emu app grant android.permission.CAMERA`

## Options

Common options available on most commands:

```
--serial, -s    Target a specific emulator serial (skips prompt)
--yes, -y       Skip the confirmation prompt (wipe, delete, app clear/clear-restart/uninstall)
--no-wait       Don't wait for boot to finish (start, restart, cold, wipe)
--help          Show help for a command
```

When there is no terminal (CI, pipes) and a choice or confirmation would be needed, `emu` fails immediately with an explanatory error instead of hanging.

## Testing

```bash
make test        # unit tests + hermetic e2e tests (no emulator needed)
make test-e2e    # only the e2e suite
```

The e2e suite (`e2e/`) builds the real `emu` binary and runs it against a stateful **fake Android SDK** (shell-script `adb`/`emulator`/`avdmanager`). It simulates slow boots, slow shutdowns, emulator crashes and failing devices, so critical paths (start/stop/restart waiting, exit codes, confirmations, foreground detection, log redaction, completion, doctor) are covered without hardware. It is skipped on Windows.

To also smoke-test against a real emulator:

```bash
EMU_E2E_REAL=1 EMU_E2E_AVD=<avd name> make test-e2e-real
```

## Project Structure

```
├── main.go                  ← Entry point + error handling
├── cmd/
│   ├── root.go              ← Cobra root command
│   ├── create.go, delete.go, list.go, start.go, stop.go
│   ├── restart.go, cold.go, wipe.go
│   ├── screenshot.go, install.go, log.go, doctor.go
│   ├── completion.go, complete.go ← Shell completion scripts + dynamic completers
│   ├── app/
│   │   ├── app.go           ← App subcommands
│   │   ├── helpers.go       ← App management helpers
│   │   └── permissions.go   ← Permission shorthand map
│   └── toggle/
│       └── toggle.go, layoutbounds.go
├── e2e/                     ← End-to-end tests (real binary + fake SDK)
└── internal/
    ├── errors/errors.go     ← CliError, UserCancelledError
    ├── types/types.go       ← Shared type definitions
    ├── exec/exec.go         ← Process execution utilities
    ├── sdk/sdk.go           ← Android SDK path detection
    ├── selection/selection.go ← Fish-style multi-selection parser
    ├── ui/ui.go             ← Table/formatting output
    ├── prompt/prompt.go     ← Interactive prompts
    └── device/device.go     ← Device/AVD management logic
```

## License

MIT
