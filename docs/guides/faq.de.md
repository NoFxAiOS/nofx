# Häufig gestellte Fragen (FAQ)

Kurze Antworten auf gängige Fragen. Für ausführliche Fehlerbehebung siehe [Troubleshooting Guide](TROUBLESHOOTING.md).

---

## Allgemeine Fragen

### Was ist NOFX?
NOFX ist ein KI-gesteuerter Krypto-Trading-Bot, der große Sprachmodelle (LLMs) nutzt, um Handelsentscheidungen auf Future-Märkten zu treffen.

### Welche Börsen werden unterstützt?
- ✅ Binance Futures
- ✅ Hyperliquid
- 🚧 Weitere Börsen folgen

### Ist NOFX profitabel?
KI-Trading ist **experimentell** und **nicht garantiert** profitabel. Starte immer mit kleinen Beträgen und investiere nie mehr, als du verlieren kannst.

### Kann ich mehrere Trader gleichzeitig laufen lassen?
Ja! NOFX unterstützt mehrere Trader mit unterschiedlichen Konfigurationen, KI-Modellen und Handelsstrategien.

---

## Einrichtung & Konfiguration

### Was sind die Systemanforderungen?
- **OS**: Linux, macOS oder Windows (Docker empfohlen)
- **RAM**: mindestens 2 GB, empfohlen 4 GB
- **Disk**: 1 GB für App + Logs
- **Netz**: stabile Internetverbindung

### Brauche ich Coding-Erfahrung?
Nein! NOFX hat eine Web-UI für alle Konfiguration. Grundwissen der Kommandozeile hilft aber bei Einrichtung und Fehlerbehebung.

### Wie bekomme ich API-Keys?
1. **Binance**: Konto → API Management → API erstellen → Futures aktivieren
2. **Hyperliquid**: [Hyperliquid App](https://app.hyperliquid.xyz/) öffnen → API Settings

### Sollte ich ein Subkonto nutzen?
**Empfohlen**: ja, ein NOFX-dediziertes Subkonto für bessere Risikoisolation. Beachte aber, dass einige Subkonten Beschränkungen haben (z. B. max. 5x Hebel auf Binance).

---

## Handelsfragen

### Warum macht mein Trader keine Trades?
Häufige Gründe:
- Die KI hat sich wegen der Marktlage für «warten» entschieden
- Unzureichender Saldo oder Margin
- Positionslimits erreicht (Standard: max. 3 Positionen)
- Siehe ausführliche Diagnose im [Troubleshooting Guide](TROUBLESHOOTING.md#-ai-always-says-wait--hold)

### Wie oft entscheidet die KI?
Konfigurierbar! Standard ist alle **3–5 Minuten**. Zu häufig = Overtrading, zu langsam = verpasste Chancen.

### Kann ich die Handelsstrategie anpassen?
Ja! Du kannst:
- Hebel-Einstellungen anpassen
- den Münz-Auswahlpool ändern
- Entscheidungsintervalle ändern
- System-Prompts anpassen (fortgeschritten)

### Was ist die maximale Zahl gleichzeitiger Positionen?
Standard: **3 Positionen**. Das ist ein weiches Limit im KI-Prompt, nicht hart kodiert. Siehe `decision/engine.go:266`.

---

## Technische Probleme

### Binance Position Mode Error (code=-4061)

**Fehler**: `Order's position side does not match user's setting`

**Lösung**: Auf **Hedge Mode** (双向持仓) umstellen
1. Bei [Binance Futures](https://www.binance.com/en/futures/BTCUSDT) einloggen
2. **⚙️ Preferences** (oben rechts) klicken
3. **Position Mode** → **Hedge Mode** wählen
4. ⚠️ Zuerst alle Positionen schließen

**Warum**: NOFX nutzt `PositionSide(LONG/SHORT)`, was Hedge Mode erfordert.

Siehe [Issue #202](https://github.com/NoFxAiOS/nofx/issues/202) und [Troubleshooting Guide](TROUBLESHOOTING.md#-only-opening-short-positions-issue-202).

---

### Backend startet nicht / Port schon belegt

**Lösung**:
```bash
# Prüfen, was Port 8080 nutzt
lsof -i :8080

# Port in .env ändern
NOFX_BACKEND_PORT=8081
```

---

### Frontend zeigt ewig «Loading...»

**Schnellcheck**:
```bash
# Läuft das Backend?
curl http://localhost:8080/api/health

# Sollte liefern: {"status":"ok"}
```

Falls nicht, siehe [Troubleshooting Guide](TROUBLESHOOTING.md#-frontend-cant-connect-to-backend).

---

### Datenbank-locked-Fehler

**Lösung**:
```bash
# Alle NOFX-Prozesse stoppen
docker compose down
# ODER
pkill nofx

# Neustart
docker compose up -d
```

---

## KI- und Modellfragen

### Welche KI-Modelle werden unterstützt?
- **DeepSeek** (empfohlen für Kosten/Leistung)
- **Qwen** (Alibaba Cloud Tongyi Qianwen)
- **Eigene OpenAI-kompatible APIs** (für OpenAI, Claude via Proxy oder andere Anbieter nutzbar)

### Was kosten die API-Aufrufe?
Hängt von Modell und Entscheidungsfrequenz ab:
- **DeepSeek**: ~$0.10–0.50 pro Tag (1 Trader, 5-Min-Intervalle)
- **Qwen**: ~$0.20–0.80 pro Tag
- **Eigene API** (z. B. OpenAI GPT-4): ~$2–5 pro Tag

*Schätzungen auf Basis typischer Nutzung. Tatsächliche Kosten variieren nach Anbieter und Nutzung.*

### Kann ich mehrere KI-Modelle nutzen?
Ja! Jeder Trader kann ein anderes KI-Modell nutzen. A/B-Tests sind möglich.

### Lerne die KI aus ihren Fehlern?
In gewissem Umfang ja. NOFX liefert historische Performance-Feedback in jedem Entscheidungs-Prompt, damit die KI ihre Strategie anpasst.

---

## Daten & Privatsphäre

### Wo werden meine Daten gespeichert?
Alle Daten **lokal** in PostgreSQL (Docker-Volume `postgres_data`) plus:
- `decision_logs/` – KI-Entscheidungsprotokolle

### Ist mein API-Key sicher?
API-Keys liegen in lokalen Datenbanken. Teile niemals Datenbanken oder `.env`-Dateien. Wir empfehlen API-Keys mit IP-Whitelist.

### Kann ich meine Handelshistorie exportieren?
Ja! Mit `pg_dump` oder `psql`:
```bash
docker compose exec postgres \
  psql -U nofx -d nofx -c "SELECT * FROM trades;"
```

---

## Troubleshooting

### Wo finde ich ausführliches Troubleshooting?
Siehe den umfassenden [Troubleshooting Guide](TROUBLESHOOTING.md) für:
- Schrittweise Diagnose
- Log-Sammlung
- Häufige Fehlerlösungen
- Notfall-Reset

### Wie melde ich einen Bug?
1. Zuerst [Troubleshooting Guide](TROUBLESHOOTING.md) prüfen
2. [Bestehende Issues](https://github.com/NoFxAiOS/nofx/issues) durchsuchen
3. Falls nicht gefunden, [Bug Report Template](../../.github/ISSUE_TEMPLATE/bug_report.md) nutzen

### Wo bekomme ich Hilfe?
- [GitHub Discussions](https://github.com/NoFxAiOS/nofx/discussions)
- [Telegram Community](https://t.me/nofx_dev_community)
- [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

## Contributing

### Kann ich zu NOFX beitragen?
Ja! Wir begrüßen:
- Bugfixes und Features
- Dokumentationsverbesserungen
- Übersetzungen
- Siehe [Contributing Guide](../CONTRIBUTING.md)

### Wie schlage ich neue Features vor?
Über ein GitHub-Issue mit Kontext und Beispiel.