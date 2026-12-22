# Întrebări frecvente (FAQ)

Răspunsuri rapide la întrebările obișnuite. Pentru depanare detaliată, consultă [Ghidul de depanare](TROUBLESHOOTING.md).

---

## Întrebări generale

### Ce este NOFX?
NOFX este un bot de trading pentru criptomonede bazat pe AI, care folosește modele lingvistice mari (LLM) pentru a lua decizii de trading pe piețele de futures.

### Ce burse sunt suportate?
- ✅ Binance Futures
- ✅ Hyperliquid
- 🚧 Urmează și alte burse

### Este NOFX profitabil?
Trading-ul cu AI este **experimental** și **nu are nicio garanție** de profitabilitate. Începe întotdeauna cu sume mici și nu investi niciodată mai mult decât îți permiți să pierzi.

### Pot rula mai mulți traderi simultan?
Da! NOFX suportă rularea a mai mulți traderi cu configurații, modele AI și strategii de trading diferite.

---

## Instalare și configurare

### Care sunt cerințele de sistem?
- **SO:** Linux, macOS sau Windows (recomandat Docker)
- **RAM:** minim 2GB, recomandat 4GB
- **Disc:** 1GB pentru aplicație + loguri
- **Rețea:** conexiune stabilă la internet

### Am nevoie de experiență în programare?
Nu! NOFX are o interfață web pentru toată configurația. Totuși, cunoștințe de bază de linie de comandă ajută la instalare și depanare.

### Cum obțin chei API?
1. **Binance:** Account → API Management → Create API → Enable Futures
2. **Hyperliquid:** Accesează [Hyperliquid App](https://app.hyperliquid.xyz/) → API Settings

### Ar trebui să folosesc un subcont?
**Recomandat:** Da, folosește un subcont dedicat exclusiv NOFX pentru o izolare mai bună a riscurilor. Ține cont totuși că unele subconturi au restricții (de ex. pârghie maximă 5x pe Binance).

---

## Întrebări despre trading

### De ce traderul meu nu face niciun trade?
Motive frecvente:
- AI-ul a decis să „aștepte" din cauza condițiilor de piață
- Sold sau margine insuficientă
- Limitele de poziții atinse (implicit: maximum 3 poziții)
- Vezi diagnosticarea detaliată în [Ghidul de depanare](TROUBLESHOOTING.md#-ai-always-says-wait--hold)

### Cât de des ia AI-ul decizii?
Configurabil! Implicit este la fiecare **3-5 minute**. Prea frecvent = overtrading, prea rar = oportunități pierdute.

### Pot personaliza strategia de trading?
Da! Poți:
- Ajusta setările de pârghie
- Modifica lista de monede selectate
- Schimba intervalele de decizie
- Personaliza prompturile de sistem (avansat)

### Care este numărul maxim de poziții simultane?
Implicit: **3 poziții**. Aceasta este o limită soft definită în promptul AI, nu hardcodată. Vezi `decision/engine.go:266`.

---

## Probleme tehnice

### Eroare Position Mode pe Binance (code=-4061)

**Eroare:** `Order's position side does not match user's setting`

**Soluție:** Comută pe **Hedge Mode** (poziții long și short simultan)
1. Autentifică-te pe [Binance Futures](https://www.binance.com/en/futures/BTCUSDT)
2. Apasă **⚙️ Preferences** (sus dreapta)
3. Selectează **Position Mode** → **Hedge Mode**
4. ⚠️ Închide mai întâi toate pozițiile

**De ce:** NOFX folosește `PositionSide(LONG/SHORT)`, ceea ce necesită Hedge Mode.

Vezi [Issue #202](https://github.com/NoFxAiOS/nofx/issues/202) și [Ghidul de depanare](TROUBLESHOOTING.md#-only-opening-short-positions-issue-202).

---

### Backend-ul nu pornește / Portul este deja folosit

**Soluție:**
```bash
# Verifică ce folosește portul 8080
lsof -i :8080

# Schimbă portul în .env
NOFX_BACKEND_PORT=8081
```

---

### Frontend-ul afișează „Loading..." la nesfârșit

**Verificare rapidă:**
```bash
# Rulează backend-ul?
curl http://localhost:8080/api/health

# Ar trebui să returneze: {"status":"ok"}
```

Dacă nu, consultă [Ghidul de depanare](TROUBLESHOOTING.md#-frontend-cant-connect-to-backend).

---

### Eroare „database locked"

**Soluție:**
```bash
# Oprește toate procesele NOFX
docker compose down
# SAU
pkill nofx

# Repornește
docker compose up -d
```

---

## Întrebări despre AI și modele

### Ce modele AI sunt suportate?
- **DeepSeek** (recomandat pentru raportul preț/performanță)
- **Qwen** (Alibaba Cloud Tongyi Qianwen)
- **API-uri personalizate compatibile OpenAI** (pot fi folosite pentru OpenAI, Claude prin proxy sau alți provideri)

### Cât costă apelurile API?
Depinde de modelul tău și de frecvența deciziilor:
- **DeepSeek:** ~$0,10-0,50 pe zi (1 trader, intervale de 5 min)
- **Qwen:** ~$0,20-0,80 pe zi
- **API personalizat** (de ex. OpenAI GPT-4): ~$2-5 pe zi

*Estimări bazate pe utilizare tipică. Costurile reale variază în funcție de provider și de utilizare.*

### Pot folosi mai multe modele AI?
Da! Fiecare trader poate folosi un model AI diferit. Poți chiar testa în paralel (A/B) modele diferite.

### Învață AI-ul din greșelile lui?
Da, într-o anumită măsură. NOFX oferă feedback despre performanța istorică în fiecare prompt de decizie, permițând AI-ului să-și ajusteze strategia.

---

## Date și confidențialitate

### Unde sunt stocate datele mele?
Toate datele sunt stocate **local** în PostgreSQL (volumul Docker `postgres_data`), plus:
- `decision_logs/` - înregistrările deciziilor AI

### Este în siguranță cheia mea API?
Cheile API sunt stocate în bazele de date locale. Nu distribui niciodată bazele tale de date sau fișierele `.env`. Recomandăm folosirea de chei API cu restricții de tip whitelist pe IP.

### Pot exporta istoricul de trading?
Da! Folosește `pg_dump` sau `psql` pentru a exporta datele:
```bash
docker compose exec postgres \
  psql -U nofx -d nofx -c "SELECT * FROM trades;"
```

---

## Depanare

### Unde găsesc depanare detaliată?
Consultă [Ghidul complet de depanare](TROUBLESHOOTING.md) pentru:
- Diagnosticare pas cu pas
- Metode de colectare a logurilor
- Soluții pentru erorile frecvente
- Proceduri de resetare de urgență

### Cum raportez un bug?
1. Consultă mai întâi [Ghidul de depanare](TROUBLESHOOTING.md)
2. Caută în [issue-urile existente](https://github.com/NoFxAiOS/nofx/issues)
3. Dacă nu găsești, folosește [șablonul de raportare bug](../../.github/ISSUE_TEMPLATE/bug_report.md)

### Unde pot primi ajutor?
- [GitHub Discussions](https://github.com/NoFxAiOS/nofx/discussions)
- [Comunitatea Telegram](https://t.me/nofx_dev_community)
- [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

## Contribuție

### Pot contribui la NOFX?
Da! Primim cu plăcere contribuții:
- Corecturi de bug-uri și funcționalități noi
- Îmbunătățiri de documentație
- Traduceri
- Vezi [Ghidul de contribuție](../CONTRIBUTING.md)

### Cum propun funcționalități noi?
Deschide un [Feature Request](https://github.com/NoFxAiOS/nofx/issues/new/choose) cu ideea ta!

---

**Ultima actualizare:** 2025-11-02
