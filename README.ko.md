[English](README.md) | 한국어

# HeadsetSwitchHook

HeadsetSwitchHook은 USB 헤드셋 같은 HID 장치의 버튼(통화 버튼, 음소거, 볼륨 등)에 원하는 기능을 연결하는 프로그램입니다. 마이크로소프트 LifeChat LX-3000의 "라이브콜" 버튼은 옛 메신저 전용이라 평소에는 아무 기능도 하지 않습니다. 그 버튼을 살려 쓰려고 만들었습니다. 먼저 버튼 신호를 읽을 수 있는지 보여 주고, 버튼을 학습한 뒤 **1회 누름 / 2회 누름 / 길게 누름**마다 프로그램 실행이나 키보드 매크로를 연결합니다.

> 비공식 개인 도구입니다. Microsoft 및 각 헤드셋 제조사와 관련이 없습니다.

## 실행 환경
- Windows 10 / 11, x64
- 버튼을 누르면 PC로 신호를 보내는 USB HID 장치(헤드셋, 프레젠터, 풋 페달 등)

## 설치
설치가 필요 없습니다. Releases에서 `HeadsetSwitchHook.exe`를 받아 실행하면 됩니다.
설정은 같은 폴더의 `headsetswitchhook.json`에 저장됩니다(포터블).

## 사용법
1. **신호 모니터** 탭에서 헤드셋 버튼을 눌러 봅니다. `[045E:xxxx …] len=… 01 02 …` 같은 줄이 나오면 재매핑할 수 있는 버튼입니다. 아무것도 안 나오면 이 방식으로는 읽을 수 없는 버튼입니다.
2. **버튼 매핑** 탭에서 **새 버튼 학습**을 누르고 버튼을 한 번 짧게 눌렀다 뗍니다.
   - 순간형(눌림/뗌 신호가 따로 옴): 1회, 2회, 길게 누름 모두 지원
   - 토글형(누를 때마다 신호가 한 번만 옴): 1회, 2회 누름만 지원
3. 누름 방식마다 동작을 정하고 **저장**을 누릅니다. **테스트** 버튼으로 동작만 따로 실행해 볼 수 있습니다.
4. 창을 닫아도 트레이에 남아 동작합니다. **설정** 탭에서 Windows 로그인 시 자동 실행을 켤 수 있습니다.

### 동작 종류
- **프로그램 실행**: exe, 문서, 폴더, URL. 인자가 있으면 경로를 따옴표로 감쌉니다. 예: `"C:\Tools\app.exe" --옵션`
- **매크로**: 단계를 `;`로 구분합니다. 글자 속의 `;`는 `\;`로 입력합니다.

| 명령 | 설명 | 예 |
|---|---|---|
| `key` | 키 조합 누르기 | `key ctrl+shift+m` |
| `text` | 문자 입력(유니코드) | `text 안녕하세요` |
| `wait` | 대기(ms) | `wait 200` |
| `run` | 프로그램/파일/URL 실행 | `run notepad.exe` |

키 이름: `a`~`z`, `0`~`9`, `f1`~`f24`, `enter esc tab space backspace delete insert home end pgup pgdn up down left right ctrl shift alt win apps printscreen capslock volup voldown mute playpause next prev stop hangul hanja`

### 참고와 한계
- Windows Raw Input으로 신호를 백그라운드에서 받습니다. 드라이버는 설치하지 않습니다.
- 버튼의 **원래 기능은 막지 않습니다.** 볼륨 버튼을 재매핑하면 볼륨 조절도 함께 일어납니다.
- 장치가 내부에서 처리하는 기능(하드웨어 마이크 음소거 등)은 PC로 신호가 오지 않아 재매핑할 수 없습니다.
- 터치패드/터치스크린(Digitizer)은 신호를 받지 않습니다.
- 관리자 권한으로 실행된 창에는 매크로 키 입력이 전달되지 않습니다.
- 문제가 생기면 모니터 탭의 **버그 리포트 저장**을 누르세요. exe 폴더에 `headsetswitchhook_01_bug_report_<일시>.txt`가 생깁니다.

## 빌드
Go 1.21 이상이 필요하고, 외부 모듈은 쓰지 않습니다(표준 라이브러리와 Win32 API만 사용).
- Windows: `build.bat`
- Linux/macOS: `./build.sh`. `llvm-rc`와 `llvm-cvtres`가 있으면 리소스도 다시 만듭니다.

## 라이선스
MIT
