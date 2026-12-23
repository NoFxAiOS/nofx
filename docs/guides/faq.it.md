# Domande frequenti (FAQ)

Risposte rapide alle domande più comuni. Per la risoluzione dettagliata dei problemi, consulta la [Guida al troubleshooting](TROUBLESHOOTING.md).

---

## Domande generali

### Che cos'è NOFX?
NOFX è un bot di trading su criptovalute basato su AI, che usa grandi modelli linguistici (LLM) per prendere decisioni di trading sui mercati dei futures.

### Quali exchange sono supportati?
- ✅ Binance Futures
- ✅ Hyperliquid
- 🚧 Altri exchange in arrivo

### NOFX è profittevole?
Il trading con AI è **sperimentale** e **non garantito** profittevole. Inizia sempre con importi piccoli e non investire mai più di quanto puoi permetterti di perdere.

### Posso eseguire più trader contemporaneamente?
Sì! NOFX supporta l'esecuzione di più trader con configurazioni, modelli AI e strategie di trading diverse.

---

## Installazione e configurazione

### Quali sono i requisiti di sistema?
- **OS:** Linux, macOS o Windows (consigliato Docker)
- **RAM:** minimo 2GB, consigliati 4GB
- **Disco:** 1GB per l'applicazione + i log
- **Rete:** connessione internet stabile

### Serve esperienza di programmazione?
No! NOFX ha un'interfaccia web per tutta la configurazione. Tuttavia, una conoscenza di base della riga di comando aiuta nell'installazione e nel troubleshooting.

### Come ottengo le chiavi API?
1. **Binance:** Account → API Management → Create API → Enable Futures
2. **Hyperliquid:** Visita la [Hyperliquid App](https://app.hyperliquid.xyz/) → API Settings

### Dovrei usare un sottoconto?
**Consigliato:** sì, usa un sottoconto dedicato esclusivamente a NOFX per una migliore isolazione del rischio. Tieni presente però che alcuni sottoconti hanno restrizioni (es. leva massima 5x su Binance).

---

## Domande sul trading

### Perché il mio trader non fa alcun trade?
Motivi comuni:
- L'AI ha deciso di "aspettare" a causa delle condizioni di mercato
- Saldo o margine insufficiente
- Limiti di posizione raggiunti (predefinito: massimo 3 posizioni)
- Vedi la diagnostica dettagliata nella [Guida al troubleshooting](TROUBLESHOOTING.md#-ai-always-says-wait--hold)

### Con che frequenza l'AI prende decisioni?
Configurabile! Il valore predefinito è ogni **3-5 minuti**. Troppo frequente = overtrading, troppo lento = opportunità perse.

### Posso personalizzare la strategia di trading?
Sì! Puoi:
- Regolare le impostazioni di leva
- Modificare il pool di selezione delle monete
- Cambiare gli intervalli di decisione
- Personalizzare i prompt di sistema (avanzato)

### Qual è il numero massimo di posizioni simultanee?
Predefinito: **3 posizioni**. È un limite soft definito nel prompt dell'AI, non hardcodato. Vedi `decision/engine.go:266`.

---

## Problemi tecnici

### Errore Position Mode su Binance (code=-4061)

**Errore:** `Order's position side does not match user's setting`

**Soluzione:** passa alla **Hedge Mode** (posizioni long e short simultanee)
1. Accedi a [Binance Futures](https://www.binance.com/en/futures/BTCUSDT)
2. Clicca **⚙️ Preferences** (in alto a destra)
3. Seleziona **Position Mode** → **Hedge Mode**
4. ⚠️ Chiudi prima tutte le posizioni

**Perché:** NOFX usa `PositionSide(LONG/SHORT)`, che richiede la Hedge Mode.

Vedi la [Issue #202](https://github.com/NoFxAiOS/nofx/issues/202) e la [Guida al troubleshooting](TROUBLESHOOTING.md#-only-opening-short-positions-issue-202).

---

### Il backend non si avvia / Porta già in uso

**Soluzione:**
```bash
# Verifica cosa usa la porta 8080
lsof -i :8080

# Cambia porta nel file .env
NOFX_BACKEND_PORT=8081
```

---

### Il frontend mostra "Loading..." all'infinito

**Controllo rapido:**
```bash
# Il backend è in esecuzione?
curl http://localhost:8080/api/health

# Dovrebbe restituire: {"status":"ok"}
```

In caso contrario, consulta la [Guida al troubleshooting](TROUBLESHOOTING.md#-frontend-cant-connect-to-backend).

---

### Errore "database locked"

**Soluzione:**
```bash
# Ferma tutti i processi NOFX
docker compose down
# OPPURE
pkill nofx

# Riavvia
docker compose up -d
```

---

## Domande su AI e modelli

### Quali modelli AI sono supportati?
- **DeepSeek** (consigliato per il rapporto costo/prestazioni)
- **Qwen** (Alibaba Cloud Tongyi Qianwen)
- **API personalizzate compatibili OpenAI** (utilizzabili per OpenAI, Claude tramite proxy o altri provider)

### Quanto costano le chiamate API?
Dipende dal tuo modello e dalla frequenza delle decisioni:
- **DeepSeek:** ~$0,10-0,50 al giorno (1 trader, intervalli di 5 min)
- **Qwen:** ~$0,20-0,80 al giorno
- **API personalizzata** (es. OpenAI GPT-4): ~$2-5 al giorno

*Stime basate su un utilizzo tipico. I costi reali variano in base al provider e all'utilizzo.*

### Posso usare più modelli AI?
Sì! Ogni trader può usare un modello AI diverso. Puoi anche fare test A/B con modelli diversi.

### L'AI impara dai propri errori?
Sì, in una certa misura. NOFX fornisce un feedback sulle prestazioni storiche in ogni prompt di decisione, permettendo all'AI di adattare la propria strategia.

---

## Dati e privacy

### Dove sono archiviati i miei dati?
Tutti i dati sono archiviati **localmente** in PostgreSQL (volume Docker `postgres_data`), oltre a:
- `decision_logs/` - registri delle decisioni dell'AI

### La mia chiave API è al sicuro?
Le chiavi API sono archiviate nei database locali. Non condividere mai i tuoi database o i file `.env`. Consigliamo di usare chiavi API con restrizioni di tipo whitelist sugli IP.

### Posso esportare la mia cronologia di trading?
Sì! Usa `pg_dump` o `psql` per esportare i dati:
```bash
docker compose exec postgres \
  psql -U nofx -d nofx -c "SELECT * FROM trades;"
```

---

## Troubleshooting

### Dove trovo un troubleshooting dettagliato?
Consulta la [Guida completa al troubleshooting](TROUBLESHOOTING.md) per:
- Diagnostica passo dopo passo
- Metodi di raccolta dei log
- Soluzioni agli errori comuni
- Procedure di reset di emergenza

### Come segnalo un bug?
1. Consulta prima la [Guida al troubleshooting](TROUBLESHOOTING.md)
2. Cerca tra le [issue esistenti](https://github.com/NoFxAiOS/nofx/issues)
3. Se non la trovi, usa il nostro [template per le segnalazioni di bug](../../.github/ISSUE_TEMPLATE/bug_report.md)

### Dove posso ricevere aiuto?
- [GitHub Discussions](https://github.com/NoFxAiOS/nofx/discussions)
- [Community Telegram](https://t.me/nofx_dev_community)
- [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

## Contribuire

### Posso contribuire a NOFX?
Sì! Accettiamo volentieri contributi:
- Correzioni di bug e nuove funzionalità
- Miglioramenti della documentazione
- Traduzioni
- Vedi la [Guida ai contributi](../CONTRIBUTING.md)

### Come propongo nuove funzionalità?
Apri una [richiesta di funzionalità](https://github.com/NoFxAiOS/nofx/issues/new/choose) con la tua idea!

---

**Ultimo aggiornamento:** 2025-11-02
