# 🚀 Erste Schritte mit NOFX

**Sprache:** [English](README.md) | [中文](README.zh-CN.md) | [Deutsch](README.de.md)

Dieser Abschnitt enthält alle Dokumente, die du brauchst, um NOFX zum Laufen zu bringen.

## 📋 Deployment-Optionen

Wähle die Methode, die am besten passt:

### 🐳 Docker-Deployment (empfohlen)

**Am besten für:** Einsteiger, schnelle Einrichtung, Produktions-Deployments

- **English:** [docker-deploy.en.md](docker-deploy.en.md)
- **中文:** [docker-deploy.zh-CN.md](docker-deploy.zh-CN.md)

**Vorteile:**
- ✅ Einrichtung mit einem Befehl
- ✅ Alle Abhängigkeiten inklusive
- ✅ Leicht zu aktualisieren und zu verwalten
- ✅ Isolierte Umgebung

**Schnellstart:**
```bash
cp config.json.example config.json
./scripts/start.sh start --build
```

---

## 🤖 KI-Konfiguration

### Eigene KI-Anbieter

- **English:** [custom-api.en.md](custom-api.en.md)
- **中文:** [custom-api.md](custom-api.md)

Eigene KI-Modelle oder OpenAI-kompatible APIs von Drittanbietern nutzen:
- Eigene DeepSeek-Endpunkte
- Selbst gehostete Modelle
- Andere LLM-Anbieter

---

## 🔑 Voraussetzungen

Stelle vor dem Start sicher, dass du hast:

### Für die Docker-Methode:
- ✅ Docker 20.10+
- ✅ Docker Compose V2

### Für die manuelle Methode:
- ✅ Go 1.21+
- ✅ Node.js 18+
- ✅ TA-Lib-Bibliothek

---

## 📚 Nächste Schritte

Nach dem Deployment:

1. **KI-Modelle konfigurieren** → Web-Interface unter http://localhost:3000
2. **Börse einrichten** → Binance/Hyperliquid-Zugangsdaten hinzufügen
3. **Trader anlegen** → KI-Modelle mit Börsen kombinieren
4. **Trading starten** → Performance im Dashboard beobachten

### 🔐 Optional: Admin-Modus aktivieren (Einzelnutzer)

Für Single-Tenant-/selbst gehostete Nutzung kannst du strikten Admin-only-Zugang aktivieren:

1) In `config.json` die beiden Felder setzen:
```jsonc
{
	"admin_mode": true,
  ...
  "jwt_secret": "YOUR_JWT_SCR"
}
```
2) Umgebungsvariablen setzen (Docker compose ist bereits verkabelt):
- `NOFX_ADMIN_PASSWORD` — Admin-Passwort (Klartext; wird beim Start gehasht)

3) Unter `/login` mit dem Admin-Passwort einloggen. Solange der Admin-Modus aktiv ist, sind alle nicht wesentlichen Endpunkte für nicht authentifizierte Nutzer blockiert.

---

## ⚠️ Wichtige Hinweise

**Vor dem Trading:**
- ⚠️ Zuerst auf Testnet testen
- ⚠️ Mit kleinen Beträgen starten
- ⚠️ Die Risiken verstehen
- ⚠️ [Security Policy](../../SECURITY.md) lesen

**API-Keys:**
- 🔑 API-Keys niemals in git committen
- 🔑 Umgebungsvariablen nutzen
- 🔑 IP-Zugang beschränken
- 🔑 2FA an den Börsen aktivieren

---

## 🆘 Troubleshooting

**Häufige Probleme:**

1. **Docker-Build schlägt fehl** → Docker-Version prüfen, auf 20.10+ aktualisieren
2. **TA-Lib nicht gefunden** → `brew install ta-lib` (macOS) oder `apt-get install libta-lib0-dev` (Ubuntu)
3. **Port 8080 belegt** → `API_PORT` in der .env-Datei ändern
4. **Frontend verbindet nicht** → prüfen, dass das Backend auf Port 8080 läuft

**Mehr Hilfe?**
- 📖 [FAQ](../guides/faq.de.md)
- 💬 [Telegram Community](https://t.me/nofx_dev_community)
- 🐛 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

[← Zurück zur Dokumentations-Startseite](../README.md)