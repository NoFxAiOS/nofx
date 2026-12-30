<p align="center">
  <img src="../../assets/nofx-banner.svg" alt="nofx — Intelligensie wat handel dryf. 'n Ope handelstelsel wat jy self bedryf." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">Begin</a> ·
  <a href="#documentation">Dokumentasie</a> ·
  <a href="#community">Gemeenskap</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="GitHub stars"></a>
  <a href="../../../LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="License: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="Telegram community"></a>
</p>

<p align="center">
  <a href="../../../README.md">English</a> ·
  <a href="../zh-CN/README.md">中文</a> ·
  <a href="../ja/README.md">日本語</a> ·
  <a href="../ko/README.md">한국어</a> ·
  <a href="../ru/README.md">Русский</a> ·
  <a href="../uk/README.md">Українська</a> ·
  <a href="../vi/README.md">Tiếng Việt</a> ·
  <a href="README.md">Afrikaans</a>
</p>

NOFX is 'n ope-bron handelstelsel wat jy op jou eie masjien bedryf. Gebruik **Frontier** om 'n handel saam met KI deur te werk, inskrywings op 'n grafiek te vergelyk en self die order goed te keur. Gebruik **Autopilot** om 'n strategie deurlopend te bedryf. Beide gebruik jou gekonfigureerde modelle en ruilrekeninge.

Gebou met [Vergex](https://vergex.trade). KI en data toegang deur [Claw402](https://claw402.ai).

<a id="run-locally"></a>

## Bedryf plaaslik

**Een-reël installasie — Linux / macOS**

Installeer en begin Docker met Compose, dan loop:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Open **http://127.0.0.1:3000** in jou lessenaar blaaier.

Die installasieprogram genereer ontbrekende omgewingsleutels en begin NOFX met gepubliseerde Docker beelde. Geen Go of Node.js opstelling is nodig nie. Gaan voort met [jou eerste sessie](#your-first-session), of sien [bron bou en ander opsies](#source-builds-and-other-options).

## Frontier

'n Grafiek, 'n gesprek en 'n handel wat jy kan inspekteer voordat jy dit plaas.

1. **Kies 'n mark.** Blaai deur top-volume instrumente, soek natuurlike ruil simbole of gebruik die Binance AI500 lys. Aandeel-gekoppelde markte verskyn waar dit deur die venue ondersteun word.
2. **Vergelyk maniere om in te gaan.** Versoek mark, limiet, geweegde leer en TWAP planne. Sien inskrywing pryse, stop verlies, teikens, hefboomfinansiering, posisie waarde en geskatte marge saam.
3. **Hersien en handel.** Kies 'n plan om die grafiek te fokus. Hersien die huidige rekening en order besonderhede, keur dan uitvoering uitdruklik goed.
4. **Bestuur die posisie.** Gaan lewendige posisies en ruil orders onder die grafiek na, met kontroles vir handmatige inskrywings en die sluiting van posisies.

Frontier ondersteun **Binance USDT perpetuals, Hyperliquid, OKX en Bitget**. Jy kan publieke markte blaai voordat jy 'n uitvoeringsrekening koppel; handel vereis 'n bypassende rekening. Die generering van 'n plan dien nie 'n order in nie.

| Inskrywing | Hoe dit werk |
| :---- | :----------- |
| **Mark** | Gaan in teen die beskikbare markprys na goedkeuring; die vertoonde inskrywing is 'n skatting. |
| **Limiet** | Dien 'n inskrywing in teen 'n gekose prys. |
| **Leer** | Verdeel die posisie oor geweegde prysvlakke. |
| **TWAP** | Stel 'n eindige reeks orders oor tyd vry, binne die goedgekeurde pryslimiete. |

Limiet orders en geskeduleerde snye mag ongeopgevul bly. [Uitvoering besonderhede en herstel](../../docs/features/trade-planning.md).

## Autopilot

Vir strategieë wat jy deurlopend wil bedryf, konfigureer 'n handelaar met 'n model, ruil rekening en strategie. Autopilot lees die mark, neem besluite en roete orders deur die NOFX ruil uitvoeringstelsel. Die Dashboard wys posisies, prestasie en besluit geskiedenis.

**Frontier vereis goedkeuring vir elke handel. Autopilot kan handel plaas terwyl dit loop.** Die begin of stop van Autopilot is 'n aparte aksie.

| Werkruimte | Wat jy daar doen |
| :-------- | :---------------- |
| **Config** | Koppel modelle, finansier die KI beursie en bestuur handelsrekeninge. |
| **Frontier** | Verken markte, vergelyk inskrywing planne en plaas hersiene orders. |
| **Dashboard** | Volg jou lopende handelaars, posisies en besluit geskiedenis. |
| **Strategy** | Konfigureer mark seleksie, aanwysers, grootte en handel instruksies. |
| **Leaderboard** | Vergelyk gepubliseerde handelaar prestasie. |

## Jou eerste sessie

1. **Skep jou plaaslike rekening.** Teken in op die instansie wat jy sopas begin het.
2. **Stel KI op in Config.** Kies 'n model. Met Claw402, skep of voer 'n KI fooi beursie in, stoor sy private sleutel en finansier sy adres met **USDC op Base**. Hierdie balans betaal vir model en betaalde-data versoeke.
3. **Voeg 'n handelsrekening by.** Koppel die ruil wat jy wil gebruik. Gaan sy rekening ekwiteit en beskikbare balans na. Handelsfondse bly geskei van jou KI fooi beursie.
4. **Open Frontier.** Kies die ruil, rekening en mark. Genereer planne, vergelyk hulle op die grafiek en hersien 'n order wanneer jy gereed is.

Vir deurlopende handel, konfigureer en begin Autopilot afsonderlik.

### Opdatering van 'n installasie-gebaseerde installasie

Na die stop van aktiewe Autopilot handelaars en die hersiening van enige lopende Frontier uitvoering, loop hierdie opdragte vanaf jou installasie gids (standaard `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

Hou `.env` en die `data/` gids wanneer jy opgradeer; hulle bevat konfigurasie, enkripsie materiaal en gestoorde toepassing staat.

Na herbegin, gaan posisie en order geskiedenis na om te bevestig dat die stelsel korrek herstel het.

<a id="source-builds-and-other-options"></a>

## Bron bou en ander opsies

<details>
<summary>Volledige instruksies vir bron bou, handmatige Docker en Railway</summary>

### Bron bou

Vereis Go 1.23+ en Node.js 20+.

```bash
# Kloon die bewaarplek
git clone https://github.com/NoFxAiOS/nofx.git
cd nofx

# Bou die agterkant
go build -o nofx

# Bou die voorkant
cd web
npm install
npm run build
cd ..

# Begin die bediener
./nofx
```

### Handmatige Docker bou

```bash
docker build -f docker/Dockerfile.backend -t nofx-backend .
docker build -f docker/Dockerfile.frontend -t nofx-frontend .
docker compose up -d
```

### Railway ontplooiing

[![Deploy on Railway](https://railway.app/button.svg)](https://railway.app/template/NOFX)

</details>

## Konfigurasie

NOFX lees omgewingsveranderlikes vanaf `.env`. Die installasieprogram genereer 'n lêer met veilige standaardwaardes.

<details>
<summary>Sleutel omgewingsveranderlikes</summary>

| Veranderlike | Beskrywing |
| :----------- | :--------- |
| `EXCHANGE` | Ruil naam: `binance`, `hyperliquid`, `okx`, `bitget` |
| `API_KEY` | Ruil API sleutel |
| `API_SECRET` | Ruil API geheim |
| `AI_PROVIDER` | KI verskaffer: `claw402`, `openai`, `anthropic` |
| `AI_API_KEY` | KI API sleutel (vir nie-Claw402 verskaffers) |
| `AI_MODEL` | KI model naam (bv. `gpt-4`, `claude-3-opus`) |
| `ENCRYPTION_KEY` | 32-karakter enkripsie sleutel vir plaaslike berging |

</details>

Vir volledige konfigurasie besonderhede, sien die [Deployment Guide](../../docs/getting-started/README.md).

## Frontier besonderhede

Frontier kombineer KI gesprek, grafiek analise en order uitvoering in een werkruimte.

### Beplanning en uitvoering

- **Plan generering.** Versoek mark, limiet, geweegde leer en TWAP planne. Elke plan toon inskrywing prys, stop verlies, teikens, hefboomfinansiering, posisie waarde en geskatte marge.
- **Grafiek vergelyking.** Kies 'n plan om die grafiek te fokus. Vergelyk inskrywing punte visueel voordat jy goedkeur.
- **Order goedkeuring.** Frontier dien nie orders outomaties in nie. Jy keur elke uitvoering uitdruklik goed.
- **Lewendige bestuur.** Gaan oop posisies en hangende orders na. Pas stop verlies en teikens aan, of sluit posisies handmatig.

### Uitvoering waarborge

- **Hersiening voor uitvoering.** Geen order word ingedien sonder jou uitdruklike goedkeuring nie.
- **Rekening-bewuste grootte.** Frontier gebruik die geselekteerde hefboomfinansiering en huidige beskikbare marge, met uitvoeringskoste gereserveer. Hoeveelheid, tik grootte en venue limiete is steeds van toepassing.
- **Ruil-kant uitgang.** Die uitvoeringstelsel plaas ondersteunde stop-verlies en neem-wins orders soos vulle waargeneem word. Inskrywing en beskerming is nie atomies nie; inspekteer die ruil as beskerming misluk.
- **Order versoenning.** Onsekere indiening resultate word teen die ruil nagegaan eerder as blindelings heringediend. Onopgeloste uitvoerings kan verdere inskrywings onderbreek.
- **Plaaslike konfigurasie.** Ruil geloofsbriewe word geënkodeer gestoor deur die NOFX bediener. Jou installasie hou ook ondertekeningsmateriaal, so beskerm sy lêers en rugsteun.

## Argitektuur

```text
Lessenaar blaaier
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Frontier beplanning         Autopilot
  Hersiening en goedkeuring   Strategie lus
       └────────────┬────────────┘
              Gedeelde uitvoering
              Ruil adapters
                    │
             Jou handelsrekeninge

Modelle en betaalde data: NOFX verskaffer kliënte · Claw402
Berging: plaaslike konfigurasie, planne en uitvoering rekords
```

<details>
<summary>Vroeëre koppelvlak deurloop</summary>

Hierdie video wys 'n vroeëre weergawe van die koppelvlak. Navigasie en visuele ontwerp het sedertdien verander.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Handelsbates

- [Logo merk — SVG](../../web/public/icons/nofx-flow.svg)
- [GitHub avatar — PNG, 512 × 512](../../web/public/brand/nofx-avatar-512.png)
- [GitHub avatar — SVG bron](../../web/public/brand/nofx-avatar.svg)
- [README banier — SVG](../../docs/assets/nofx-banner.svg)

## Dokumentasie

| Gids | Inhoud |
| :---- | :------- |
| [Frontier](../../docs/features/trade-planning.md) | Beplanning, lewendige uitvoering, data en herstel |
| [Begin](../../docs/getting-started/README.md) | Ontplooiing en ruil API gidse |
| [Argitektuur](../../docs/architecture/README.md) | Stelsel ontwerp en module indeks |
| [Strategie module](../../docs/architecture/STRATEGY_MODULE.md) | Munt seleksie, KI prompts en uitvoering |
| [FAQ](../../docs/guides/faq.en.md) | Algemene vrae |
| [Probleemoplossing](../../docs/guides/TROUBLESHOOTING.md) | Diagnose van algemene probleme |

## Gemeenskap


[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Lewendige dashboard](https://vergex.trade/explore)

## Bydrae

Kode, dokumentasie, vertalings en fout verslae is alles welkom — sien die [Bydrae Gids](../../../CONTRIBUTING.md), [Gedragskode](../../../CODE_OF_CONDUCT.md), en [Sekuriteit Beleid](../../../SECURITY.md).

NOFX volg betekenisvolle bydraes en beoog om bydraers te beloon soos die ekosisteem groei. Prioriteit kwessies dra hoër gewig.

| Bydrae      | Gewig |
| :---------------- | :----: |
| Vasgemaakte Kwessie PRs  | ★★★★★★ |
| Kode (Saamgevoegde PRs) | ★★★★★  |
| Fout Herstelle         |  ★★★★  |
| Kenmerk Idees     |  ★★★   |
| Fout Verslae       |   ★★   |
| Dokumentasie     |   ★★   |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributors"/>
</a>

## Borge

<a href="https://github.com/pjl914335852-ux"><img src="https://github.com/pjl914335852-ux.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cat9999aaa"><img src="https://github.com/cat9999aaa.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/1733055465"><img src="https://github.com/1733055465.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/kolal2020"><img src="https://github.com/kolal2020.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/CyberFFarm"><img src="https://github.com/CyberFFarm.png" width="50" height="5