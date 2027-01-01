# PopDock

[한국어](README.md) | **English**

A Windows launcher that keeps many programs behind a single taskbar icon.
Click the icon and your program list opens right above it.

- Nothing to install. All you need is `popdock.exe`.
- Make as many icons as you like, such as "Games" and "Work".

## Getting started

**1. Get the file**
Open the latest `build` under [Actions](https://github.com/lmk/popdock/actions), download `popdock-windows` (GitHub sign-in required), and unzip it.
Put `popdock.exe` in a folder where it **will stay** (e.g. `C:\PopDock`). If you move it later, you will have to make the icons again.

**2. Make an icon**
Open that folder in File Explorer, type `cmd` in the address bar, and press Enter. In the black window, type:

```
popdock.exe --make-shortcut Games
```

Use any name in place of `Games`. If it contains spaces, put it in quotes: `"My tools"`.

**3. Pin it to the taskbar**
The folder containing the shortcut opens automatically. Drag the shortcut onto the taskbar.

**4. Add programs**
Click the pinned icon, then **right-click → Add files...** in the window that opens and pick your programs. That's it.

> To make more icons, repeat steps 2–4 with another name.

## Using PopDock

| I want to... | How |
|---|---|
| Run a program | **Left-click** the icon → click it in the list |
| Quick launch, settings | **Right-click** the icon (shows about 10 from the top) |
| Close the list | Click outside or press `Esc` |
| Add a program | Right-click in the list → `Add files...` |
| Add by drag & drop | Right-click in the list → turn on `Pin mode`, then drop files on it |
| Remove or reorder | Right-click a program in the list → `Remove from list` / `Move up` / `Move down` |
| Rename | Right-click → `Edit config file (Notepad)`, change `name`, and save |
| Open the settings menu | Right-click the icon → `PopDock settings...` |
| Make the first click after boot fast | Settings menu → `Start with Windows` |
| Change the language | Settings menu → `Language` |
| Check the version | Settings menu → `About PopDock...` |
| Quit completely | Settings menu → `Quit PopDock` |

## FAQ

**Right-clicking the icon doesn't show my programs.**
Left-click it once, then right-click again. If the icon was made with 0.1.0, unpin it and repeat steps 2–3.

**The right-click list shows only some of my programs.**
Windows limits the number. Move your favorites to the top. Left-click shows everything.

**Windows says the file is in use when I update it.**
PopDock keeps running in the background so it can open quickly. Right-click the icon → `PopDock settings...` → `Quit PopDock`, then replace the file.

**I moved the exe to another folder.**
Repeat steps 2–3. If you use Start with Windows, turn it off and on again. Your program lists are kept.

**I want a different icon image.**
Make it with `popdock.exe --make-shortcut Work --icon C:\path\my.ico`. `--icon game` is the built-in gamepad image, applied automatically when the name is `Game` or `Games`.

---

## For developers

A more detailed guide is available in Korean: [DEVELOPMENT.md](DEVELOPMENT.md)

### Command-line options

| Option | Description |
|---|---|
| `--make-shortcut <name>` | Create a shortcut to pin to the taskbar |
| `--icon game\|<.ico path>` | Set the shortcut icon (with `--make-shortcut`) |
| `--group <name>` | Open that list |
| `--background` | Start in the background without a window |
| `--quit` | Stop the background process |
| `--about`, `--version` | Program info |

### File locations

- Config: `%APPDATA%\PopDock\config.json` (override with the `POPDOCK_CONFIG` environment variable)
- Shortcuts: `%APPDATA%\PopDock\shortcuts\`
- Start with Windows: registry key `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
- Log: written when the `POPDOCK_LOG` environment variable is set to a file path

### Build

Requires Go 1.22 or later. The output is `dist/popdock.exe`.

```
build.bat         # Windows
./build.sh        # Linux / macOS / Git Bash
```

To change the version, edit both `version` in `about.go` and `versioninfo.json`. Regenerate the game icon with `tools/genicon.py`, and the app and menu icons with `tools/genuiicons.py`.
After changing the version or app icon, also run `goversioninfo -64 -icon assets/app.ico -o rsrc_windows_amd64.syso versioninfo.json` ([goversioninfo](https://github.com/josephspurrier/goversioninfo)).

### Adding a language

1. Copy `locales/en.json` to `locales/<language code>.json` (e.g. `ja.json`) and translate it. Keep `%s`, `%v`, and `\n` as they are.
2. Set `"_name"` to the language name shown in the menu.
3. Run `go test ./...` to check for missing entries, then rebuild.

### How it works and limitations

- The first process stays in the background and reuses its window and icons. Later launches just pass a request to it and exit.
- The right-click list is a Windows Jump List, separated by a per-group AppUserModelID. It is refreshed when the left-click window opens.
- Entries removed from the Jump List stay in the config and may reappear at the next refresh.
- There is no drag-to-reorder, rename screen, or group management screen yet.
