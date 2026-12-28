# 🚀 Primi passi con NOFX

**Lingua:** [English](README.md) | [中文](README.zh-CN.md) | [Română](README.ro.md) | [Italiano](README.it.md)

Questa sezione contiene tutta la documentazione necessaria per mettere in funzione NOFX.

## 📋 Opzioni di distribuzione

Scegli il metodo più adatto alle tue esigenze:

### 🐳 Distribuzione con Docker (consigliata)

**Ideale per:** principianti, configurazione rapida, distribuzioni in produzione

- **English:** [docker-deploy.en.md](docker-deploy.en.md)
- **中文:** [docker-deploy.zh-CN.md](docker-deploy.zh-CN.md)

**Vantaggi:**
- ✅ Configurazione con un solo comando
- ✅ Tutte le dipendenze incluse
- ✅ Aggiornamento e gestione facili
- ✅ Ambiente isolato

**Avvio rapido:**
```bash
cp config.json.example config.json
./scripts/start.sh start --build
```

---

## 🤖 Configurazione AI

### Provider AI personalizzati

- **English:** [custom-api.en.md](custom-api.en.md)
- **中文:** [custom-api.md](custom-api.md)

Usa modelli AI personalizzati o API di terze parti compatibili OpenAI:
- Endpoint DeepSeek personalizzati
- Modelli self-hosted
- Altri provider di LLM

---

## 🔑 Requisiti preliminari

Prima di iniziare, assicurati di avere:

### Per il metodo Docker:
- ✅ Docker 20.10+
- ✅ Docker Compose V2

### Per il metodo manuale:
- ✅ Go 1.21+
- ✅ Node.js 18+
- ✅ Libreria TA-Lib

---

## 📚 Prossimi passi

Dopo la distribuzione:

1. **Configura i modelli AI** → Interfaccia web su http://localhost:3000
2. **Configura l'exchange** → Aggiungi le credenziali Binance/Hyperliquid
3. **Crea i trader** → Combina modelli AI ed exchange
4. **Inizia a fare trading** → Monitora le prestazioni nella dashboard

### 🔐 Opzionale: attiva la modalità Admin (utente singolo)

Per un uso single-tenant/self-hosted, puoi attivare l'accesso strict solo per l'amministratore:

1) In `config.json` imposta i 2 campi seguenti:
```jsonc
{
	"admin_mode": true,
  ...
  "jwt_secret": "YOUR_JWT_SCR"
}
```
2) Imposta le variabili d'ambiente (Docker compose è già configurato):
- `NOFX_ADMIN_PASSWORD` — password dell'amministratore (in chiaro; viene hashata all'avvio)

3) Accedi su `/login` con la password dell'amministratore. Tutti gli endpoint non essenziali sono bloccati per gli utenti non autenticati finché la modalità admin è attiva.

---

## ⚠️ Note importanti

**Prima di fare trading:**
- ⚠️ Prova prima su testnet
- ⚠️ Inizia con importi piccoli
- ⚠️ Comprendi i rischi
- ⚠️ Leggi la [Politica di sicurezza](../../SECURITY.md)

**Chiavi API:**
- 🔑 Non committare mai chiavi API in git
- 🔑 Usa variabili d'ambiente
- 🔑 Limita l'accesso per IP
- 🔑 Attiva la 2FA sugli exchange

---

## 🆘 Risoluzione dei problemi

**Problemi comuni:**

1. **La build Docker fallisce** → Verifica la versione di Docker, aggiorna alla 20.10+
2. **TA-Lib non trovata** → `brew install ta-lib` (macOS) o `apt-get install libta-lib0-dev` (Ubuntu)
3. **Porta 8080 occupata** → Cambia `API_PORT` nel file .env
4. **Il frontend non si connette** → Verifica che il backend sia in esecuzione sulla porta 8080

**Serve altro aiuto?**
- 📖 [FAQ (Italiano)](../guides/faq.it.md)
- 📖 [FAQ (English)](../guides/faq.en.md)
- 💬 [Community Telegram](https://t.me/nofx_dev_community)
- 🐛 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

[← Torna alla home della documentazione](../README.md)
