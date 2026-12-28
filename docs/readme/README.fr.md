[한국어](../../README.md) | [English](README.en.md) | [日本語](README.ja.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [Español](README.es.md) | **Français** | [Deutsch](README.de.md) | [Italiano](README.it.md) | [Português (Brasil)](README.pt.md) | [Русский](README.ru.md) | [Українська](README.uk.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [Bahasa Indonesia](README.id.md) | [ไทย](README.th.md) | [हिन्दी](README.hi.md) | [العربية](README.ar.md) | [tlhIngan Hol](README.tlh.md)

# NoScreenSaver

**Au travail, le canard veille sur votre écran. Ensuite, le système reprend la main.**

Une petite application de zone de notification qui empêche le moniteur de s'éteindre et l'économiseur d'écran de démarrer, uniquement pendant vos heures de travail. Le reste du temps, elle ne touche à rien. Les horaires peuvent différer chaque jour de la semaine.

![Planning du canard](../settings-en.png)

| | Moment | Ce qui se passe |
|:-:|---|---|
| ![](../duck-work.png) | Heures de travail | L'écran reste allumé |
| ![](../duck-lunch.png) ![](../duck-off.png) | Déjeuner, après le travail, jours de repos | Les réglages du système s'appliquent |

## Pour commencer

Téléchargez le fichier pour votre système depuis la [dernière version](https://github.com/Junotic/NoScreenSaver/releases/latest), décompressez-le et lancez-le. Un canard apparaît dans la zone de notification. Cliquez dessus pour régler vos horaires.

L'application n'est pas signée, un avertissement peut donc s'afficher au premier lancement. Sous Windows, choisissez **Informations complémentaires > Exécuter quand même**. Sous macOS, autorisez-la dans **Réglages Système > Confidentialité et sécurité**.

## Bon à savoir

- Pendant les heures de travail, l'écran reste allumé même en votre absence : verrouillez-le vous-même. Sous Windows, appuyez sur Win+L.
- Pour que le moniteur s'éteigne après le travail, un délai d'extinction doit être défini dans le système.
- Verrouiller l'écran met l'application en pause, même pendant les heures de travail.
- Si une stratégie d'entreprise gère l'économiseur d'écran sous Windows, l'application la respecte et ne fait rien.
- Elle ne simule jamais la souris ni le clavier et ne se connecte jamais à internet.

## Licence

[MIT](../../LICENSE), [THIRD_PARTY_LICENSES.txt](../../THIRD_PARTY_LICENSES.txt)

Cette page a été traduite par IA. Les corrections sont bienvenues.
