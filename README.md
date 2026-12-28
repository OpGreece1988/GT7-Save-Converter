# GT7 Community Save Converter Version 2

Offline PS4-to-PC career migration for RyGT. This is a community project, not affiliated with Polyphony Digital, Sony or RyGT. It only handles your own, already-decrypted saves. It does not contain game files, game encryption keys, PSN credentials, saves, or automatic networking code.

## Windows player guide

1. Export `sce_sdmemory`, `DRFILEIV` and `LIVERYIV` separately using Apollo Save Tool's **Export save game to Zip**. Put all three ZIPs in the same PC folder. Do not extract them.
2. Start RyGT and create an offline career/save first if you don't already have one. Close RyGT before converting.
3. Extract the release ZIP into its own writable folder outside the game save directory, then open `GT7-Save-Converter.exe` (Windows 10/11 x64). The app shows four steps in one window.
   - **1. Select PlayStation ZIP folder:** browse to the folder containing exactly the three decrypted Apollo ZIP files. If ZIPs are missing, extra ZIPs are present, or a ZIP is invalid, the tool shows an error. Other non-ZIP files are ignored.
   - **2. Select original RyGT save:** select the existing CUSA folder, typically `RyGT\user\savedata\CUSA24769`, or its `_sd` folder.
   - **3. Select output folder:** choose a separate existing destination, such as Desktop.
   - **4. Convert & create backups:** click **CONVERT**. Backup and conversion run locally. Wait until the app confirms success.
4. The tool automatically creates a unique backup session beside the EXE, before conversion:

```
GT7-Save-Converter/
  GT7-Save-Converter.exe
  backup/
    YYYY-MM-DD_HH-MM-SS-<unique>/
      backup Original PS4/    (all three original Apollo ZIPs)
      RyGT Original backup/   (entire original CUSA save folder, including download0 if present)
```

All backup files are copied and checked with SHA-256. A new backup is created every run; older backups are never replaced. Conversion uses the verified copies. If a valid backup cannot be created, conversion stops. The PC must have enough space for the backup and new converted save. Backups contain personal save data; keep them private.

5. Click **Open output** to view the new `GT7-Converted-...` folder containing `_sd` and `Conversion-Report.txt`. **Open backups** opens the backup directory.
6. Inspect the report, and test using a separate copy of the PC save. Replace the entire _sd directory within that copy, not a file-by-file merge. Keep its original download0 folder. Launch GT7 and confirm career, garage, progress and current credits. Never overwrite your only copy.

The command-line workflow is also available on Linux. For advanced Windows scripting, you can build a console version from the source by omitting the `-H windowsgui` linker flag. Both workflows use the same automatic backup logic:
```powershell
.\GT7-Save-Converter.exe -template "C:\RyGT\user\savedata\CUSA24769" -output "C:\Users\Me\Desktop" "C:\Exports\DRFILEIV.zip" "C:\Exports\LIVERYIV.zip" "C:\Exports\sce_sdmemory.zip"
```

To use the folder-based command-line workflow, use `-apollo-folder "C:\Exports"` in place of the three individual ZIP arguments.

## Community support

For questions, problems or feedback, use **Join Discord** in the application or visit [Gran Turismo 7 Community Server](https://discord.gg/6UVw7KBqUM). The optional links open the default browser only when clicked. The converter itself does not connect to the internet or upload save data.

## In-app guides

Click **Press Before Start** for the complete PS4-to-PC tutorial. Click **Design of Your Cars** for the guide to saved liveries, paints and decals. Both guides are embedded, scrollable and available offline. The Apollo Save Tool link opens the browser only when clicked.

## Title ID test status

| Title ID | Converter test status |
|---|---|
| CUSA24765 | Not tested |
| CUSA24767 | Tested |
| CUSA24769 | Tested |
| CUSA24771 | Not tested |

“Not tested” does not mean incompatible. The converter validates the save files and PC template. Full compatibility is not guaranteed.

## Compatibility and limitations

- The conversion uses the template's record indexes/layout. It accepts known 38- and 42-record layouts, typically GT7 1.71/1.73. The 42-record layout was compared byte-for-byte against a previously user-tested conversion. Both record counts are exercised with synthetic fixtures. Other combinations are not guaranteed. The earlier native Windows build was successfully tested by the project owner. The final Version 2 layout and embedded guides were cross-compiled and await the final Windows visual/interaction test. Other game versions are not guaranteed.
- The converter reads the online career from memory.dat, merges matching named record bodies into gt7save.bin, retains non-matching PC template records, copies the original driver/livery payloads, and retains PC container metadata. It fails on missing essential records, unexpected template layouts, incompatible record magic, newer source record versions, or corrupt input. Older source record versions are copied, not upgraded. The report lists them for testing.
- Original APP_DATA is not migrated. **Custom paint, liveries and decals may not appear correctly yet.** Photos, some records and other platform-specific assets may not be restored. Local-data is initialized empty.
- The output is a migration candidate, not an assurance of in-game compatibility. This tool is not for PS4-to-PS4 region conversion, PSN account migration, or direct editing of active game saves.
- Unsigned Windows executable. If Windows shows an unknown-publisher warning, review the source and verify the checksum rather than turning off security protections.

## Privacy and design

No uploads, no automatic networking, no Polyphony keys, no game executable or assets. No PlayStation account metadata is imported into the converted save: only the relevant career and driver/livery payloads are used, and the PC template supplies its own container metadata. The separate local PS4 backup preserves the original ZIPs intact, including their original metadata. The report is local and can contain save-derived values; do not post personal saves or reports publicly. The input files are read-only; outputs are new folders, never overwritten.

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

## Credits and license

**Special thanks to the RyGT Team.** A huge thank you for your incredible work, dedication and contribution to the Gran Turismo community. Without your project, none of our work would have been possible.

- [RyGT Team](https://github.com/RyGT-Team)
- [RyGT Project](https://github.com/RyGT-Team/RyGT)
- [Official RyGT Discord](https://discord.gg/wXs3YQujSt)

The community logo was provided by the project owner. Gran Turismo and associated marks belong to their respective owners; the code license does not grant any trademark rights.


GPL-3.0-only. See LICENSE. The career format and record-merge method are based on the public documentation and implementation by lowbit, [GT7 Enhanced Edition](https://github.com/lowbit/gt7-enhanced-edition), commit d8fa4dc0bc1517ed96ec633c45129cd09bc66bfe (src/career.h, src/career.c). This standalone Go implementation does not bundle that project's code, its patches or any game files. Go's standard library license is included in GO-LICENSE.

[Apollo Save Tool](https://github.com/bucanero/apollo-ps4/releases) is a separate project; use it to obtain your own decrypted exports. [RyGT](https://github.com/RyGT-Team/RyGT) is a separate project. All trademarks belong to their owners.
