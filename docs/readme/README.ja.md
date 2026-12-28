[한국어](../../README.md) | [English](README.en.md) | **日本語** | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [Español](README.es.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Italiano](README.it.md) | [Português (Brasil)](README.pt.md) | [Русский](README.ru.md) | [Українська](README.uk.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [Bahasa Indonesia](README.id.md) | [ไทย](README.th.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [tlhIngan Hol](README.tlh.md)

# NoScreenSaver

**仕事中はアヒルが画面を守り、退勤後はシステム設定におまかせ。**

勤務時間中だけ、モニターが消えたりスクリーンセーバーが始まったりするのを止める小さなトレイアプリです。それ以外の時間は何も変更しません。勤務時間は曜日ごとに設定できます。

![アヒルの勤務表](../settings-en.png)

| | 時間帯 | 動作 |
|:-:|---|---|
| ![](../duck-work.png) | 勤務時間 | 画面をオンのまま維持 |
| ![](../duck-lunch.png) ![](../duck-off.png) | 昼休み、退勤後、休日 | システム設定に従う |

## はじめに

[最新リリース](https://github.com/Junotic/NoScreenSaver/releases/latest)からお使いのOS用のファイルをダウンロードし、展開して実行してください。トレイにアヒルが現れます。クリックして勤務時間を設定します。

コード署名をしていないため、初回起動時に警告が出ることがあります。Windowsでは**詳細情報 > 実行**を選び、macOSでは**システム設定 > プライバシーとセキュリティ**で許可してください。

## 知っておきたいこと

- 勤務時間中は席を離れても画面がついたままです。離席時は自分でロックしてください。WindowsではWin+Lです。
- 退勤後にモニターを消すには、システムで画面を消す時間が設定されている必要があります。
- 画面をロックすると、勤務時間中でも動作を休止します。
- Windowsで会社のポリシーがスクリーンセーバーを管理している場合は、それに従い何もしません。
- マウスやキーボードの入力を偽装せず、インターネットにも接続しません。

## ライセンス

[MIT](../../LICENSE), [THIRD_PARTY_LICENSES.txt](../../THIRD_PARTY_LICENSES.txt)

このページはAIで翻訳しました。修正の提案を歓迎します。
