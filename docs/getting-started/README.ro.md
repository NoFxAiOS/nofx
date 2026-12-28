# 🚀 Primii pași cu NOFX

**Limbă:** [English](README.md) | [中文](README.zh-CN.md) | [Română](README.ro.md)

Această secțiune conține toată documentația de care ai nevoie pentru a pune NOFX în funcțiune.

## 📋 Opțiuni de implementare

Alege metoda care ți se potrivește cel mai bine:

### 🐳 Implementare cu Docker (recomandat)

**Ideal pentru:** începători, configurare rapidă, implementări în producție

- **English:** [docker-deploy.en.md](docker-deploy.en.md)
- **中文:** [docker-deploy.zh-CN.md](docker-deploy.zh-CN.md)

**Avantaje:**
- ✅ Configurare dintr-o singură comandă
- ✅ Toate dependențele incluse
- ✅ Actualizare și administrare ușoară
- ✅ Mediu izolat

**Pornire rapidă:**
```bash
cp config.json.example config.json
./scripts/start.sh start --build
```

---

## 🤖 Configurarea AI

### Provideri AI personali

- **English:** [custom-api.en.md](custom-api.en.md)
- **中文:** [custom-api.md](custom-api.md)

Folosește modele AI proprii sau API-uri terțe compatibile OpenAI:
- Endpoint-uri DeepSeek personalizate
- Modele găzduite local (self-hosted)
- Alți provideri de LLM-uri

---

## 🔑 Cerințe prealabile

Înainte de a începe, asigură-te că ai:

### Pentru metoda cu Docker:
- ✅ Docker 20.10+
- ✅ Docker Compose V2

### Pentru metoda manuală:
- ✅ Go 1.21+
- ✅ Node.js 18+
- ✅ Biblioteca TA-Lib

---

## 📚 Pași următori

După implementare:

1. **Configurează modelele AI** → Interfața web la http://localhost:3000
2. **Setează bursa** → Adaugă datele de acces Binance/Hyperliquid
3. **Creează traderi** → Combină modelele AI cu bursele
4. **Pornește trading-ul** → Monitorizează performanța în dashboard

### 🔐 Opțional: Activează modul Admin (utilizator unic)

Pentru utilizare single-tenant/self-hosted, poți activa accesul strict doar pentru administrator:

1) În `config.json` setează cele 2 câmpuri de mai jos:
```jsonc
{
	"admin_mode": true,
  ...
  "jwt_secret": "YOUR_JWT_SCR"
}
```
2) Setează variabilele de mediu (Docker compose le are deja configurate):
- `NOFX_ADMIN_PASSWORD` — parola de administrator (în clar; este hash-uită la pornire)

3) Autentifică-te la `/login` folosind parola de administrator. Toate endpoint-urile neesențiale sunt blocate pentru utilizatorii neautentificați cât timp modul admin este activ.

---

## ⚠️ Observații importante

**Înainte de trading:**
- ⚠️ Testează mai întâi pe testnet
- ⚠️ Începe cu sume mici
- ⚠️ Înțelege riscurile
- ⚠️ Citește [Politica de securitate](../../SECURITY.md)

**Chei API:**
- 🔑 Nu commite niciodată chei API în git
- 🔑 Folosește variabile de mediu
- 🔑 Restricționează accesul pe IP
- 🔑 Activează 2FA pe burse

---

## 🆘 Depanare

**Probleme frecvente:**

1. **Build-ul Docker eșuează** → Verifică versiunea Docker, actualizează la 20.10+
2. **TA-Lib nu este găsit** → `brew install ta-lib` (macOS) sau `apt-get install libta-lib0-dev` (Ubuntu)
3. **Portul 8080 este ocupat** → Schimbă `API_PORT` în fișierul .env
4. **Frontend-ul nu se conectează** → Verifică dacă backend-ul rulează pe portul 8080

**Ai nevoie de mai mult ajutor?**
- 📖 [FAQ (Română)](../guides/faq.ro.md)
- 📖 [FAQ (English)](../guides/faq.en.md)
- 💬 [Comunitatea Telegram](https://t.me/nofx_dev_community)
- 🐛 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

[← Înapoi la pagina principală de documentație](../README.md)
