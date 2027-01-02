# 🤝 Bydrae tot NOFX

**Language:** [English](../../../CONTRIBUTING.md) | [Afrikaans](CONTRIBUTING.md)

Dankie vir jou belangstelling in bydraes tot NOFX! Hierdie dokument verskaf riglyne en werksvloeie om by die projek by te dra.

---

## 📑 Inhoudsopgawe

- [Gedragskode](#gedragskode)
- [Hoe kan ek bydra?](#hoe-kan-ek-bydra)
- [Ontwikkelingswerkvloei](#ontwikkelingswerkvloei)
- [Riglyne vir die indiening van ’n PR](#pr-indiening)
- [Koderiglyne](#koderiglyne)
- [Commit-boodskapriglyne](#commit-boodskapriglyne)
- [Hersieningsproses](#hersieningsproses)
- [Prysprogram](#prysprogram)

---

<a id="gedragskode"></a>

## 📜 Gedragskode

Hierdie projek volg die [Gedragskode](../../../CODE_OF_CONDUCT.md). Deur deel te neem, word van jou verwag om hierdie kode na te kom.

---

<a id="hoe-kan-ek-bydra"></a>

## 🎯 Hoe kan ek bydra?

### 1. Rapporteer foute 🐛

- Gebruik die [Foutverslag-template](../../../.github/ISSUE_TEMPLATE/bug_report.md)
- Gaan na of die fout reeds gerapporteer is
- Sluit gedetailleerde reproduksiestappe in
- Verskaf inligting oor die omgewing (OS, Go-weergawe, ens.)

### 2. Stel funksies voor ✨

- Gebruik die [Funksieversoeke-template](../../../.github/ISSUE_TEMPLATE/feature_request.md)
- Verduidelik die gebruikgeval en die voordele
- Gaan na of dit by die [projekroeteplan](../../roadmap/README.md) pas

### 3. Dien Pull Requests in 🔧

Voordat jy 'n PR indien, kontroleer asseblief die volgende:

#### ✅ **Aanvaarde bydraes**

**Hoë prioriteit** (op lyn met die roeteplan):
- 🔒 Sekuriteitsverbeterings (enkripsie, verifikasie, RBAC)
- 🧠 KI-modelintegrasies (GPT-4, Claude, Gemini Pro)
- 🔗 Beursintegrasies (OKX, Bybit, Lighter, EdgeX)
- 📊 Handelsdata-API's (AI500, OI-analise, NetFlow)
- 🎨 UI/UX-verbeterings (mobielresponsiwiteit, grafieke)
- ⚡ Prestasie-optimaliserings
- 🐛 Foutherstellings
- 📝 Dokumentasieverbeterings

**Medium prioriteit:**
- ✅ Verbeterings aan toetsdekking
- 🌐 Internasionalisering (nuwe taalsteun)
- 🔧 Bou/ontplooiings-gereedskap
- 📈 Verbeterings aan monitering en logboeke

#### ❌ **Nie aanvaar nie** (sonder voorafgaande bespreking)

- Groot argitektuurveranderings sonder RFC (Request for Comments)
- Funksies nie op lyn met die projekroeteplan nie
- Veranderings wat breek sonder 'n migrasiepad
- Kode wat nuwe afhanglikhede invoer sonder regverdiging
- Eksperimentele funksies sonder 'n opt-in-vlag

**⚠️ Belangrik:** Vir groot funksies, open asseblief 'n kwessie vir bespreking **voor** jy met die werk begin.

---

<a id="ontwikkelingswerkvloei"></a>

## 🛠️ Ontwikkelingswerkvloei

### 1. Fork en klone

```bash
# Fork die bewaarplek op GitHub
# Klone dan jou fork
git clone https://github.com/YOUR_USERNAME/nofx.git
cd nofx

# Voeg die upstream-afgeleide by
git remote add upstream https://github.com/NoFxAiOS/nofx.git
```

### 2. Skep 'n funksietak

```bash
# Werk jou plaaslike dev-tak by
git checkout dev
git pull upstream dev

# Skep 'n nuwe tak
git checkout -b feature/your-feature-name
# of
git checkout -b fix/your-bug-fix
```

**Riglyne vir takname:**
- `feature/` - Nuwe funksies
- `fix/` - Foutherstellings
- `docs/` - Dokumentasie-opdaterings
- `refactor/` - Kodeherorganisasie
- `perf/` - Prestasieverbeterings
- `test/` - Toetsopdaterings
- `chore/` - Bou/konfigurasieveranderings

### 3. Stel die ontwikkelingsomgewing op

```bash
# Installeer Go-afhanklikhede
go mod download

# Installeer frontend-afhanklikhede
cd web
npm install
cd ..

# Installeer TA-Lib (verkies)
# macOS:
brew install ta-lib

# Ubuntu/Debian:
sudo apt-get install libta-lib0-dev
```

### 4. Maak jou veranderinge

- Volg die [koderiglyne](#koderiglyne)
- Skryf toetse vir nuwe funksies
- Werk dokumentasie soos nodig by
- Hou commits fokusvol en atomies

### 5. Toets jou veranderinge

```bash
# Voer backend-toetse uit
go test ./...

# Bou die backend
go build -o nofx

# Voer die frontend in ontwikkelingsmodus uit
cd web
npm run dev

# Bou die frontend
npm run build
```

### 6. Commit jou veranderinge

Volg die [commit-boodskapriglyne](#commit-boodskapriglyne):

```bash
git add .
git commit -m "feat: add support for OKX exchange integration"
```

### 7. Push en skep 'n PR

```bash
# Push na jou fork
git push origin feature/your-feature-name

# Gaan na GitHub en skep 'n Pull Request
# Gebruik die PR-template en vul alle afdelings in
```

---

<a id="pr-indiening"></a>

## 📝 Riglyne vir die indiening van ’n PR

### Voor indiening

- [ ] Kode kompileer met sukses (`go build` en `npm run build`)
- [ ] Alle toetse slaag (`go test ./...`)
- [ ] Geen lint-foute nie (`go fmt`, `go vet`)
- [ ] Dokumentasie is opgedateer
- [ ] Commits volg die conventional-commits-vormaat
- [ ] Tak is herbasis op die nuutste `dev`

### PR-title-vormaat

Gebruik die [Conventional Commits](https://www.conventionalcommits.org/)-vormaat:

```
<type>(<scope>): <subject>

Examples:
feat(exchange): add OKX exchange integration
fix(trader): resolve position tracking bug
docs(readme): update installation instructions
perf(ai): optimize prompt generation
refactor(core): extract common exchange interface
```

**Tipes:**
- `feat` - Nuwe funksie
- `fix` - Foutherstelling
- `docs` - Dokumentasie
- `style` - Kodestyl (formatering, geen logika-verandering)
- `refactor` - Kodeherorganisasie
- `perf` - Prestasieverbetering
- `test` - Toetsopdaterings
- `chore` - Bou/konfigurasieveranderings
- `ci` - CI/CD-veranderings
- `security` - Sekuriteitsverbeterings

### PR-beskrywing

Gebruik die [PR-template](../../../.github/PULL_REQUEST_TEMPLATE.md) en maak seker dat:

1. **Duidelike beskrywing** van wat en hoekom
2. **Tipe verandering** gemerk is
3. **Verwante kwessies** geskakel is
4. **Toetsingsstappe** gedokumenteer is
5. **Skermfoto's** vir UI-veranderings
6. **Allekiekassies** voltooi is

### PR-grootte

Hou PR's fokusvol en redelikerwys groot:

- ✅ **Klein PR** (< 300 reëls): Ideaal, vinnige hersiening
- ⚠️ **Medium PR** (300-1000 reëls): Aanvaarbaar, kan langer neem
- ❌ **Groot PR** (> 1000 reëls): Verdeel asseblief in kleiner PR's

---

<a id="koderiglyne"></a>

## 💻 Koderiglyne

### Go-kode

```go
// ✅ Good: Clear naming, proper error handling
func ConnectToExchange(apiKey, secret string) (*Exchange, error) {
    if apiKey == "" || secret == "" {
        return nil, fmt.Errorf("API credentials are required")
    }

    client, err := createClient(apiKey, secret)
    if err != nil {
        return nil, fmt.Errorf("failed to create client: %w", err)
    }

    return &Exchange{client: client}, nil
}

// ❌ Bad: Poor naming, no error handling
func ce(a, s string) *Exchange {
    c := createClient(a, s)
    return &Exchange{client: c}
}
```

**Beste praktyke:**
- Gebruik sinvolle veranderlike name
- Hanteer alle foute eksplisiet
- Voeg kommentaar by kompleksie logika
- Volg Go-idiome en konvensies
- Voer `go fmt` uit voor jy commit
- Gebruik `go vet` en `golangci-lint`

### TypeScript/React-kode

```typescript
// ✅ Good: Type-safe, clear naming
interface TraderConfig {
  id: string;
  exchange: 'binance' | 'hyperliquid' | 'aster';
  aiModel: string;
  enabled: boolean;
}

const TraderCard: React.FC<{ trader: TraderConfig }> = ({ trader }) => {
  const [isRunning, setIsRunning] = useState(false);

  const handleStart = async () => {
    try {
      await startTrader(trader.id);
      setIsRunning(true);
    } catch (error) {
      console.error('Failed to start trader:', error);
    }
  };

  return <div>...</div>;
};

// ❌ Bad: No types, unclear naming
const TC = (props) => {
  const [r, setR] = useState(false);
  const h = () => { startTrader(props.t.id); setR(true); };
  return <div>...</div>;
};
```

**Beste praktyke:**
- Gebruik TypeScript se streng modifying
- Definieer koppelvlakke vir alle datastructure
- Vermy die `any`-tipe
- Gebruik funksionele komponente met hooks
- Volg React se beste praktyke
- Voer `npm run lint` uit voor jy commit

### Lêerstruktuur

```
NOFX/
├── cmd/               # Main applications
├── internal/          # Private code
│   ├── exchange/      # Exchange adapters
│   ├── trader/        # Trading logic
│   ├── ai/           # AI integrations
│   └── api/          # API handlers
├── pkg/              # Public libraries
├── web/              # Frontend
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── hooks/
│   │   └── utils/
│   └── public/
└── docs/             # Documentation
```

---

<a id="commit-boodskapriglyne"></a>

## 📋 Commit-boodskapriglyne

### Vormaat

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Voorbeelde

```
feat(exchange): add OKX futures API integration

- Implement order placement and cancellation
- Add balance and position retrieval
- Support leverage configuration

Closes #123
```

```
fix(trader): prevent duplicate position opening

The trader was opening multiple positions in the same direction
for the same symbol. Added check to prevent this behavior.

Fixes #456
```

```
docs: update Docker deployment guide

- Add troubleshooting section
- Update environment variables
- Add examples for common scenarios
```

### Reëls

- Gebruik die teenwoordige tyd ("add" nie "added" nie)
- Gebruik die bevelende vorm ("move" nie "moves" nie)
- Eerste reël ≤ 72 karakters
- Verwys na kwessies en PR's
- Verduidelik "wat" en "hoekom", nie "hoe" nie

---

<a id="hersieningsproses"></a>

## 🔍 Hersieningsproses

### Tydlyn

- **Oorspronklike hersiening:** Binne 2-3 werksdae
- **Navolghersienings:** Binne 1-2 werksdae
- **Prys-PR's:** Prioriteit-hersiening binne 1 werksdag

### Hersieningskriteria

Hersienaars sal kontroleer:

1. **Funksionaliteit**
   - Werk dit soos bedoel?
   - Is randgevalle hanteer?
   - Geen agteruitgang in bestaande funksies nie?

2. **Kwaliteit van kode**
   - Volg dit die koderiglyne?
   - Goed gestruktureerd en leesbaar?
   - Passende fouthanteering?

3. **Toetsing**
   - Toereikende toetsdekking?
   - Toetse slaag in CI?
   - Handmatige toetsing gedokumenteer?

4. **Dokumentasie**
   - Kodekommentaar waar nodig?
   - README/docs opgedateer?
   - API-veranderings gedokumenteer?

5. **Sekuriteit**
   - Geen hardgekodeerde geheime nie?
   - Invoervalidasie?
   - Geen bekende kwesbaarheid nie?

### Reaksie op Terugvoer

- Spreek alle herseningskommentare aan
- Vra vrae as iets onduidelik is
- Merk gesprekke as opgelost
- Vra agains die hersiening aan na veranderings

### goedkeuring en samevoeging

- Vereis **1 goedkeuring** van bewaarders
- Alle CI-kontroles moet slaag
- Geen onopgeloste gesprekke nie
- Bewaarders voer die samevoeging uit (squash merge vir klein PR's, merge commit vir funksies)

---

<a id="prysprogram"></a>

## 💰 Prysprogram

### Hoe dit werk

1. Gaan na [oop pryskwessies](https://github.com/NoFxAiOS/nofx/labels/bounty)
2. Kommentaar om te claim (eerste gekom, eerste bedien)
3. Voltooi die werk teen die einddatum
4. Dien 'n PR in met die prysclaim-afdeling ingevul
5. Kry betaal by samevoeging

### Riglyne

- Lees die [Prysgids](../../community/bounty-guide.md)
- Voldoen aan alle aanvaardigheidskriteria
- Sluit 'n demonstrasievideo/skermfoto's in
- Volg alle bydraeriglyne
- Betaaldetails word privaat bespreek

---

## ❓ Vrae?

- **Algemene vrae:** Sluit by die [Telegram-gemeenskap](https://t.me/nofx_dev_community) aan
- **Tegniese vrae:** Open 'n [Bespreking](https://github.com/NoFxAiOS/nofx/discussions)
- **Sekuriteitskwessies:** Sien die [Sekuriteitsbeleid](../../../SECURITY.md)
- **Foutverslae:** Gebruik die [Foutverslag-template](../../../.github/ISSUE_TEMPLATE/bug_report.md)

---

## 📚 Bykomende bronne

- [Projekroeteplan](../../roadmap/README.md)
- [Argitektuurdokumentasie](../../architecture/README.md)
- [Ontplooiingsgids](../../getting-started/README.md)

---

## 🙏 Dankie!

Jou bydraes maak NOFX beter vir almal. Ons waardeer jou tyd en inspanning!

**Gelukkige kodeer! 🚀**
