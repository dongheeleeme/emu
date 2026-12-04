package e2e

// A stateful fake Android SDK made of POSIX shell scripts. State lives in
// $FAKE_STATE as small files so tests can seed devices/packages and assert on
// what emu invoked:
//
//	avds                 one AVD name per line (emulator -list-avds)
//	dev_<serial>         adb state of a running device ("device", "offline")
//	avd_<serial>         AVD name behind a serial
//	boot_<serial>        number of getprop polls that still answer "not booted"
//	dying_<serial>       number of `adb devices` calls that still list a stopping device
//	failkill_<serial>    present => `adb emu kill` fails for that serial
//	fg_<serial>          canned `dumpsys window | grep` output
//	packages             installed third-party packages, one per line
//	adb.log              every adb invocation
//	emulator.log         every emulator launch: "<avd> <extra args>"
//
// The fake emulator process stays alive while its dev_<serial> file exists,
// like the real one, so emu's "process exited early" detection is exercised.

const fakeAdb = `#!/bin/sh
S="$FAKE_STATE"
echo "$*" >> "$S/adb.log"
serial=""
if [ "$1" = "-s" ]; then serial="$2"; shift 2; fi
cmd="$1"; shift
case "$cmd" in
  --version) echo "Android Debug Bridge version 1.0.41";;
  devices)
    echo "List of devices attached"
    for f in "$S"/dev_*; do
      [ -e "$f" ] || continue
      sn=$(basename "$f" | sed 's/^dev_//')
      if [ -e "$S/dying_$sn" ]; then
        n=$(cat "$S/dying_$sn")
        if [ "$n" -le 0 ]; then rm -f "$f" "$S/dying_$sn" "$S/avd_$sn"; continue; fi
        echo $((n-1)) > "$S/dying_$sn"
      fi
      printf '%s\t%s\n' "$sn" "$(cat "$f")"
    done;;
  emu)
    case "$1 $2" in
      "avd name") if [ -e "$S/avd_$serial" ]; then cat "$S/avd_$serial"; echo OK; else echo "error: device not found" >&2; exit 1; fi;;
      "kill "*|"kill ")
        if [ -e "$S/failkill_$serial" ]; then echo "KO: refused"; exit 1; fi
        echo 2 > "$S/dying_$serial"; echo OK;;
    esac;;
  exec-out) printf '\211PNG\r\n\032\nFAKEIMAGE';;
  install)
    for a in "$@"; do last="$a"; done
    case "$last" in
      *bad*) echo "Failure [INSTALL_PARSE_FAILED_NOT_APK]";;
      *) echo "Performing Streamed Install"; echo "Success";;
    esac;;
  logcat)
    echo "11-09 17:09:34.224  1  1 D OkHttp : Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2ln"
    echo "11-09 17:09:35.000  1  1 E AndroidRuntime: FATAL EXCEPTION: main";;
  shell)
    case "$1" in
      getprop)
        if [ "$2" = "sys.boot_completed" ]; then
          f="$S/boot_$serial"; n=$(cat "$f" 2>/dev/null || echo 0)
          if [ "$n" -le 0 ]; then echo 1; else echo $((n-1)) > "$f"; echo; fi
        fi;;
      # Like API 28: focus fields exist only in the plain dump, not in "displays".
      "dumpsys window displays"*) ;;
      "dumpsys window |"*|"dumpsys window") cat "$S/fg_$serial" 2>/dev/null;;
      pm)
        case "$2" in
          path) if grep -qx "$3" "$S/packages" 2>/dev/null; then echo "package:/data/app/$3/base.apk"; else exit 1; fi;;
          list) sed 's/^/package:/' "$S/packages" 2>/dev/null;;
        esac;;
      cmd) for a in "$@"; do last="$a"; done; echo "$last/.MainActivity";;
      am|monkey) echo "ok";;
      pidof) echo 4242;;
    esac;;
esac
exit 0
`

const fakeEmulator = `#!/bin/sh
S="$FAKE_STATE"
case "$1" in
  -list-avds) cat "$S/avds"; exit 0;;
  -version) echo "Android emulator version 99.0.0.0"; exit 0;;
esac
[ "$1" = "-avd" ] || exit 2
name="$2"; shift 2
echo "$name $*" >> "$S/emulator.log"
if [ "$name" = "crashy" ]; then
  echo "FATAL | Broken AVD system path." >&2
  exit 1
fi
n=5554
while [ -e "$S/dev_emulator-$n" ]; do n=$((n+2)); done
sn="emulator-$n"
echo device > "$S/dev_$sn"
echo "$name" > "$S/avd_$sn"
echo 2 > "$S/boot_$sn"
while [ -e "$S/dev_$sn" ]; do sleep 0.2; done
`

const fakeAvdManager = `#!/bin/sh
S="$FAKE_STATE"
echo "$*" >> "$S/avdmanager.log"
if [ "$1 $2" = "delete avd" ]; then
  grep -vx "$4" "$S/avds" > "$S/avds.tmp"; mv "$S/avds.tmp" "$S/avds"
fi
exit 0
`
