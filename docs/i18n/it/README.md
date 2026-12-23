<p align="center">
  <img src="../../../docs/assets/nofx-banner.svg" alt="nofx — Intelligenza che fa trading. Un sistema di trading open che gestisci tu stesso." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">Inizia</a> ·
  <a href="#documentation">Documentazione</a> ·
  <a href="#community">Community</a>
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
  <strong>Italiano</strong>
</p>

NOFX è un sistema di trading open-source che esegui sulla tua macchina. Usa **Frontier** per lavorare su un trade con l'AI, confrontare gli ingressi su un grafico e approvare tu l'ordine. Usa **Autopilot** per eseguire una strategia in modo continuo. Entrambi usano i modelli configurati e gli account exchange.

Costruito con [Vergex](https://vergex.trade). Accesso ad AI e dati tramite [Claw402](https://claw402.ai).

## Esegui localmente

**Installazione one-line — Linux / macOS**

Installa e avvia Docker con Compose, poi esegui:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Apri **http://127.0.0.1:3000** nel browser desktop.

L'installer genera le chiavi di ambiente mancanti e avvia NOFX usando le immagini Docker pubblicate. Nessun setup Go o Node.js. Continua con [la tua prima sessione](#your-first-session), o vedi [build da sorgente e altre opzioni](#source-builds-and-other-options).

## Frontier

Un grafico, una conversazione e un trade che puoi ispezionare prima di piazzarlo.

1. **Scegli un mercato.** Sfoglia gli strumenti a più volume, cerca i simboli nativi dell'exchange o usa la lista Binance AI500. I mercati legati alle azioni appaiono dove il venue li supporta.
2. **Confronta gli ingressi.** Richiedi piani market, limit, ladder pesato e TWAP. Vedi prezzi di ingresso, stop loss, target, leva, valore della posizione e margine stimato insieme.
3. **Rivedi e fai trading.** Seleziona un piano per concentrare il grafico. Rivedi account corrente e dettagli ordine, poi approva esplicitamente l'esecuzione.
4. **Gestisci la posizione.** Controlla posizioni live e ordini exchange sotto il grafico, con controlli per ingressi manuali e chiusura posizioni.

Frontier supporta **perpetual USDT di Binance, Hyperliquid, OKX e Bitget**. Puoi sfogliare mercati pubblici prima di collegare un account di esecuzione; il trading richiede un account corrispondente. Generare un piano non invia un ordine.

| Ingresso | Come funziona |
| :---- | :----------- |
| **Market** | Entra al prezzo di mercato disponibile dopo l'approvazione; l'ingresso mostrato è una stima. |
| **Limit** | Invia un ingresso a un prezzo scelto. |
| **Ladder** | Dividi la posizione su livelli di prezzo pesati. |
| **TWAP** | Rilascia una sequenza finita di ordini nel tempo, entro i limiti di prezzo approvati. |

Ordini limit e slice programmati possono restare non riempiti. [Dettagli di esecuzione e recupero](../../../docs/features/trade-planning.md).

## Autopilot

Per strategie che vuoi eseguire in continuo, configura un trader con modello, account exchange e strategia. Autopilot legge il mercato, prende decisioni e instrada gli ordini nel runtime exchange di NOFX. La Dashboard mostra posizioni, performance e storico decisioni.

**Frontier richiede approvazione per ogni trade. Autopilot può piazzare trade mentre è in esecuzione.** Avviare o fermare Autopilot è un'azione separata.

| Workspace | Cosa fai lì |
| :-------- | :---------------- |
| **Config** | Collega modelli, finanzia il wallet AI e gestisci gli account di trading. |
| **Frontier** | Esplora mercati, confronta piani di ingresso e piazza ordini rivisti. |
| **Dashboard** | Segui i trader in esecuzione, posizioni e storico decisioni. |
| **Strategy** | Configura selezione mercato, indicatori, sizing e istruzioni di trading. |
| **Leaderboard** | Confronta le performance dei trader pubblicate. |

## La tua prima sessione

1. **Crea il tuo account locale.** Accedi all'istanza che hai appena avviato.
2. **Configura l'AI in Config.** Scegli un modello. Con Claw402, crea o importa un wallet di commissioni AI, salva la sua chiave privata e finanzia l'indirizzo con **USDC su Base**. Questo saldo paga le richieste di modello e dati a pagamento.
3. **Aggiungi un account di trading.** Collega l'exchange che vuoi usare. Controlla il patrimonio dell'account e il saldo disponibile. I fondi di trading restano separati dal wallet commissioni AI.
4. **Apri Frontier.** Seleziona exchange, account e mercato. Genera piani, confrontali sul grafico e rivedi un ordine quando sei pronto.

Per il trading continuo, configura e avvia Autopilot separatamente.

### Aggiornare un'installazione da installer

Dopo aver fermato i trader Autopilot attivi e rivisto eventuali esecuzioni Frontier in corso, esegui questi comandi dalla directory di installazione (default `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

Mantieni `.env` e la directory `data/` in upgrade; contengono configurazione, materiale di cifratura e stato dell'app salvato.

Dopo il riavvio, controlla posizioni e ordini sull'exchange e riconcilia eventuali esecuzioni marcate come needing attention prima di piazzare un altro trade. Fermare un processo non chiude le sue posizioni.

## Build da sorgente e altre opzioni

<details>
<summary>Sviluppatori: build e aggiornamento da sorgente</summary>

Usa questa opzione quando sviluppi NOFX o testi modifiche da sorgente prima che le immagini pubblicate siano aggiornate. Installa Git e Docker con Compose, e avvia Docker:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

Lo script di avvio crea `.env` quando serve e genera le chiavi di cifratura mancanti. Se hai clonato senza submodule, esegui `git submodule update --init web/vendor/charting` prima della build. Gli asset del grafico TradingView seguono la loro licenza; vedi [note di integrazione grafico](../../../docs/features/trade-planning.md#harness-chart-and-plugins).

Per aggiornare un'installazione da sorgente, ferma i trader Autopilot attivi e rivedi l'esecuzione Frontier in corso, poi:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows, Railway e deploy remoti</summary>

**Windows**

Usa Docker Desktop e un ambiente Bash come WSL2, poi esegui l'installer one-line sopra.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**Deploy remoti**

Tutte le configurazioni Compose (sorgente, produzione e stabile)(bindano frontend e API a `127.0.0.1` di default. Per accesso remoto, usa un tunnel SSH (`ssh -N -L 3000:127.0.0.1:3000 user@your-server`, poi apri `http://127.0.0.1:3000`) o un reverse proxy HTTPS autenticato. Per HTTPS con certificati automatici, aggiungi l'overlay `docker-compose.https.yml` (vedi [Accesso remoto, HTTPS e setup first-run](../../../docs/getting-started/https.md)). Creare il primo account (owner) richiede il token di setup stampato nel log del server (`docker compose logs nofx | grep "Setup token"`) o il `NOFX_SETUP_TOKEN` che hai configurato, così un'istanza non può essere rivendicata solo raggiungendola.

Il server Go nativo usa anch'esso `127.0.0.1` di default (`NOFX_API_BIND_ADDRESS`). Docker ascolta esplicitamente sulla sua interfaccia interna così il proxy frontend lo raggiunge; `NOFX_BIND_ADDRESS` controlla indipendentemente le porte publish sull'host.

**Avviso di upgrade:** le porte pubblicate in precedenza possono diventare loopback-only quando i container vengono ricreati con la nuova configurazione Compose. Prepara prima tunnel/proxy HTTPS; non ripristinare HTTP pubblico in chiaro solo per far funzionare il vecchio URL. `NOFX_BIND_ADDRESS` è un override esplicito per deploy di rete protetti. TLS deve coprire il traffico browser-proxy; la cifratura dei campi applicativi (`TRANSPORT_ENCRYPTION`) non protegge password di login o token bearer e non sostituisce HTTPS.

Gli header IP client inoltrati sono ignorati di default. Se usi un reverse proxy, imposta `NOFX_TRUSTED_PROXIES` solo sui suoi IP/CIDR esatti, e lascia che il proxy sovrascriva o aggiunga correttamente l'indirizzo reale del client. Non fidarti mai di `0.0.0.0/0`, `::/0`, o di una rete che contiene client non fidati. Senza questa impostazione, gli utenti dietro il proxy condividono il throttle di login; l'autenticazione funziona ancora. I cambi di password (inclusi reset CLI) invalidano le sessioni esistenti; riaccedi dopo. Le revoca di logout sono salvate nel database e sopravvivono ai riavvii.

Questo upgrade di sicurezza richiede un nuovo login web una volta: i token vecchi senza ID sessione unici sono rifiutati, impedendo che i vecchi record di logout in-memory si perdano e le sessioni rivivano al riavvio. Account, password e record di trading sono preservati.

</details>

<details>
<summary>Sviluppo senza Docker</summary>

Usa la versione Go specificata in [go.mod](../../../go.mod), Node.js 24 come usato dalla build Docker del frontend, e TA-Lib. Inizializza il submodule del grafico prima di avviare il frontend. Configura l'ambiente usando [.env.example](../../../.env.example).

```bash
# Backend
go build -o nofx .
./nofx

# Frontend, in un secondo terminale
cd web
npm ci
npm run dev
```

</details>

## Modelli e dati

Frontier e Autopilot riutilizzano i modelli configurati in NOFX. [Claw402](https://claw402.ai) fornisce accesso a più modelli con utilizzo regolato in USDC su Base; scegli il modello in Config e cambialo nel workspace.

Prezzi e candele dell'exchange vengono dal venue scelto. AI500 e le analytiche holder supportate usano rotte Claw402 a pagamento. La disponibilità dei dati dipende dal mercato e dal provider: un dataset holder di Hyperliquid non sostituisce i dati di Binance, OKX o Bitget. Lo stream di attività mostra letture di dati e progresso di pianificazione.

Commissioni AI, commissioni dati a pagamento e fondi di trading exchange sono separati. Le richieste di modello possono costare anche senza trade piazzato.

## Exchange

Frontier espone attualmente Binance, Hyperliquid, OKX e Bitget. Il runtime NOFX più ampio include anche Bybit, Gate, KuCoin, Aster e Lighter. Prodotti disponibili, tipi di ordine e permessi account dipendono dall'exchange.

I link sotto sono link di registrazione partner che supportano lo sviluppo. Le offerte di fee sono stabilize da ciascun exchange.

| Exchange | Stato | Link partner |
| :---- | :----: | :---- |
| <img src="../../../web/public/exchange-icons/binance.jpg" width="20" height="20" style="vertical-align: middle;"/> **Binance** | ✅ | [Registrati](https://www.binance.com/join?ref=NOFXENG) |
| <img src="../../../web/public/exchange-icons/bybit.png" width="20" height="20" style="vertical-align: middle;"/> **Bybit** | ✅ | [Registrati](https://partner.bybit.com/b/83856) |
| <img src="../../../web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX** | ✅ | [Registrati](https://www.okx.com/join/1865360) |
| <img src="../../../web/public/exchange-icons/hyperliquid.png" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** | ✅ | [Registrati](https://app.hyperliquid.xyz/join/AITRADING) |
| <img src="../../../web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget** | ✅ | [Registrati](https://www.bitget.com/referral/register?from=referral&clacCode=c8a43172) |
| <img src="../../../web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin** | ✅ | [Registrati](https://www.kucoin.com/r/broker/CXEV7XKK) |
| <img src="../../../web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate** | ✅ | [Registrati](https://www.gatenode.xyz/share/VQBGUAxY) |
| <img src="../../../web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster** | ✅ | [Registrati](https://www.asterdex.com/en/referral/fdfc0e) |
| <img src="../../../web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter** | ✅ | [Registrati](https://app.lighter.xyz/?referral=68151432) |

## Come funziona l'esecuzione

Piani e decisioni di strategia usano gli adapter exchange NOFX esistenti. Il modello non riceve chiavi private del wallet o credenziali exchange nel suo prompt.

- **Ordini revisabili.** Frontier mostra account, sizing, ingresso e uscita prima dell'approvazione. Autopilot segue la strategia configurata e i limiti del runtime.
- **Sizing consapevole dell'account.** Frontier usa la leverage selezionata e il margine disponibile corrente, con costi di esecuzione riservati. Quantità, tick size e limiti del venue si applicano ancora.
- **Uscite lato exchange.** Il runtime piazza ordini stop-loss e take-profit supportati man mano che i fill sono osservati. Ingresso e protezione non sono atomici; ispeziona l'exchange se la protezione fallisce.
- **Riconciliazione ordini.** I risultati di invio incerti sono verificati contro l'exchange invece di essere reinviate alla cieca. Le esecuzioni non risolte possono mettere in pausa ulteriori ingressi.
- **Configurazione locale.** Le credenziali exchange sono salvate cifrate dal server NOFX. La tua installazione contiene anche materiale di firma, quindi proteggi i suoi file e backup.

## Architettura

```text
Browser desktop
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Pianificazione Frontier   Autopilot
  Revisione e approvazione  Loop di strategia
       └────────────┬────────────┘
              Esecuzione condivisa
              Adapter exchange
                    │
             I tuoi account di trading

Modelli e dati a pagamento: client provider NOFX · Claw402
Storage: configurazione locale, piani e record di esecuzione
```

<details>
<summary>Tour interfaccia precedente</summary>

Questo video mostra una versione precedente dell'interfaccia. Navigazione e design visivo sono cambiati da allora.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Asset del brand

- [Logo mark — SVG](../../../web/public/icons/nofx-flow.svg)
- [Avatar GitHub — PNG, 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [Avatar GitHub — sorgente SVG](../../../web/public/brand/nofx-avatar.svg)
- [Banner README — SVG](../../../docs/assets/nofx-banner.svg)

## Documentazione

| Guida | Contenuti |
| :---- | :------- |
| [Frontier](../../../docs/features/trade-planning.md) | Pianificazione, esecuzione live, dati e recupero |
| [Getting started](../../../docs/getting-started/README.md) | Deploy e guide API exchange |
| [Architettura](../../../docs/architecture/README.md) | Design di sistema e indice moduli |
| [Modulo strategia](../../../docs/architecture/STRATEGY_MODULE.md) | Selezione coin, prompt AI ed esecuzione |
| [FAQ](../../../docs/guides/faq.en.md) | Domande comuni |
| [Troubleshooting](../../../docs/guides/TROUBLESHOOTING.md) | Diagnosi di problemi comuni |

## Community

[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Dashboard live](https://vergex.trade/explore)

## Contribuire

Codice, documentazione, traduzioni e bug report sono tutti benvenuti — vedi la [Guida al contributo](../../../CONTRIBUTING.md), il [Codice di condotta](../../../CODE_OF_CONDUCT.md) e la [Policy di sicurezza](../../../SECURITY.md).

NOFX traccia i contributi significativi e intende premiare i contributor mentre l'ecosistema cresce. Gli issue prioritari hanno peso maggiore.

| Contributo | Peso |
| :---- | :----: |
| PR Issue pinned | ★★★★★★ |
| Codice (PR mergiati) | ★★★★★ |
| Bug fix | ★★★★ |
| Idee feature | ★★★ |
| Bug report | ★★ |
| Documentazione | ★★ |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributors"/>
</a>

## Sponsor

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

[Diventa sponsor](https://github.com/sponsors/NoFxAiOS)

<br/>

Se NOFX ti è utile, una stella aiuta altri trader a trovarlo.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## Licenza

[AGPL-3.0](../../../LICENSE)

<sub>Il trading automatico comporta rischi sostanziali. Le strategie guidate dall'AI sono sperimentali e possono perdere denaro. Dimensiona le posizioni appropriatamente, capisci ogni venue, e non fare mai trading con fondi che non puoi permetterti di perdere. Disclaimer completo in [disclaimer](../../../DISCLAIMER.md).</sub>