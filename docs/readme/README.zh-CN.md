[한국어](../../README.md) | [English](README.en.md) | [日本語](README.ja.md) | **简体中文** | [繁體中文](README.zh-TW.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Italiano](README.it.md) | [Português (Brasil)](README.pt.md) | [Русский](README.ru.md) | [Українська](README.uk.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [Bahasa Indonesia](README.id.md) | [ไทย](README.th.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [tlhIngan Hol](README.tlh.md)

# NoScreenSaver

**上班时鸭子守护屏幕，下班后交给系统设置。**

一款小巧的托盘程序，只在工作时间阻止显示器关闭和屏幕保护程序启动，其余时间不做任何更改。每天的工作时间可以分别设置。

![鸭子的时间表](../settings-en.png)

| | 时间 | 行为 |
|:-:|---|---|
| ![](../duck-work.png) | 工作时间 | 屏幕保持常亮 |
| ![](../duck-lunch.png) ![](../duck-off.png) | 午休、下班后、休息日 | 遵循系统设置 |

## 开始使用

从[最新版本](https://github.com/Junotic/NoScreenSaver/releases/latest)下载适合您系统的文件，解压并运行。托盘中会出现一只鸭子，点击它即可设置工作时间。

程序没有代码签名，首次运行时可能出现警告。Windows 请选择**更多信息 > 仍要运行**，macOS 请在**系统设置 > 隐私与安全性**中允许。

## 须知

- 工作时间内即使离开座位屏幕也会亮着，离开时请自行锁屏。Windows 请按 Win+L。
- 要让显示器在下班后关闭，需要在系统中设定关闭屏幕的时间。
- 锁定屏幕后，即使在工作时间程序也会暂停。
- 如果 Windows 的屏幕保护程序由公司策略管理，程序会遵守策略，不做任何操作。
- 不会模拟鼠标或键盘输入，也不会连接互联网。

## 许可证

[MIT](../../LICENSE), [THIRD_PARTY_LICENSES.txt](../../THIRD_PARTY_LICENSES.txt)

本页由 AI 翻译，欢迎指正。
