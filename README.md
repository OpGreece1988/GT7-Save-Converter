<img width="1096" height="661" alt="Screenshot 2026-12-29 113137" src="https://github.com/user-attachments/assets/3d5ccb9e-baa8-49ad-939a-fd90172bfa17" />

# GT7 Community Save Converter Version 4 — Test Build

Local GT7 career migration: established PS4 → PC conversion and experimental PC → PS4 conversion. Reverse conversion requires real-console validation before a public release. This is a community project, not affiliated with Polyphony Digital or Sony. It only handles your own, already-decrypted saves. It does not contain game files, game encryption keys, PSN credentials, saves, or automatic networking code.

## Windows player guide — PS4 to PC

1. Export `sce_sdmemory`, `DRFILEIV` and `LIVERYIV` separately using Apollo Save Tool's **Export save game to Zip**. Put all three ZIPs in the same PC folder. Do not extract them.
2. Start GT7 on PC and create an offline career/save first if you don't already have one. Close GT7 before converting.
3. Extract the release ZIP into its own writable folder outside the game save directory, then open `GT7-Save-Converter.exe` (Windows 10/11 x64). Select **PS4 TO PC** from the main menu. The app shows four steps.
   - **1. Select PlayStation ZIP folder:** browse to the folder containing exactly the three decrypted Apollo ZIP files. If ZIPs are missing, extra ZIPs are present, or a ZIP is invalid, the tool shows an error. Other non-ZIP files are ignored.
   - **2. Select original PC save:** select the existing CUSA folder, typically `<your GT7 PC installation folder>\user\savedata\CUSA24769`, or its `_sd` folder.
   - **3. Select output folder:** choose a separate existing destination, such as Desktop.
   - **4. Convert & create backups:** click **CONVERT**. Backup and conversion run locally. Wait until the app confirms success.
4. The tool automatically creates a unique backup session beside the EXE, before conversion:

```
GT7-Save-Converter/
  GT7-Save-Converter.exe
  backup/
    YYYY-MM-DD_HH-MM-SS-<unique>/
      backup Original PS4/    (all three original Apollo ZIPs)
      PC Original backup/   (entire original CUSA save folder, including download0 if present)
```

All backup files are copied and checked with SHA-256. A new backup is created every run; older backups are never replaced. Conversion uses the verified copies. If a valid backup cannot be created, conversion stops. The PC must have enough space for the backup and new converted save. Backups contain personal save data; keep them private.

5. Click **Open output** to view the new `GT7-Converted-...` folder containing `_sd` and `Conversion-Report.txt`. **Open backups** opens the backup directory.
6. Inspect the report, and test using a separate copy of the PC save. Replace the entire _sd directory within that copy, not a file-by-file merge. Keep its original download0 folder. Launch GT7 and confirm career, garage, progress and current credits. Never overwrite your only copy.

The command-line workflow is also available on Linux. For advanced Windows scripting, you can build a console version from the source by omitting the `-H windowsgui` linker flag. Both workflows use the same automatic backup logic:
```powershell
.\GT7-Save-Converter.exe -template "C:\Games\GT7\user\savedata\CUSA24769" -output "C:\Users\Me\Desktop" "C:\Exports\DRFILEIV.zip" "C:\Exports\LIVERYIV.zip" "C:\Exports\sce_sdmemory.zip"
```

To use the folder-based command-line workflow, use `-apollo-folder "C:\Exports"` in place of the three individual ZIP arguments.

## PC to PS4 — experimental test build

1. Close GT7 and select **PC TO PS4**. Step 1: choose your original PC CUSA save or its _sd folder.
2. Step 2: choose the folder containing the three original, decrypted Apollo ZIPs exported from the matching PS4 profile and title. For the native offline patch, include a fourth export, `gt7offline`, from the same PS4.
3. Choose a separate output directory. Press CONVERT. Verified copies of the input files are created before any conversion.
4. Open output. The three standard ZIPs (sce_sdmemory.zip, DRFILEIV.zip, LIVERYIV.zip) retain the PS4 destination metadata and are verified by reopening their contents. If the matching native offline archive was provided, gt7offline.zip is also generated. **Three standard ZIPs alone are not sufficient to migrate the active career of a patched offline game.**
5. Read the report and the embedded PC → PS4 tutorial. On a separate test profile, keep the original encrypted PS4 saves on a separate USB device. Extract each output ZIP directly into PS4/APOLLO on the test USB (one container folder per save, with sce_sys/param.sfo directly inside). Apollo source identifies these extracted saves by their SFO. Use USB Saves and Copy save game to HDD only after checking the exact target title and profile. Console import/load and persistence have not been verified. Do not overwrite your only save.

The experimental reverse route uses the PC's gt7offline/gt7save.bin records, preserves the ordering, duplicate telemetry records, fixed capacity and metadata of the PS4 memory.dat template, and transfers the PC driver/livery payloads into the target containers. It refuses incompatible record versions instead of guessing. For the native patch save, it uses the optional native PS4 gt7offline target's own record layout and metadata. A stale/incompatible online cache is retained if a compatible native offline conversion succeeds. The converter does not encrypt saves; Apollo performs the console import. The three-output-only branch is a cache transfer candidate, not confirmed offline career recovery.

The reverse command-line route uses the same backup logic: add `-reverse` to the regular command. For either direction, always use the same compatible game version; do not use PSN or install onto a profile you do not own.

## Community hub

Our Discord community offers a 24/7 live server, custom events, over 1,000 car setups and player support. For questions, problems or feedback, use **Join Our Discord** in the application or visit [Gran Turismo 7 Community Server](https://discord.gg/6UVw7KBqUM). The optional links open the default browser only when clicked. The converter itself does not connect to the internet or upload save data.

## In-app guides

The home screen's gold **PRESS BEFORE START — VERY IMPORTANT** opens Car Designs & Decals. Each conversion screen has its own gold **PRESS BEFORE START — TUTORIAL**. All three are embedded, scrollable and available offline; Apollo's download link opens the browser only when clicked.

## PlayStation 4 supported Title IDs

| Title ID | PS4 → PC |
|---|---|
| CUSA24765 | Supported |
| CUSA24767 | Supported |
| CUSA24769 | Supported |
| CUSA24771 | Supported |

Support reflects the existing forward workflow and user-reported player-save tests; it does not establish reverse compatibility. Matching local saves and versions are required.

## PlayStation 5 — Coming Soon

Planned GT7 Title IDs: PPSA01317 and PPSA01316. PS5 → PC and PC → PS5 are visible but disabled. PS5 save conversion is not implemented.

## Compatibility and limitations

- The conversion uses the template's record indexes/layout. It accepts known 38- and 42-record layouts, typically GT7 1.71/1.73. The 42-record layout was compared byte-for-byte against a previously user-tested conversion. Both record counts are exercised with synthetic fixtures. Other combinations are not guaranteed. The earlier native Windows build was successfully tested by the project owner. The Version 4 test build and all three embedded guides were cross-compiled; Windows visual/interaction and PS4 real-console tests remain outstanding. Other game versions are not guaranteed.
- The converter reads the online career from memory.dat, merges matching named record bodies into gt7save.bin, retains non-matching PC template records, copies the original driver/livery payloads, and retains PC container metadata. It fails on missing essential records, unexpected template layouts, incompatible record magic, newer source record versions, or corrupt input. Older source record versions are copied, not upgraded. The report lists them for testing.
- Original APP_DATA is not migrated. **Custom paint, liveries and decals may not appear correctly yet.** Photos, some records and other platform-specific assets may not be restored. Local-data is initialized empty.
- The output is a migration candidate, not an assurance of in-game compatibility. This tool is not for PS4-to-PS4 region conversion, PSN account migration, or direct editing of active game saves.
- Unsigned Windows executable. If Windows shows an unknown-publisher warning, review the source and verify the checksum rather than turning off security protections.

## Privacy and design

No uploads, no automatic networking, no Polyphony keys, no game executable or assets. In the forward direction, no PlayStation account metadata is imported into the converted PC save. In reverse, the converter preserves metadata from the user’s matching original PS4 destination exports; PC metadata is not copied into PS4 archives. The separate local PS4 backup preserves the original ZIPs intact, including their original metadata. The report is local and can contain save-derived values; do not post personal saves or reports publicly. The input files are read-only; outputs are new folders, never overwritten.

## Build from source

Go 1.23 or newer. No third-party Go modules. The graphical wizard uses the native Windows API. No PowerShell, .NET runtime, or third-party libraries are required. Run:

```powershell
go test -v
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o GT7-Save-Converter.exe .
```

Linux cross-build:
```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o GT7-Save-Converter.exe .
```

## License

The community logo was provided by the project owner. Gran Turismo and associated marks belong to their respective owners; the code license does not grant any trademark rights.


GPL-3.0-only. See LICENSE. The career format and record-merge method are based on the public documentation and implementation by lowbit, [GT7 Enhanced Edition](https://github.com/lowbit/gt7-enhanced-edition), commit d8fa4dc0bc1517ed96ec633c45129cd09bc66bfe (src/career.h, src/career.c). This standalone Go implementation does not bundle that project's code, its patches or any game files. Go's standard library license is included in GO-LICENSE.

[Apollo Save Tool](https://github.com/bucanero/apollo-ps4/releases) is a separate project; use it to obtain your own decrypted exports. All trademarks belong to their owners.
