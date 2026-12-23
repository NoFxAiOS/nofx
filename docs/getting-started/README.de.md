# 🚀 Erste Schritte mit NOFX

**Sprache:** [English](README.md) | [中文](README.zh-CN.md) | [Deutsch](README.de.md)

Dieser Abschnitt enthält alle Dokumentationen, die du benötigst, um NOFX zum Laufen zu bringen.

## 📋 Bereitstellungsoptionen

Wähle die Methode, die am besten zu deinen Anforderungen passt:

### 🐳 Docker-Bereitstellung (Empfohlen)

**Am besten geeignet für:** Anfänger, schnelle Einrichtung, Produktionsbereitstellungen

- **English:** [docker-deploy.en.md](docker-deploy.en.md)
- **中文:** [docker-deploy.zh-CN.md](docker-deploy.zh-CN.md)

**Vorteile:**
- ✅ Einrichtung mit einem Befehl
- ✅ Alle Abhängigkeiten enthalten
- ✅ Einfach zu aktualisieren und zu verwalten
- ✅ Isolierte Umgebung

**Schnellstart:**
```bash
cp config.json.example config.json
./scripts/start.sh start --build
```

---

## 🤖 KI-Konfiguration

### Benutzerdefinierte KI-Anbieter

- **English:** [custom-api.en.md](custom-api.en.md)
- **中文:** [custom-api.md](custom-api.md)

Verwende benutzerdefinierte KI-Modelle oder OpenAI-kompatible APIs von Drittanbietern:
- Benutzerdefinierte DeepSeek-Endpunkte
- Selbst gehostete Modelle
- Andere LLM-Anbieter

---

## 🔑 Voraussetzungen

Stelle vor dem Start sicher, dass du Folgendes hast:

### Für die Docker-Methode:
- ✅ Docker 20.10+
- ✅ Docker Compose V2

### Für die manuelle Methode:
- ✅ Go 1.21+
- ✅ Node.js 18+
- ✅ TA-Lib-Bibliothek

---

## 📚 Nächste Schritte

Nach der Bereitstellung:

1. **KI-Modelle konfigurieren** → Web-Schnittstelle unter http://localhost:3000
2. **Exchange einrichten** → Binance/Hyperliquid-Zugangsdaten hinzufügen
3. **Trader erstellen** → KI-Modelle mit Exchanges kombinieren
4. **Mit dem Handel beginnen** → Leistung im Dashboard überwachen

### 🔐 Optional: Admin-Modus aktivieren (Einzelbenutzer)

Für die Nutzung auf einem einzelnen Knoten/Selbsthosting kannst du den strengen Administrator-Zugriff aktivieren:

1) Setze in `config.json` die folgenden 2 Felder:
```jsonc
{
	"admin_mode": true,
  ...
	"jwt_secret": "DEIN_JWT_GEHEIMNIS"
}
```
2) Setze Umgebungsvariablen (Docker Compose ist bereits vorkonfiguriert):
- `NOFX_ADMIN_PASSWORD` — Administrator-Passwort (im Klartext; wird beim Start gehasht)

3) Melde dich unter `/login` mit dem Administrator-Passwort an. Alle nicht essenziellen Endpunkte sind für nicht authentifizierte Benutzer gesperrt, während der Admin-Modus aktiv ist.

---

## ⚠️ Wichtige Hinweise

**Vor dem Handel:**
- ⚠️ Zuerst im Testnet testen
- ⚠️ Mit kleinen Beträgen beginnen
- ⚠️ Die Risiken verstehen
- ⚠️ [Sicherheitsrichtlinie](../../SECURITY.md) lesen

**API-Schlüssel:**
- 🔑 Niemals API-Schlüssel zu Git committen
- 🔑 Umgebungsvariablen verwenden
- 🔑 IP-Zugriff einschränken
- 🔑 2FA auf Exchanges aktivieren

---

## 🆘 Fehlerbehebung

**Häufige Probleme:**

1. **Docker-Build schlägt fehl** → Docker-Version überprüfen, auf 20.10+ aktualisieren
2. **TA-Lib nicht gefunden** → `brew install ta-lib` (macOS) oder `apt-get install libta-lib0-dev` (Ubuntu)
3. **Port 8080 belegt** → `API_PORT` in der `.env`-Datei ändern
4. **Frontend verbindet sich nicht** → Überprüfen, ob das Backend auf Port 8080 läuft

**Weitere Hilfe benötigt?**
- 📖 [FAQ](../guides/faq.de.md)
- 💬 [Telegram-Community](https://t.me/nofx_dev_community)
- 🐛 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

[← Zurück zur Dokumentations-Startseite](../README.md)
