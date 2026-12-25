# PopDock

[한국어](README.md) | **English**

A Windows launcher: click an icon pinned to the taskbar and a **vertical menu (app list)** opens right above it.
It is a single Go executable (about 2.5 MB) and needs no runtime to be installed.

## Usage

1. Run `popdock.exe --make-shortcut Games` → creates `%APPDATA%\PopDock\shortcuts\Games.lnk`
2. Drag that `.lnk` onto the taskbar to pin it
3. **Left-click** the pinned icon → app list popup / **right-click** → Jump List (apps + settings and info)
   - **Drag & drop** files (.exe, .lnk, folders, etc.) onto the popup to add items (clicking Explorer closes the popup, so turn on right-click → `Pin mode` first)
   - Click an item: launches it and closes the popup / click outside or press Esc: closes it
   - Right-click inside the popup: remove, move up/down, add files, pin mode, edit the config file (e.g. to rename items), **choose language**, **About PopDock**
   - Arrow keys + Enter and mouse-wheel scrolling are supported

A group named `게임`, `Game` or `Games` automatically gets the built-in gamepad-on-a-folder icon (`assets/game.ico`).
For other groups, use `--make-shortcut Work --icon game` or `--icon C:\path\my.ico`.
(The icon can be regenerated with `tools/genicon.py`.)

To create more groups, just run `--make-shortcut Work` again with a different name.

Config file: `%APPDATA%\PopDock\config.json` (set the `POPDOCK_CONFIG` environment variable to change the path)

## Left-click popup and right-click Jump List

| | Left-click | Right-click |
|---|---|---|
| Contents | The full app list of the group | Up to 10 apps from the top (Windows default) + add files, edit config, language, start with Windows, about, quit |
| Drawn by | PopDock (dark design, drag & drop) | The Windows shell |

- The first click starts a **background process**; after that PopDock only re-shows a hidden window, so it opens quickly. To stop it, use `Quit PopDock` in the Jump List or `popdock.exe --quit`.
- **Start with Windows (optional, off by default):** turn on `Start with Windows` in the right-click menu to start the background process at sign-in without a window, so the first click after boot is fast too. It is registered in the current user's `Run` registry key; if you move the exe to another folder, turn it off and on again.
- **Run `--quit` before replacing the exe with a new version.** The file is locked while PopDock is running.
- The number of Jump List entries depends on Windows settings and screen size; extra entries are cut from the bottom. Move your favorites to the top.
- The Jump List is registered and refreshed when the popup opens. Entries removed from the Jump List stay in the config file and may reappear at the next refresh.
- **Shortcuts created with 0.1.0 must be re-created and pinned again.** The Jump List needs a per-group identifier (AppUserModelID).
- For troubleshooting, set the `POPDOCK_LOG` environment variable to a file path to record display times and errors.

## About / Version

- In the popup, choose **right-click → `About PopDock...`** to see the name, version, and GitHub URL. Press `Yes` to open the GitHub page.
- From the command line, `popdock.exe --about` (or `--version`) shows the same information.
- Program info: PopDock / version is `version` in `about.go` (currently 0.3.0) / https://github.com/lmk/popdock

## Language

Korean and English are supported. By default PopDock **follows the system language** (English unless the system is Korean). Change it from **right-click → `Language`** in the popup; the choice is saved in the config file.

```json
{ "language": "auto" }   // "auto" (default) | "ko" | "en"
```

Language packs are JSON files in the `locales/` folder (embedded into the exe at build time). To add a new language:

1. Copy `locales/en.json` to `locales/<language code>.json` (e.g. `ja.json`) and translate the values. Keep format verbs such as `%s` / `%v` and `\n` as they are.
2. Set `"_name"` to the language name shown in the menu (e.g. `"日本語"`).
3. Rebuild — it appears in the Language menu automatically. `go test ./...` checks for missing keys and mismatched format verbs.

## Build

```
./build.sh        # Linux / macOS / Git Bash
build.bat         # Windows (double-click from cmd is fine)
# Output: dist/popdock.exe (requires Go 1.22+)
```

To set the version at build time, add `-ldflags "-X main.version=1.2.3"` (the default is `version` in `about.go`).

If you don't have Go, download the `popdock-windows` artifact produced by the GitHub Actions `build` workflow.

## Known limitations / needs verification

- Jump List registration and shortcuts are tested automatically on Windows in CI, but how they look on a real taskbar still needs verification.
- Drag-to-reorder, a rename UI, and a group management UI are planned for later versions.
