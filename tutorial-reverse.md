
# 💾・𝑮𝑻𝟕 — 𝑷𝑪 𝒕𝒐 𝑷𝑺𝟒

**Complete Step-by-Step User Guide**

Transfer your Gran Turismo 7 Career from PC back to your PlayStation 4 without starting your journey from the beginning.

Our free, open-source community tool provides an easy-to-use conversion system with automatic backups.

━━━━━━━━━━━━━━━━━━━━

# 📋・𝑹𝒆𝒒𝒖𝒊𝒓𝒆𝒎𝒆𝒏𝒕𝒔

- PlayStation 4 running GoldHEN.
- Your existing Gran Turismo 7 PC save.
- A matching offline Gran Turismo 7 PS4 save.
- Windows 10 or Windows 11 (64-bit).
- [Apollo Save Tool](https://github.com/bucanero/apollo-ps4/releases).
- A PS4-compatible USB storage device.
- GT7 Save Converter.
- Enough free storage space for your saves and backups.

**No FileZilla or FTP connection is required.**

━━━━━━━━━━━━━━━━━━━━

# 1️⃣・𝑳𝒐𝒄𝒂𝒕𝒆 𝒀𝒐𝒖𝒓 𝑷𝑪 𝑺𝒂𝒗𝒆

1. Close Gran Turismo 7 completely.
2. Open Windows File Explorer.
3. Navigate to your GT7 PC installation folder.
4. Open the following directory:

`<your GT7 PC installation folder>\user\savedata\CUSA24769\`

5. Locate the `_sd` folder.
6. Confirm that this is the save containing the Career and Garage you wish to transfer.

**Do not delete, move or modify your original PC save files.**

The converter will use this save as the source for your PlayStation conversion.

━━━━━━━━━━━━━━━━━━━━

# 2️⃣・𝑷𝒓𝒆𝒑𝒂𝒓𝒆 𝒀𝒐𝒖𝒓 𝑷𝑺𝟒 𝑺𝒂𝒗𝒆

The converter requires a matching offline PS4 save to use as a destination template.

**IMPORTANT FOR PATCHED OFFLINE GT7:** the three standard Apollo archives contain the career cache and external containers. The offline patch stores active career data separately in `gt7offline/gt7save.bin`. Export the `gt7offline` save to ZIP as well if your PS4 has this entry. Three ZIPs alone are an experimental cache transfer, not a complete native offline career migration.

If you do not already have an offline GT7 save on your PlayStation 4:

1. Turn on your PlayStation 4.
2. Select the local user profile on which you intend to play GT7.
3. Enable GoldHEN.
4. Launch Gran Turismo 7.
5. Start a new offline Career.
6. Allow the game to create its save files.
7. Close the game completely.
8. Connect your USB storage device.

**Always use a PS4 save that matches your intended local user profile and installed game region.**

━━━━━━━━━━━━━━━━━━━━

# 3️⃣・𝑬𝒙𝒑𝒐𝒓𝒕 𝒀𝒐𝒖𝒓 𝑷𝑺𝟒 𝑺𝒂𝒗𝒆

There are two methods available for accessing your original offline Gran Turismo 7 PS4 save.

## 💽 METHOD A — HDD SAVES

This is the recommended method if Apollo can access your PS4's internal storage normally.

1. Connect your USB storage device to your PS4.
2. Open Apollo Save Tool.
3. Select **HDD Saves**.
4. Wait for Apollo to load your saved games.
5. Locate Gran Turismo 7.
6. Find the following three save entries:

- `sce_sdmemory`
- `DRFILEIV`
- `LIVERYIV`

7. Select `sce_sdmemory`.
8. Open its available options.
9. Select **Export save game to Zip**.
10. Select your USB device as the export destination, if available.
11. Wait until the export is complete.
12. Return to the save list.
13. Select `DRFILEIV` and repeat the same process.
14. Select `LIVERYIV` and repeat the same process.

You are exporting the required PS4 save files directly from your console's internal storage.

## 🔌 METHOD B — USB SAVES

Use this alternative method if Apollo freezes or cannot load your HDD Saves.

1. Connect your USB storage device to your PS4.
2. Return to the PS4 home screen.
3. Open **Settings**.
4. Select **Application Saved Data Management**.
5. Select **Saved Data in System Storage**.
6. Select **Copy to USB Storage Device**.
7. Locate Gran Turismo 7.
8. Select all available GT7 saves.
9. Press **Copy**, if permitted.
10. Wait until the copying process is complete.
11. Return to the PS4 home screen.
12. Open Apollo Save Tool.
13. Select **USB Saves**.
14. Locate Gran Turismo 7.
15. Select `sce_sdmemory`.
16. Select **Export save game to Zip**.
17. Select your USB device as the export destination, if available.
18. Wait until the export is complete.
19. Repeat the same process for `DRFILEIV` and `LIVERYIV`.

For a patched offline career, also locate `gt7offline` in the same Apollo save list and export it using the same procedure.

If Apollo only offers an HDD export destination, transfer the exported ZIP files to your USB device before continuing.

# 🚨 IMPORTANT

**ALL THREE PS4 SAVES MUST BE EXPORTED AS DECRYPTED ZIP FILES USING APOLLO.**

The original encrypted PlayStation save files cannot be used directly by the converter.

━━━━━━━━━━━━━━━━━━━━

# 4️⃣・𝑻𝒓𝒂𝒏𝒔𝒇𝒆𝒓 𝒀𝒐𝒖𝒓 𝑷𝑺𝟒 𝑺𝒂𝒗𝒆 𝒕𝒐 𝑷𝑪

1. Wait until all three exports are completed.
2. Safely disconnect your USB device from the PS4.
3. Connect it to your PC.
4. Open Windows File Explorer.
5. Select **This PC**.
6. Open your USB device.
7. Locate the three exported Apollo ZIP files.
8. Create a folder on your Desktop named `GT7 PS4 Offline Save`.
9. Copy all three ZIP files into this folder.

**DO NOT EXTRACT THE ORIGINAL APOLLO ZIP FILES.**

The folder must contain the three required ZIP files. For the native offline patch, include the matching `gt7offline` ZIP in the same folder as a fourth file. Remove unrelated ZIP files.

━━━━━━━━━━━━━━━━━━━━

# 5️⃣・𝑶𝒑𝒆𝒏 𝒕𝒉𝒆 𝑮𝑻𝟕 𝑺𝒂𝒗𝒆 𝑪𝒐𝒏𝒗𝒆𝒓𝒕𝒆𝒓

1. Download the Windows x64 release.
2. Right-click the downloaded ZIP file.
3. Select **Extract All**.
4. Extract it into a separate folder outside your game save directory.
5. Open the extracted folder.
6. Double-click `GT7-Save-Converter.exe`.
7. From the main menu, select **PC to PS4**.

The application contains four simple steps.

━━━━━━━━━━━━━━━━━━━━

# 6️⃣・𝑼𝒔𝒊𝒏𝒈 𝒕𝒉𝒆 𝑪𝒐𝒏𝒗𝒆𝒓𝒕𝒆𝒓

## 🔵 STEP 1 — Select original PC save

1. Click the first **Browse folder** button.
2. Navigate to your existing PC save folder.
3. Select:

`<your GT7 PC installation folder>\user\savedata\CUSA24769\`

4. Confirm your selection.

You can also select its `_sd` folder.

## 🔵 STEP 2 — Select PlayStation ZIP folder

1. Click the second **Browse folder** button.
2. Navigate to your Desktop.
3. Select `GT7 PS4 Offline Save`.
4. Confirm your selection.

**Select the entire folder, NOT the individual ZIP files.**

This folder provides the matching offline PS4 save required for the conversion. Include the `gt7offline` ZIP for native offline career migration. If you have only three ZIPs, the tool will warn you that it can only create an experimental three-archive output.

## 🔵 STEP 3 — Select output folder

1. Click the third **Browse folder** button.
2. Choose a separate destination, such as your Desktop.
3. Confirm your selection.

The converted PlayStation save files will be exported to this location.

## 🟢 STEP 4 — Convert & create backups

1. Verify that all three folders have been selected.
2. Make sure Gran Turismo 7 is completely closed.
3. Click **CONVERT**.
4. Wait for the success message.

**DO NOT CLOSE THE TOOL DURING CONVERSION.**

━━━━━━━━━━━━━━━━━━━━

# 🛡️・𝑨𝒖𝒕𝒐𝒎𝒂𝒕𝒊𝒄 𝑩𝒂𝒄𝒌𝒖𝒑 𝑺𝒚𝒔𝒕𝒆𝒎

Before conversion, the tool creates verified backups of:

- Your entire original PC save.
- All original PlayStation ZIP files, including the optional `gt7offline` archive.

Backups are stored in the `backup` folder next to the converter.

Every conversion creates a separate backup. Previous backups are never overwritten.

Use **Open backups** to access them.

**Your original PC and PS4 input files are not overwritten during conversion.**

━━━━━━━━━━━━━━━━━━━━

# 7️⃣・𝑰𝒏𝒔𝒕𝒂𝒍𝒍 𝒀𝒐𝒖𝒓 𝑪𝒐𝒏𝒗𝒆𝒓𝒕𝒆𝒅 𝑷𝑺𝟒 𝑺𝒂𝒗𝒆

## 📦 PREPARE THE CONVERTED FILES

1. Click **Open output**.
2. Locate the newly converted save files.
3. Confirm that the following three ZIP files have been created:

- `sce_sdmemory.zip`
- `DRFILEIV.zip`
- `LIVERYIV.zip`

If you supplied a native `gt7offline` template, the output also contains `gt7offline.zip`. For patched offline GT7, **do not install a three-ZIP-only output and expect your offline career to change**. First export the matching native offline save and convert again. Read `Conversion-Report.txt` before installing.

4. Connect your USB storage device to your PC.
5. Open your USB device in Windows File Explorer.
6. Create the following folder structure, if it does not already exist:

`PS4\APOLLO\`

7. Inside the `APOLLO` folder, create three separate folders:

- `sce_sdmemory`
- `DRFILEIV`
- `LIVERYIV`
- `gt7offline` (only when the native archive was generated)

8. Extract each converted ZIP so the container folder appears directly under `PS4\APOLLO\`. The ZIP already contains its container folder; do not extract it inside another folder of the same name.

Your USB folder structure should look like this:

`PS4\APOLLO\sce_sdmemory\`

`PS4\APOLLO\DRFILEIV\`

`PS4\APOLLO\LIVERYIV\`

`PS4\APOLLO\gt7offline\` (if generated)

Ensure each extracted save retains its original internal files and `sce_sys` directory, including `param.sfo`. Do not create unnecessary nested folders.

# 🚨 IMPORTANT

**UNLIKE THE ORIGINAL APOLLO ZIP FILES USED FOR CONVERSION, THE CONVERTED ZIP FILES MUST BE EXTRACTED BEFORE IMPORTING THEM INTO APOLLO.**

## 🎮 IMPORT YOUR CONVERTED SAVE TO PS4

1. Safely disconnect your USB device from your PC.
2. Connect it to your PlayStation 4.
3. Select your intended offline GT7 user profile.
4. Enable GoldHEN.
5. Make sure Gran Turismo 7 is closed.
6. Keep a recoverable backup of the existing PS4 save before replacing it.
7. Open Apollo Save Tool.
8. Select **USB Saves**.
9. Locate the three converted Gran Turismo 7 save entries.
10. Select `sce_sdmemory`.
11. Select **Copy save to HDD**.
12. Confirm the correct destination save and user profile.
13. Wait until the operation is complete.
14. Return to the save list.
15. Repeat the process for `DRFILEIV`.
16. Repeat the process for `LIVERYIV`.
17. If you generated `gt7offline.zip`, locate the extracted `gt7offline` entry and use the same procedure for that native offline save.
18. Confirm that all required saves have been copied to your PS4.

Only confirm an overwrite if you have selected the correct matching offline save and have a recoverable backup.

**If Apollo cannot recognise the extracted saves or reports an error, stop the installation and contact our community for assistance.**

━━━━━━━━━━━━━━━━━━━━

# 8️⃣・𝑻𝒊𝒎𝒆 𝒕𝒐 𝑹𝒂𝒄𝒆!

1. Close Apollo Save Tool.
2. Return to your PlayStation 4 home screen.
3. Launch Gran Turismo 7.
4. Open your World Map.
5. Check your Career Progress.
6. Check your Credits.
7. Open your Garage.
8. Verify your vehicles and other available progress.

If anything goes wrong, close the game and restore your original PS4 save.

━━━━━━━━━━━━━━━━━━━━

# 🎨・𝑳𝒊𝒗𝒆𝒓𝒊𝒆𝒔 & 𝑫𝒆𝒄𝒂𝒍𝒔

**COMPLETE LIVERIES AND CUSTOM DECALS ARE NOT TRANSFERRED.**

Please refer to the **PRESS BEFORE START — VERY IMPORTANT** section inside the application for detailed information about these limitations.

━━━━━━━━━━━━━━━━━━━━

# 📊・𝑪𝒖𝒓𝒓𝒆𝒏𝒕 𝑺𝒕𝒂𝒕𝒖𝒔

🟡 PC to PS4 conversion — Pending real-console validation.

🟢 Automatic backup system.

🟡 PC-side archive structure verified; real console load and relaunch still require validation.

🔴 Complete livery and decal transfer — Not supported.

**This conversion is intended for offline PlayStation 4 saves using GoldHEN and Apollo Save Tool.**

Official PSN use is not supported. Use matching game builds and your own local profile. Keep the original encrypted PS4 save on a separate USB device before attempting a console import.

━━━━━━━━━━━━━━━━━━━━

# 🛠️・𝑺𝒖𝒑𝒑𝒐𝒓𝒕

For assistance, use the **Join Discord** button inside the application.

The converter is free, open source (GPL-3.0), and does not upload your personal save files.

**Always keep your original backups private and safe.**

━━━━━━━━━━━━━━━━━━━━

**𝑵𝒆𝒘 𝑷𝒍𝒂𝒕𝒇𝒐𝒓𝒎. 𝑺𝒂𝒎𝒆 𝑪𝒂𝒓𝒆𝒆𝒓. 𝑺𝒂𝒎𝒆 𝑷𝒂𝒔𝒔𝒊𝒐𝒏.** 🏁
