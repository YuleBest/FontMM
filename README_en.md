<div align="center">

<img src="./docs/assets/logo.png" alt="FontMM" width="88" />

# FontMM

A Magisk module for ColorOS font customization, with a built-in WebUI and handy features. Open source and free.

[中文简体](README.md) · **English**

[![Release][release-badge]][release-url]
[![Downloads][downloads-badge]][downloads-url]
[![License][license-badge]][license-url]
[![Ask DeepWiki][deepwiki-badge]][deepwiki-url]

[Features](#features) · [Installation](#installation) · [Usage](#usage) · [FAQ](#faq) · [Credits](#credits)

| ![WebUI home](./docs/assets/webui_主页.webp) | ![WebUI font configuration (multi-weight)](./docs/assets/webui_配置.webp) | ![WebUI font test](./docs/assets/webui_字体测试.webp) |
| :------------------------------------------: | :-----------------------------------------------------------------------: | :---------------------------------------------------: |
|                     Home                     |                     Font configuration (multi-weight)                     |                       Font test                       |

</div>

## Features

- **Separate font selection per slot**: supports independent fonts for Simplified Chinese, Traditional Chinese, Latin & digits, monospace, Japanese, Korean, and Emoji
- **Material-style Web UI manager**
- Supports **variable font / multi-weight** mode switching per slot
- **Full Unicode 18.0 coverage**: built-in supplementary fonts as a fallback for CJK Extension blocks
- **Built-in font preloading**: no separate font preloader needed

## Supported environment

| Item                    | Requirement               |
| ----------------------- | ------------------------- |
| Tested system           | ColorOS _16 - 17_         |
| Tested root environment | Magisk _20.4+_ / KernelSU |
| Supported font format   | `.ttf`                    |

## Installation

> After installation, select Roboto as the system font in system settings so that weight mapping works correctly!

### Choose the package

[![Release][release-badge]][release-url] provides two zip packages that differ only in whether a font is bundled:

| Package name       | Contents                                                              | When to use                                                                        |
| ------------------ | --------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `..._preplace.zip` | Includes bundled Simplified Chinese font `FONTS/hans.ttf` (OPPO Sans) | **Fresh install**; works out of the box after flashing                             |
| `..._template.zip` | `FONTS/` is an empty directory                                        | **Module update**; automatically inherits fonts from the old module and is smaller |

### Install dependencies

Configure the dependencies according to your root manager:

| Dependency        | KernelSU and forks                                                                                                                                                                                                                        | Magisk and forks                                                                                                                                                   |
| ----------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Metamodule**    | Tested: [mountify](https://github.com/backslashxx/mountify/releases), [hybrid_mount](https://github.com/Hybrid-Mount/meta-hybrid_mount). If your manager supports metamodules[^1], it is **required**; otherwise the module cannot mount. | Not needed                                                                                                                                                         |
| **Zygisk**        | [Zygisk Next](https://github.com/Dr-TSNG/ZygiskNext/releases) or [ReZygisk](https://github.com/PerformanC/ReZygisk/releases)                                                                                                              | Enable built-in Zygisk in settings                                                                                                                                 |
| **WebUI support** | Built into the manager, nothing else to install                                                                                                                                                                                           | Requires a standalone app: [WebUI X Portable](https://github.com/MMRLApp/WebUI-X-Portable) or [KsuWebUI Standalone](https://github.com/5ec1cff/KsuWebUIStandalone) |

Notes:

- **Only one Zygisk implementation can be enabled**: Magisk's built-in Zygisk and standalone providers cannot run at the same time. If you use a standalone implementation such as ReZygisk, turn off Magisk's built-in Zygisk.
- **Zygisk Next users**: in its WebUI, change the "Exclusion list strategy" to **restore mounts only**.

  <img src="./docs/assets/zygisk-next_仅还原挂载演示.webp" alt="Set Zygisk Next exclusion list strategy to restore mounts only" width="300" />

- **Manager configuration**: this module has built-in font preloading, so you don't have to disable "Umount modules by default" and "Umount modules (kernel-level)"; **however, disabling them is still recommended**, because only then can the module cover as many scenarios as possible. If you choose to keep them enabled, use App Profile to disable "umount modules" for problematic apps individually and restart those apps.

> [!TIP]
> **Fontloader is no longer needed**: **this module already includes the same capability**. If you previously installed Fontloader, flashing this module will automatically add a `disable` file to deactivate it (its data is untouched; delete that file to restore it).

## Usage

### Change fonts

1. Open your root manager's WebUI, go to FontMM, and switch to the "Config" page
2. Select fonts for each slot, tap "Apply fonts", then reboot for the changes to take effect

Slot reference:

| Slot                    | Required | When not selected                    |
| ----------------------- | -------- | ------------------------------------ |
| **Simplified Chinese**  | **Yes**  | Cannot apply                         |
| **Traditional Chinese** | Optional | **Falls back to Simplified Chinese** |
| **Latin & digits**      | Optional | **Falls back to Simplified Chinese** |
| **Japanese**            | Optional | Keeps the system Japanese font       |
| **Korean**              | Optional | Keeps the system Korean font         |
| **Monospace**           | Optional | Keeps the system monospace font      |
| **Emoji**               | Optional | Keeps the system default Emoji       |

> [!TIP]
> If a selected font already contains Chinese glyphs[^2], applying it will **automatically trim it to a Latin-only subset**.[^3]

### Multi-weight mode (static tiers)

For font families that provide separate files for each weight, you can toggle "**Variable font | Multi-weight**" independently in the upper-right corner of each card on the "Config" page (Monospace and Emoji remain single-file):

- **9 weight tiers supported**: `100` - `900`
- **Free selection with automatic fill-in**: in multi-weight mode, Simplified Chinese needs at least 1 tier selected; unselected tiers automatically point to the nearest selected weight in the font configuration
- **Settings are kept separately**: switching between "Variable font" and "Multi-weight" does not delete the font selected in the other mode, so you can switch back at any time
- **Weight override is disabled automatically**: when all configured variable font slots are in multi-weight mode (or no variable font is active), "Advanced settings → Weight override mode" is disabled automatically; when mixed (e.g. Chinese in multi-weight + Latin in variable font), the override applies only to variable font slots

### Weight override

When a selected font is a **variable font** and its wght axis range doesn't match the actual weight grades, you can override the mapping in "Advanced settings":

| Mode                          | Description                                                                 |
| ----------------------------- | --------------------------------------------------------------------------- |
| **Do nothing**                | Default; out-of-range weights are handled by the system                     |
| **Clamp weight grades**       | Remove weight entries outside the range                                     |
| **Distribute weights evenly** | Keep all 9 weight grades, leave 400 unchanged, interpolate both ends evenly |
| **Custom mapping**            | Define your own mapping for weights 1-1000                                  |

### Place fonts manually

You can also skip the WebUI and put fonts directly into `/data/adb/modules/FontMM/FONTS/`:

| File name   | Purpose                       |
| ----------- | ----------------------------- |
| `hans.ttf`  | Simplified Chinese (required) |
| `hant.ttf`  | Traditional Chinese           |
| `en.ttf`    | Latin & digits                |
| `ja.ttf`    | Japanese                      |
| `ko.ttf`    | Korean                        |
| `mono.ttf`  | Monospace                     |
| `emoji.ttf` | Emoji                         |

To use multi-weight mode manually, put the weight files in `FONTS/multi/<slot>/<weight>.ttf` (`<slot>` is `hans`/`hant`/`en`/`ja`/`ko`, `<weight>` is `100`–`900`), and write the corresponding switches in `FONTS/slot-modes.txt` (e.g. `hans=multi`, `en=single`, `ja=multi`).

Then run `sh /data/adb/modules/FontMM/apply.sh` and reboot. The fallback logic is the same as in the WebUI.

### Verify module integrity

Check whether the scripts and binaries inside the module have been tampered with or corrupted:

```sh
sh /data/adb/modules/FontMM/tools/verify-sha256.sh
```

GitHub Release zip assets are accompanied by `.sha256` files, which you can use with `sha256sum -c` to verify download integrity.

## FAQ

**Q: The font didn't change after installing the module?**

A: Make sure your system is ColorOS 16+ and that you have completed [Install dependencies](#install-dependencies), then reboot your device.

**Q: Will updating the module lose my configured fonts?**

A: No. When an existing FontMM installation is detected, the module enters update mode and inherits fonts from the old module's `FONTS/`.

**Q: The home page shows "Font preloader not active". What should I do?**

A: It means no usable Zygisk environment was detected. Apps with "umount modules" enabled may render fonts incorrectly; configure Zygisk as described in [Install dependencies](#install-dependencies).

**Q: Do I need to install Fontloader separately?**

A: No. This module already includes font preloading.

**Q: I selected a Latin font, why didn't its Chinese part take effect?**

A: This is intentional. If a Latin font contains Han glyphs, they would override the Chinese font you selected (Latin fonts come before Chinese in the system configuration), so applying automatically trims its CJK part and keeps only Latin characters.

**Q: I used a Latin font that includes Chinese; I'm worried it will lose weight variants.**

A: It won't. Trimming fully preserves the variable font's weight axis, so weight override is unaffected.

## Credits

- Font mapping and configuration files reference the ColorOS 16 system font system
- Supplementary fonts and the `fonts.xml` fallback structure reference [MakeFontsGreatAgain](https://github.com/Numbersf/MakeFontsGreatAgain)
- WebUI is built with [Material Web](https://github.com/material-components/material-web) (Material Design 3) and [kernelsu](https://www.npmjs.com/package/kernelsu)

## License

[GNU General Public License v3.0](./LICENSE)

The built-in Zygisk font preloading part (`native/`) references the implementation approach of [FontLoader](https://github.com/JingMatrix/FontLoader). Its upstream Zygisk Next is released under GPL-3.0, so this project as a whole is licensed under GPL-3.0.
`native/src/zygisk.hpp` is [topjohnwu](https://github.com/topjohnwu/zygisk-module-sample)'s permissively licensed (MIT-style) header and can be inlined freely.

For development-related content (building, packaging, technical details), see [DEVELOPMENT.md](./DEVELOPMENT.md).

[^1]: See: [What is a metamodule](https://kernelsu.org/guide/metamodule.html)

[^2]: For example, the Latin edition of some Chinese fonts, or Latin fonts that include CJK glyphs

[^3]: The reason is that Latin fonts come before Chinese in the system font configuration; without trimming, their built-in Han glyphs would override your selected Chinese font. The same trimming is applied when the Latin slot is unset and falls back to the Chinese font, so that the `sans-serif` primary family doesn't steal Japanese/Korean glyphs. Trimming only affects Latin fonts; Chinese fonts are left untouched, and variable font features are fully preserved (the weight axis is unaffected).

[release-badge]: https://img.shields.io/github/v/tag/YuleBest/FontMM?label=Release
[release-url]: https://github.com/YuleBest/FontMM/releases/latest
[downloads-badge]: https://img.shields.io/github/downloads/YuleBest/FontMM/total?label=Downloads
[downloads-url]: https://github.com/YuleBest/FontMM/releases
[stars-badge]: https://img.shields.io/github/stars/YuleBest/FontMM?label=Stars
[stars-url]: https://github.com/YuleBest/FontMM/stargazers
[license-badge]: https://img.shields.io/github/license/YuleBest/FontMM?label=License
[license-url]: LICENSE
[deepwiki-badge]: docs/assets/deepwiki-badge.svg
[deepwiki-url]: https://deepwiki.com/YuleBest/FontMM
