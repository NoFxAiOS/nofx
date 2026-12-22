# Întrebări frecvente (FAQ)

Răspunsuri rapide la întrebările comune. Pentru depanare detaliată, consultați [Ghidul de depanare](TROUBLESHOOTING.md).

---

## Întrebări generale

### Ce este NOFX?
NOFX este un bot de tranzacționare criptomonede bazat pe AI care utilizează modele de limbaj mari (LLM-uri) pentru a lua decizii de tranzacționare pe piețele futures.

### Ce exchange-uri sunt acceptate?
- ✅ Binance Futures
- ✅ Hyperliquid
- 🚧 Mai multe exchange-uri în curând

### NOFX este profitabil?
Tranzacționarea cu AI este **experimentală** și **nu este garantat** să fie profitabilă. Începeți întotdeauna cu sume mici și nu investiți mai mult decât vă puteți permite să pierdeți.

### Pot rula mai mulți traderi simultan?
Da! NOFX acceptă rularea mai multor traderi cu configurații diferite, modele AI și strategii de tranzacționare.

---

## Configurare și instalare

### Care sunt cerințele de sistem?
- **SO**: Linux, macOS sau Windows (Docker recomandat)
- **RAM**: Minim 2GB, 4GB recomandat
- **Disc**: 1GB pentru aplicație + jurnale
- **Rețea**: Conexiune stabilă la internet

### Am nevoie de experiență în programare?
Nu! NOFX are o interfață web pentru toată configurarea. Totuși, cunoștințele de bază de linie de comandă ajută la instalare și depanare.

### Cum obțin chei API?
1. **Binance**: Cont → Gestionare API → Creează API → Activează Futures
2. **Hyperliquid**: Vizitați [Hyperliquid App](https://app.hyperliquid.xyz/) → Setări API

### Ar trebui să folosesc un subcont?
**Recomandat**: Da, folosiți un subcont dedicat pentru NOFX pentru o mai bună izolare a riscului. Totuși, rețineți că unele subconturi au restricții (de exemplu, levier maxim 5x pe Binance).

---

## Întrebări despre tranzacționare

### De ce trader-ul meu nu face tranzacții?
Motive comune:
- AI a decis să "aștepte" din cauza condițiilor de piață
- Sold sau marjă insuficientă
- Limite de poziții atinse (implicit: maxim 3 poziții)
- Consultați diagnostice detaliate în [Ghidul de depanare](TROUBLESHOOTING.md#-ai-always-says-wait--hold)

### Cât de des ia decizii AI-ul?
Configurabil! Implicit este la fiecare **3-5 minute**. Prea frecvent = supra-tranzacționare, prea rar = oportunități pierdute.

### Pot personaliza strategia de tranzacționare?
Da! Puteți:
- Ajusta setările de levier
- Modifica pool-ul de selecție a monedelor
- Schimba intervalele de decizie
- Personaliza prompt-urile de sistem (avansat)

### Care este numărul maxim de poziții simultane?
Implicit: **3 poziții**. Aceasta este o limită soft definită în prompt-ul AI, nu este codificată hard. Consultați `decision/engine.go:266`.

---

## Probleme tehnice

### Eroare mod poziție Binance (code=-4061)

**Eroare**: `Order's position side does not match user's setting`

**Soluție**: Comutați la **Mod Hedge** (poziționare bidirecțională)
1. Autentificați-vă la [Binance Futures](https://www.binance.com/en/futures/BTCUSDT)
2. Faceți clic pe **⚙️ Preferințe** (dreapta sus)
3. Selectați **Mod poziție** → **Mod Hedge**
4. ⚠️ Închideți mai întâi toate pozițiile

**De ce**: NOFX utilizează `PositionSide(LONG/SHORT)` care necesită Mod Hedge.

Consultați [Issue #202](https://github.com/NoFxAiOS/nofx/issues/202) și [Ghidul de depanare](TROUBLESHOOTING.md#-only-opening-short-positions-issue-202).

---

### Backend-ul nu pornește / Portul este deja utilizat

**Soluție**:
```bash
# Verificați ce utilizează portul 8080
lsof -i :8080

# Schimbați portul în .env
NOFX_BACKEND_PORT=8081
```

---

### Frontend-ul afișează "Se încarcă..." la infinit

**Verificare rapidă**:
```bash
# Rulează backend-ul?
curl http://localhost:8080/api/health

# Ar trebui să returneze: {"status":"ok"}
```

Dacă nu, consultați [Ghidul de depanare](TROUBLESHOOTING.md#-frontend-cant-connect-to-backend).

---

### Eroare bază de date blocată

**Soluție**:
```bash
# Opriți toate procesele NOFX
docker compose down
# SAU
pkill nofx

# Reporniți
docker compose up -d
```

---

## Întrebări despre AI și modele

### Ce modele AI sunt acceptate?
- **DeepSeek** (recomandat pentru cost/performanță)
- **Qwen** (Alibaba Cloud Tongyi Qianwen)
- **API-uri compatibile OpenAI personalizate** (pot fi utilizate pentru OpenAI, Claude prin proxy sau alți furnizori)

### Cât costă apelurile API?
Depinde de modelul dumneavoastră și frecvența deciziilor:
- **DeepSeek**: ~$0.10-0.50 pe zi (1 trader, intervale de 5 minute)
- **Qwen**: ~$0.20-0.80 pe zi
- **API personalizat** (de exemplu, OpenAI GPT-4): ~$2-5 pe zi

*Estimări bazate pe utilizare tipică. Costurile reale variază în funcție de furnizor și utilizare.*

### Pot folosi mai multe modele AI?
Da! Fiecare trader poate folosi un model AI diferit. Puteți chiar să testați A/B diferite modele.

### AI-ul învață din greșelile sale?
Da, într-o anumită măsură. NOFX oferă feedback despre performanța istorică în fiecare prompt de decizie, permițând AI-ului să-și ajusteze strategia.

---

## Date și confidențialitate

### Unde sunt stocate datele mele?
Toate datele sunt stocate **local** în PostgreSQL (volum Docker `postgres_data`) plus:
- `decision_logs/` - Înregistrări decizii AI

### Cheia mea API este sigură?
Cheile API sunt stocate în baze de date locale. Nu partajați niciodată bazele de date sau fișierele `.env`. Vă recomandăm să utilizați chei API cu restricții de listă albă IP.

### Pot exporta istoricul tranzacțiilor?
Da! Utilizați `pg_dump` sau `psql` pentru a exporta date:
```bash
docker compose exec postgres \
  psql -U nofx -d nofx -c "SELECT * FROM trades;"
```

---

## Depanare

### Unde pot găsi depanare detaliată?
Consultați [Ghidul de depanare](TROUBLESHOOTING.md) complet pentru:
- Diagnostice pas cu pas
- Metode de colectare a jurnalelor
- Soluții pentru erori comune
- Proceduri de resetare de urgență

### Cum raportez un bug?
1. Consultați mai întâi [Ghidul de depanare](TROUBLESHOOTING.md)
2. Căutați [issue-urile existente](https://github.com/NoFxAiOS/nofx/issues)
3. Dacă nu este găsit, utilizați [Șablonul de raportare bug](../../.github/ISSUE_TEMPLATE/bug_report.md)

### Unde pot obține ajutor?
- [GitHub Discussions](https://github.com/NoFxAiOS/nofx/discussions)
- [Comunitatea Telegram](https://t.me/nofx_dev_community)
- [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

## Contribuții

### Pot contribui la NOFX?
Da! Încurajăm contribuțiile:
- Corecții de bug-uri și funcționalități
- Îmbunătățiri ale documentației
- Traduceri
- Consultați [Ghidul de contribuție](../CONTRIBUTING.md)

### Cum sugerez funcționalități noi?
Deschideți o [Cerere de funcționalitate](https://github.com/NoFxAiOS/nofx/issues/new/choose) cu ideea dumneavoastră!

---

**Ultima actualizare:** 2025-11-02
