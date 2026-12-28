# 🚀 Primii pași cu NOFX

**Limbă:** [English](README.md) | [中文](README.zh-CN.md) | [Română](README.ro.md)

Această secțiune conține toată documentația necesară pentru a pune NOFX în funcțiune.

## 📋 Opțiuni de implementare

Alegeți metoda care se potrivește cel mai bine nevoilor dumneavoastră:

### 🐳 Implementare cu Docker (Recomandat)

**Potrivit pentru:** Începători, configurare rapidă, implementări în producție

- **English:** [docker-deploy.en.md](docker-deploy.en.md)
- **中文:** [docker-deploy.zh-CN.md](docker-deploy.zh-CN.md)

**Avantaje:**
- ✅ Configurare cu o singură comandă
- ✅ Toate dependențele incluse
- ✅ Ușor de actualizat și gestionat
- ✅ Mediu izolat

**Pornire rapidă:**
```bash
cp config.json.example config.json
./scripts/start.sh start --build
```

---


## 🤖 Configurare AI

### Furnizori AI personalizați

- **English:** [custom-api.en.md](custom-api.en.md)
- **中文:** [custom-api.md](custom-api.md)

Utilizați modele AI personalizate sau API-uri compatibile OpenAI de la terți:
- Endpoint-uri DeepSeek personalizate
- Modele găzduite local
- Alți furnizori LLM

---

## 🔑 Cerințe preliminare

Înainte de a începe, asigurați-vă că aveți:

### Pentru metoda Docker:
- ✅ Docker 20.10+
- ✅ Docker Compose V2

### Pentru metoda manuală:
- ✅ Go 1.21+
- ✅ Node.js 18+
- ✅ Biblioteca TA-Lib

---

## 📚 Pașii următori

După implementare:

1. **Configurați modelele AI** → Interfața web la http://localhost:3000
2. **Configurați exchange-ul** → Adăugați credențiale Binance/Hyperliquid
3. **Creați traderi** → Combinați modelele AI cu exchange-urile
4. **Începeți tranzacționarea** → Monitorizați performanța în panoul de control

### 🔐 Opțional: Activarea modului Admin (utilizator unic)

Pentru utilizare single-tenant/auto-găzduită, puteți activa accesul strict doar pentru administrator:

1) În `config.json` setați cele 2 câmpuri de mai jos:
```jsonc
{
	"admin_mode": true,
  ...
  "jwt_secret": "YOUR_JWT_SCR"
}
```
2) Setați variabilele de mediu (Docker compose este deja configurat):
- `NOFX_ADMIN_PASSWORD` — parola de administrator (text simplu; criptată la pornire)

3) Autentificați-vă la `/login` folosind parola de administrator. Toate endpoint-urile neesențiale sunt blocate pentru utilizatorii neautentificați cât timp modul admin este activat.

---

## ⚠️ Note importante

**Înainte de tranzacționare:**
- ⚠️ Testați mai întâi pe testnet
- ⚠️ Începeți cu sume mici
- ⚠️ Înțelegeți riscurile
- ⚠️ Citiți [Politica de securitate](../../SECURITY.md)

**Chei API:**
- 🔑 Nu faceți commit la cheile API în git
- 🔑 Folosiți variabile de mediu
- 🔑 Restricționați accesul pe IP
- 🔑 Activați 2FA pe exchange-uri

---

## 🆘 Depanare

**Probleme frecvente:**

1. **Build-ul Docker eșuează** → Verificați versiunea Docker, actualizați la 20.10+
2. **TA-Lib nu este găsit** → `brew install ta-lib` (macOS) sau `apt-get install libta-lib0-dev` (Ubuntu)
3. **Portul 8080 este ocupat** → Schimbați `API_PORT` în fișierul .env
4. **Frontend-ul nu se poate conecta** → Verificați dacă backend-ul rulează pe portul 8080

**Aveți nevoie de mai mult ajutor?**
- 📖 [Întrebări frecvente](../guides/faq.ro.md)
- 💬 [Comunitatea Telegram](https://t.me/nofx_dev_community)
- 🐛 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

[← Înapoi la pagina principală de documentație](../README.md)
