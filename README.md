# GT7 Community Save Converter v0.1.0 (Beta)

Offline PS4-to-PC career migration for RyGT. This is a community project, not affiliated with Polyphony Digital, Sony or RyGT. It only handles your own, already-decrypted saves. It does not contain game files, game encryption keys, PSN credentials, saves, or network code.

## Windows player guide

1. Export `sce_sdmemory`, `DRFILEIV` and `LIVERYIV` separately using Apollo Save Tool's **Export save game to Zip**. Put all three ZIPs in the same PC folder. Do not extract them.
2. Start RyGT and create an offline career/save first if you don't already have one. Back up the entire existing CUSA24769 directory (including `download0`). Keep the original PS4 exports too.
3. Extract the release ZIP, then double-click `GT7-Save-Converter.exe` (Windows 10/11 x64). The program opens file/folder dialogs.
4. Select the three Apollo ZIP files together (Ctrl+click), then Open.
5. Select the existing PC CUSA24769 save folder, typically `RyGT\user\savedata\CUSA24769`, or its `_sd` directory. It must contain a working `gt7offline/gt7save.bin` and the other save containers.
6. Select a separate existing output folder, e.g. Desktop. Do not select any folder within your current PC save. The converter creates a new, unique `GT7-Converted-...` folder containing `_sd` and `Conversion-Report.txt`.
7. Inspect the report, and test using a separate copy of the PC save. Replace the entire _sd directory within that copy, not a file-by-file merge. Keep its original download0 folder. Launch GT7 and confirm career, garage, progress and current credits. Never overwrite your only copy.
8. Keep the original backups until everything is verified. If conversion fails, the tool stops; it does not edit the input files.

There is also a command line:
```powershell
.\GT7-Save-Converter.exe -template "C:\RyGT\user\savedata\CUSA24769" -output "C:\Users\Me\Desktop" "C:\Exports\DRFILEIV.zip" "C:\Exports\LIVERYIV.zip" "C:\Exports\sce_sdmemory.zip"
```

## Compatibility and limitations

- The conversion uses the template's record indexes/layout. It accepts known 38- and 42-record layouts, typically GT7 1.71/1.73. The 42-record layout was compared byte-for-byte against a previously user-tested conversion. Both record counts are exercised with synthetic fixtures. Other combinations are not guaranteed. The Windows executable was cross-compiled; Windows dialogs and other game versions have not been tested on hardware in this build.
- The converter reads the online career from memory.dat, merges matching named record bodies into gt7save.bin, retains non-matching PC template records, copies the original driver/livery payloads, and retains PC container metadata. It fails on missing essential records, unexpected template layouts, incompatible record magic, newer source record versions, or corrupt input. Older source record versions are copied, not upgraded. The report lists them for testing.
- Original APP_DATA is not migrated. **Custom paint, liveries and decals may not appear correctly yet.** Photos, some records and other platform-specific assets may not be restored. Local-data is initialized empty.
- The output is a migration candidate, not an assurance of in-game compatibility. This tool is not for PS4-to-PS4 region conversion, PSN account migration, or direct editing of active game saves.
- Unsigned Windows executable. If Windows shows an unknown-publisher warning, review the source and verify the checksum rather than turning off security protections.

## Privacy and design

No uploads, no networking, no Polyphony keys, no game executable or assets. No PlayStation account metadata is copied from the ZIPs: only the relevant career and driver/livery payloads are read, and the PC template supplies its own container metadata. The report is local and can contain save-derived values; do not post personal saves or reports publicly. The input files are read-only; outputs are new folders, never overwritten.

## Build from source

Go 1.23 or newer. No third-party Go modules. The Windows graphical file pickers use the Windows-provided PowerShell/WinForms, not an extra install. Run:

```powershell
go test -v
go build -buildvcs=false -trimpath -ldflags="-s -w" -o GT7-Save-Converter.exe .
```

Linux cross-build:
```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o GT7-Save-Converter.exe .
```

## Credits and license

GPL-3.0-only. See LICENSE. The career format and record-merge method are based on the public documentation and implementation by lowbit, [GT7 Enhanced Edition](https://github.com/lowbit/gt7-enhanced-edition), commit d8fa4dc0bc1517ed96ec633c45129cd09bc66bfe (src/career.h, src/career.c). This standalone Go implementation does not bundle that project's code, its patches or any game files. Go's standard library license is included in GO-LICENSE.

[Apollo Save Tool](https://github.com/bucanero/apollo-ps4/releases) is a separate project; use it to obtain your own decrypted exports. [RyGT](https://github.com/RyGT-Team/RyGT) is a separate project. All trademarks belong to their owners.
