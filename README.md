English | [한국어](README.ko.md)

# HeadsetSwitchHook

HeadsetSwitchHook lets you assign your own actions to the buttons on a USB headset or other HID device, such as the call button, mute, or volume keys. It was built for the Microsoft LifeChat LX-3000, whose "Live Call" button only worked with legacy messenger software and otherwise did nothing. The tool shows whether a button's signal can be read at all, learns the button, and then runs a program or a keyboard macro on a **single press, double press, or long press**.

> Unofficial personal tool. Not affiliated with Microsoft or any headset vendor.

## Requirements
- Windows 10 / 11, x64
- Any USB HID device whose button sends a signal to the PC (headsets, presenters, foot pedals, …)

## Installation
No installation is needed. Download `HeadsetSwitchHook.exe` from the Releases page and run it.
Settings are saved to `headsetswitchhook.json` in the same folder (portable).

## Usage
1. **Signal Monitor** tab: press the headset button. If a line such as `[045E:xxxx …] len=… 01 02 …` appears, the button can be remapped. If nothing appears, the button cannot be read this way.
2. **Button Mapping** tab: click **Learn new button**, then press and release the button once.
   - Momentary buttons (separate press/release signals) support single, double, and long press.
   - Toggle buttons (one signal per press) support single and double press only.
3. Choose an action for each gesture, then click **Save**. Use **Test** to try an action on its own.
4. Closing the window keeps the app in the tray. You can enable start at sign-in on the **Settings** tab.

### Action types
- **Run program**: an exe, document, folder, or URL. Quote the path when you add arguments: `"C:\Tools\app.exe" --opt`
- **Macro**: separate steps with `;` (write a literal `;` as `\;`)

| Command | Meaning | Example |
|---|---|---|
| `key` | Press a key combo | `key ctrl+shift+m` |
| `text` | Type text (Unicode) | `text hello` |
| `wait` | Wait (ms) | `wait 200` |
| `run` | Launch program/file/URL | `run notepad.exe` |

Key names: `a`–`z`, `0`–`9`, `f1`–`f24`, `enter esc tab space backspace delete insert home end pgup pgdn up down left right ctrl shift alt win apps printscreen capslock volup voldown mute playpause next prev stop hangul hanja`

### Notes and limitations
- Signals are received in the background through Windows Raw Input. No driver is installed.
- A button's original function is **not blocked**. Remapping a volume key keeps the volume change as well.
- Functions the device handles internally (such as hardware mic mute) never reach the PC and cannot be remapped.
- Digitizer devices (touchpads and touchscreens) are excluded.
- Macro keystrokes cannot reach windows running as administrator.
- If something goes wrong, click **Save bug report** on the monitor tab. This writes `headsetswitchhook_01_bug_report_<datetime>.txt` next to the exe.

## Building
Go 1.21+, with no third-party modules (standard library and Win32 API only).
- Windows: `build.bat`
- Linux/macOS: `./build.sh`. Resources are regenerated when `llvm-rc` and `llvm-cvtres` are available.

## License
MIT
