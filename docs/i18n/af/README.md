<p align="center">
  <img src="../../assets/nofx-banner.svg" alt="nofx — Intelligensie wat handel dryf. 'n Ope handelstelsel wat jy self bedryf." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">Begin hier</a> ·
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

NOFX is 'n ope-bron handelstelsel wat jy op jou eie masjien bedryf. Gebruik **Frontier** om 'n handel saam met KI deur te werk, vergelyk instappe op 'n grafiek en keur die order self goed. Gebruik **Autopilot** om 'n strategie deurlopend te laat loop. Albei gebruik jou gekonfigureerde modelle en beursrekeninge.

Gebou met [Vergex](https://vergex.trade). KI- en datatoegang deur [Claw402](https://claw402.ai).

<a id="run-locally"></a>

## Plaaslik bedryf

**Een-reël installasie — Linux / macOS**

Installeer en begin Docker met Compose, en voer dan uit:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Open **http://127.0.0.1:3000** in jou lessenaarblaaier.

Die installasieprogram genereer ontbrekende omgewingsleutels en begin NOFX met gepubliseerde Docker-beelde. Geen Go- of Node.js-opstelling is nodig nie. Gaan voort met [jou eerste sessie](#your-first-session), of sien [bronnbou en ander opsies](#source-builds-and-other-options).

## Frontier

'n Grafiek, 'n gesprek en 'n handel wat jy kan inspekteer voordat jy dit plaas.

1. **Kies 'n beurs.** Blaai deur top-volume-instrumente, soek inheemse beursimbole of gebruik die Binance AI500-lys. Aandeelgekoppelde markte verskyn waar die platform dit ondersteun.
2. **Vergelyk maniere om in te gaan.** Vra mark-, limiet-, geweegde-ladder- en TWAP-planne. Sien instappryse, stopverlies, teikens, hefboom, posisiewaarde en geskatte marge saam.
3. **Hersien en handel.** Kies 'n plan om die grafiek te fokus. Hersien die rekening- en orderbesonderhede, keur dan die uitvoering uitdruklik goed.
4. **Bestuur die posisie.** Gaan lewendige posisies en beursorders onder die grafiek na, met beheer vir handmatige instappe en die toemaak van posisies.

Frontier ondersteun **Binance USDT-perpetuals, Hyperliquid, OKX en Bitget**. Jy kan openbare markte blaai voordat jy 'n uitvoeringsrekening koppel; handel vereis 'n ooreenstemmende rekening. Die generering van 'n plan dien nie 'n order in nie.

| Instap | Hoe dit werk |
| :---- | :----------- |
| **Mark** | Gaan in teen die beskikbare markprys na goedkeuring; die vertoonde instap is 'n skatting. |
| **Limiet** | Dien 'n instap in teen 'n gekose prys in. |
| **Ladder** | Verdeel die posisie oor geweegde prysvlakke. |
| **TWAP** | Stel 'n eindige reeks orders oor tyd vry, binne die goedgekeurde pryslimiete. |

Limietorders en geskeduleerde snye mag oopbly (nie gevul word nie). [Uitvoeringsbesonderhede en herstel](../../features/trade-planning.md).

## Autopilot

Vir strategieë wat jy deurlopend wil laat loop, konfigureer 'n handelaar met 'n model, 'n beursrekening en 'n strategie. Autopilot lees die mark, neem besluite en rig orders deur die NOFX-beursuitvoeringstelsel. Die Dashboard wys posisies, prestasie en besluitgeskiedenis.

**Frontier vereis goedkeuring vir elke handel. Autopilot kan handel plaas terwyl dit loop.** Die begin of stop van Autopilot is 'n aparte aksie.

| Werkruimte | Wat jy daar doen |
| :-------- | :---------------- |
| **Config** | Koppel modelle, finansier die KI-beursie en bestuur handelsrekeninge. |
| **Frontier** | Verken markte, vergelyk instapplanne en plaas hersiene orders. |
| **Dashboard** | Volg jou lopende handelaars, posisies en besluitgeskiedenis. |
| **Strategy** | Konfigureer markseleksie, aanwysers, grootte en handelsinstruksies. |
| **Leaderboard** | Vergelyk gepubliseerde handelaarprestasie. |

<a id="your-first-session"></a>

## Jou eerste sessie

1. **Skep jou plaaslike rekening.** Meld by die instansie aan wat jy sopas begin het.
2. **Stel KI op in Config.** Kies 'n model. Met Claw402 skep of voer 'n KI-fooi-beursie in, stoor die private sleutel en finansier die adres met **USDC op Base**. Hierdie balans betaal vir model- en betaalde-data-versoeke.
3. **Voeg 'n handelsrekening by.** Koppel die beurs wat jy wil gebruik. Gaan die rekeningekwiteit en beskikbare balans daarvan na. Handelsfondse bly geskei van jou KI-fooi-beursie.
4. **Open Frontier.** Kies die beurs, rekening en mark. Genereer planne, vergelyk hulle op die grafiek en hersien 'n order wanneer jy gereed is.

Vir deurlopende handel, konfigureer en begin Autopilot afsonderlik.

### 'n Installasie-gebaseerde installasie opdateer

Na die stop van aktiewe Autopilot-handelaars en die hersiening van enige lopende Frontier-uitvoering, voer hierdie opdragte uit vanaf jou installasiepad (verstek `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

Hou `.env` en die `data/`-gids behoue tydens opgradering; hulle bevat konfigurasie, enkripsiemateriaal en gestoorde programstatus.

Na herbegin, gaan posisies en orders by die beurs na en versoen enige uitvoering wat as "aandag vereis" gemerk is voordat jy 'n verdere handel plaas. Die stop van 'n proses maak die posisies daarvan nie toe nie.

<a id="source-builds-and-other-options"></a>

## Bronbou en ander opsies

<details>
<summary>Ontwikkelaars: bou en werk van die bron op</summary>

Gebruik hierdie opsie wanneer jy NOFX ontwikkel of bronwysigings toets voordat gepubliseerde beelde opgedateer word. Installeer Git en Docker met Compose, en begin Docker:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

Die beginprogram skep `.env` waar nodig en genereer ontbrekende enkripsiesleutels. As jy sonder submodules gekloon het, voer `git submodule update --init web/vendor/charting` uit voor jy bou. TradingView-grafiekbatte is onderworpe aan die toepaslike lisensie; sien [grafiek-integrasienotas](../../features/trade-planning.md#harness-chart-and-plugins).

Om 'n broninstallasie op te dateer, stop aktiewe Autopilot-handelaars en hersien lopende Frontier-uitvoering, en dan:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows, Railway en afgeleide ontplooiings</summary>

**Windows**

Gebruik Docker Desktop en 'n Bash-omgewing soos WSL2, en voer dan die een-reël installasie hierbo uit.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**Afgeleide ontplooiings**

Al die Compose-konfigurasies (bron, produksie en stabiel) bind die frontend en API verstek na `127.0.0.1`. Vir afgeleide toegang gebruik 'n SSH-tonnel (`ssh -N -L 3000:127.0.0.1:3000 user@your-server`, en open dan `http://127.0.0.1:3000`) of 'n geverifieerde HTTPS-omgekeerde proksie. Vir HTTPS met outomatiese sertifikate, voeg die `docker-compose.https.yml`-oorlegsel by (sien [Afgeleide toegang, HTTPS en eerste-uitvoeropstelling](../../getting-started/https.md)). Die skep van die eerste (eienaar-)rekening vereis die opstellingsteken in die bedienerlog gedruk (`docker compose logs nofx | grep "Setup token"`) of die `NOFX_SETUP_TOKEN` wat jy gekonfigureer het, sodat 'n instansie nie net daardeur geclaim kan word nie dat jy dit bereik nie.

Die inheemse Go-bediener gebruik ook verstek `127.0.0.1` (`NOFX_API_BIND_ADDRESS`). Docker luister uitdruklik op sy interne koppelvlak sodat die frontend-proksie dit kan bereik; `NOFX_BIND_ADDRESS` beheer die gas-gepubliseerde poorte onafhanklik.

**Opgraderingskennisgewing:** voorheen gepubliseerde poorte mag slegs-loopback word wanneer houers met die nuwe Compose-konfigurasie hergeskep word. Stel eers jou tonnel/HTTPS-proksie op; stel nie openbare platte-tekhs HTTP weer terug net om die ou URL werkend te maak nie. `NOFX_BIND_ADDRESS` is 'n eksplisiete oorskrywing vir beveiligde netwerkontplooiings. TLS moet browser-tot-proksie-verkeer dek; programveld-enkripsie (`TRANSPORT_ENCRYPTION`) beskerm nie aanmeldwagwoorde of bearer-tokens nie en is nie 'n vervanging vir HTTPS nie.

Deurgevoerde kliënt-IP-opskrifworders word verstek geïgnoreer. As jy 'n omgekeerde proksie gebruik, stel `NOFX_TRUSTED_PROXIES` sels op die presiese IP's/CIDR's in, en laat die proksie die werklike verbinde kliëntadres oorskryf of korrek aanheg. Vertrou nooit `0.0.0.0/0`, `::/0`, of 'n netwerk wat ongevertroue kliënte bevat nie. Sonder hierdie instelling deel gebruikers agter die proksie dieselfde aanmeldbeperking; verifikasie werk nog steeds. Wagwoordveranderings (insluitend CLI-opsettels) maak bestaande sessies ongeldig; meld daarna weer aan. Aanmeld-intrekkings word in die databasis gestoor en oorleef herstarte.

Hierdie sekuriteitsopgradering vereis een vars webaanmelding: ou tokens sonder unieke sessie-ID's word geweier, sodat ou in-geheue-intrekkingsrekord nie verlore raak en sessies tydens herstart herleef nie. Rekeninge, wagwoorde en handelsrekords word behoue.

</details>

<details>
<summary>Ontwikkeling sonder Docker</summary>

Gebruik die Go-weergawe wat in [go.mod](../../../go.mod) gespesifiseer is, Node.js 24 soos deur die frontend Docker-bou gebruik, en TA-Lib. Initialseer die charting-submodule voordat jy die frontend begin. Konfigureer die omgewing met [.env.example](../../../.env.example).

```bash
# Backend
go build -o nofx .
./nofx

# Frontend, in 'n tweede terminaal
cd web
npm ci
npm run dev
```

</details>

## Modelle en data

Frontier en Autopilot hergebruik modelle wat in NOFX gekonfigureer is. [Claw402](https://claw402.ai) verskaf toegang tot verskeie modelle met gebruikskapelle in USDC op Base; kies die model in Config en skakel dit in die werkruimte om.

Beurspryse en kaarsies kom van die gekose platform. AI500 en ondersteunde houers-analise gebruik betaalde Claw402-rutes. Beskikbaarheid van data hang van die mark en verskaffer af: 'n Hyperliquid-houerdataset is nie 'n vervanging vir Binance-, OKX- of Bitget-data nie. Die aktiwiteitsstroom wys datalesings en beplanningsvordering.

KI-fooi-beurels, betaalde-datafoois en beurs-handelsfondse is apart. Modelversoeke kan ladings inhou selfs wanneer geen handel geplaas word nie.

## Beurse

Frontier bied tans Binance, Hyperliquid, OKX en Bitget bloot. Die breër NOFX-uitvoeringstelsel sluit ook Bybit, Gate, KuCoin, Aster en Lighter in. Beskikbare produkte, ordertipes en rekeningmagtogte hang van die beurs af.

Die skakels hieronder is partneraanmeldingskakels wat ontwikkeling ondersteun. Fooiaanbiedings word deur elke beurs vasgestel.

| Beurs                                                                                                                       | Status | Partner-skakel                                                        |
| :------------------------------------------------------------------------------------------------------------------------ | :----: | :------------------------------------------------------------------- |
| <img src="../../../web/public/exchange-icons/binance.jpg" width="20" height="20" style="vertical-align: middle;"/> **Binance**       |   ✅   | [Registreer](https://www.binance.com/join?ref=NOFXENG)               |
| <img src="../../../web/public/exchange-icons/bybit.png" width="20" height="20" style="vertical-align: middle;"/> **Bybit**           |   ✅   | [Registreer](https://partner.bybit.com/b/83856)                      |
| <img src="../../../web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX**               |   ✅   | [Registreer](https://www.okx.com/join/1865360)                       |
| <img src="../../../web/public/exchange-icons/hyperliquid.png" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** |   ✅   | [Registreer](https://app.hyperliquid.xyz/join/AITRADING)             |
| <img src="../../../web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget**         |   ✅   | [Registreer](https://www.bitget.com/referral/register?from=referral&clacCode=c8a43172) |
| <img src="../../../web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin**         |   ✅   | [Registreer](https://www.kucoin.com/r/broker/CXEV7XKK)               |
| <img src="../../../web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate**             |   ✅   | [Registreer](https://www.gatenode.xyz/share/VQBGUAxY)                |
| <img src="../../../web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster**           |   ✅   | [Registreer](https://www.asterdex.com/en/referral/fdfc0e)            |
| <img src="../../../web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter**       |   ✅   | [Registreer](https://app.lighter.xyz/?referral=68151432)             |

## Hoe uitvoering werk

Planne en strategiebesluite gebruik die bestaande NOFX-beursadaptere. Die model ontvang geen private sleutels van beursies of beurs-toegangsbesonderhede in sy prompt nie.

- **Hersiene orders.** Frontier wys rekening-, grootte-, instap- en uitbesonderhede voor goedkeuring. Autopilot volg die gekonfigureerde strategie en uitvoeringsgrense.
- **Rekening-bewuste grootte.** Frontier gebruik die gekose hefboom en die huidige beskikbare marge, met uitvoeringskostes weggesit. Hoeveelheid, tikgrootte en platformgrense is steeds van toepassing.
- **Beurskant-uitgate.** Die uitvoeringstelsel plaas ondersteunde stopverlies- en winsneme-orders soos vulle waargeneem word. Instap en beskerming is nie atomies nie; inspekteer die beurs as die beskerming misluk.
- **Orderversping.** Onsekere indienresultate word teen die beurs nagegaan eerder as blindeling hersindiend. Onopgeloste uitvoerings kan daaropvolgende instappe onderbreek.
- **Plaaslike konfigurasie.** Beurs-toegangsbesonderhede word versleuteld gestoor deur die NOFX-bediener. Jou installasie hou ook ondertekeningsmateriaal, dus beskerm die lêers en rugsteune.

## Argitektuur

```text
Lessenaarblaaier
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Frontier-beplanning       Autopilot
  Hersiening en goedkeuring  Strategie-lus
       └────────────┬────────────┘
              Gedeelde uitvoering
              Beursadaptere
                    │
             Jou handelsrekeninge

Modelle en betaalde data: NOFX-verskaffer kliënte · Claw402
Berging: plaaslike konfigurasie, planne en uitvoeringsrekords
```

<details>
<summary>Vroeër koppelvlakdeurgang</summary>

Hierdie video wys 'n vroeër weergawe van die koppelvlak. Navigasie en visuele ontwerp het sedertdien verander.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Handelsbates

- [Logo-merk — SVG](../../../web/public/icons/nofx-flow.svg)
- [GitHub-avatar — PNG, 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [GitHub-avatar — SVG-bron](../../../web/public/brand/nofx-avatar.svg)
- [README-banier — SVG](../../assets/nofx-banner.svg)

<a id="documentation"></a>

## Dokumentasie

| Gids | Inhoud |
| :---- | :------- |
| [Frontier](../../features/trade-planning.md) | Beplanning, lewendige uitvoering, data en herstel |
| [Aan die slag](../../getting-started/README.md) | Ontplooiing en beurs-API-gidse |
| [Argitektuur](../../architecture/README.md) | Stelselontwerp en module-indeks |
| [Strategie-module](../../architecture/STRATEGY_MODULE.md) | Muntseleksie, KI-prompts en uitvoering |
| [FAQ](../../guides/faq.en.md) | Algemene vrae |
| [Probleemoplossing](../../guides/TROUBLESHOOTING.md) | Diagnose van algemene probleme |

<a id="community"></a>

## Gemeenskap


[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Lewendige dashboard](https://vergex.trade/explore)

## Bydrae

Kode, dokumentasie, vertalings en foutverslae is almal welkom — sien die [Bydrae-gids](../../../CONTRIBUTING.md), [Gedragskode](../../../CODE_OF_CONDUCT.md) en [Sekuriteitsbeleid](../../../SECURITY.md).

NOFX hou tel van betekenisvolle bydraes en is van plan om bydraers te beloon namate die ekosisteem groei. Prioriteitskwessies dra 'n hoër gewig.

| Bydrae                        | Gewig |
| :---------------------------- | :---: |
| PR's vir vasgespykerde kwessies | ★★★★★★ |
| Kode (saamgevoegde PR's)      | ★★★★★  |
| Foutherstellings              |  ★★★★  |
| Kenmerkidees                  |  ★★★   |
| Foutverslae                   |   ★★   |
| Dokumentasie                  |   ★★   |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributors"/>
</a>

## Borge

<a href="https://github.com/pjl914335852-ux"><img src="https://github.com/pjl914335852-ux.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cat9999aaa"><img src="https://github.com/cat9999aaa.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/1733055465"><img src="https://github.com/1733055465.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/kolal2020"><img src="https://github.com/kolal2020.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/CyberFFarm"><img src="https://github.com/CyberFFarm.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/vip3001003"><img src="https://github.com/vip3001003.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/mrtluh"><img src="https://github.com/mrtluh.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cpcp1117-source"><img src="https://github.com/cpcp1117-source.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/match-007"><img src="https://github.com/match-007.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/leiwuhen1715"><img src="https://github.com/leiwuhen1715.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/SHAOXIA1991"><img src="https://github.com/SHAOXIA1991.png" width="50" height="50" style="border-radius:50%"/></a>

[Word 'n borg](https://github.com/sponsors/NoFxAiOS)

<br/>

As NOFX nuttig vir jou is, help 'n ster ander handelaars om dit te vind.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## Lisensie

[AGPL-3.0](../../../LICENSE)

<sub>Outomatiese handel behels aansienlike risiko. KI-aangedrewe strategieë is eksperimenteel en kan geld verloor. Maak posisies gepas groot, verstaan elke handelsplatform, en handel nooit met fondse wat jy jou kan permit te verloor nie. Volledige [disklaimer](../../../DISCLAIMER.md).</sub>