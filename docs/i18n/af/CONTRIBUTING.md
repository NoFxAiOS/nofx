# 🤝 Bydrae tot NOFX

**Taal:** [English](../../../CONTRIBUTING.md) | [中文](../zh-CN/CONTRIBUTING.md) | [Afrikaans](CONTRIBUTING.md)

Dankie vir jou belangstelling om tot NOFX by te dra! Hierdie dokument bied riglyne en werkvloei vir bydrae tot die projek.

---

## 📑 Inhoudsopgawe

- [Gedragskode](#gedragskode)
- [Hoe Kan Ek Bydra?](#hoe-kan-ek-bydra)
- [Ontwikkelingswerkvloei](#ontwikkelingswerkvloei)
- [PR Inhandiging Riglyne](#pr-inhandiging-riglyne)
- [Kodering Standaarde](#kodering-standaarde)
- [Commit Boodskap Riglyne](#commit-boodskap-riglyne)
- [Hersieningsproses](#hersieningsproses)
- [Beloningsprogram](#beloningsprogram)

---

## 📜 Gedragskode

Hierdie projek hou by die [Gedragskode](../../../CODE_OF_CONDUCT.md). Deur deel te neem, word verwag dat jy hierdie kode sal handhaaf.

---

## 🎯 Hoe Kan Ek Bydra?

### 1. Rapporteer Foute 🐛

- Gebruik die [Fout Rapporteer Sjabloon](../../../.github/ISSUE_TEMPLATE/bug_report.md)
- Gaan na of die fout reeds gerapporteer is
- Sluit gedetailleerde reproduksie stappe in
- Verskaf omgewing inligting (OS, Go weergawe, ens.)

### 2. Stel Kenmerke Voor ✨

- Gebruik die [Kenmerk Versoek Sjabloon](../../../.github/ISSUE_TEMPLATE/feature_request.md)
- Verduidelik die gebruik geval en voordele
- Gaan na of dit by die [projek padkaart](../../roadmap/README.md) pas

### 3. Dien Pull Requests In 🔧

Voordat jy 'n PR indien, gaan asseblief die volgende na:

#### ✅ **Aanvaarde Bydraes**

**Hoë Prioriteit** (in lyn met padkaart):
- 🔒 Sekuriteit verbeteringe (enkripsie, verifikasie, RBAC)
- 🧠 KI model integrasies (GPT-4, Claude, Gemini Pro)
- 🔗 Ruil integrasies (OKX, Bybit, Lighter, EdgeX)
- 📊 Handelsdata API's (AI500, OI analise, NetFlow)
- 🎨 UI/UX verbeteringe (mobiele reaksie, grafieke)
- ⚡ Prestasie optimaliserings
- 🐛 Fout regstellings
- 📝 Dokumentasie verbeteringe

**Medium Prioriteit:**
- ✅ Toets dekking verbeteringe
- 🌐 Internationalisering (nuwe taal ondersteuning)
- 🔧 Bou/ontplooiing gereedskap
- 📈 Monitering en logging verbeteringe

#### ❌ **Nie Aanvaar Nie** (sonder vooraf bespreking)

- Groot argitektoniese veranderinge sonder RFC (Request for Comments)
- Kenmerke wat nie by die projek padkaart pas nie
- Breekende veranderinge sonder migrasie pad
- Kode wat nuwe afhanklikhede sonder regverdiging bekendstel
- Eksperimentele kenmerke sonder opt-in vlag

**⚠️ Belangrik:** Vir groot kenmerke, open asseblief 'n kwessie vir bespreking **voordat** jy begin werk.

---

## 🛠️ Ontwikkelingswerkvloei

### 1. Fork en Kloon

```bash
# Fork die bewaarplek op GitHub
# Kloon dan jou fork
git clone https://github.com/JOU_GEBRUIKERSNAAM/nofx.git
cd nofx

# Voeg upstream remote by
git remote add upstream https://github.com/NoFxAiOS/nofx.git
```

### 2. Skep 'n Kenmerk Tak

```bash
# Opdateer jou plaaslike dev tak
git checkout dev
git pull upstream dev

# Skep 'n nuwe tak
git checkout -b feature/jou-kenmerk-naam
# of
git checkout -b fix/jou-fout-regstelling
```

**Tak Naamgewing Konvensie:**
- `feature/` - Nuwe kenmerke
- `fix/` - Fout regstellings
- `docs/` - Dokumentasie opdaterings
- `refactor/` - Kode herstrukturering
- `perf/` - Prestasie verbeteringe
- `test/` - Toets opdaterings
- `chore/` - Bou/konfigurasie veranderinge

### 3. Stel Ontwikkelingsomgewing Op

```bash
# Installeer Go afhanklikhede
go mod download

# Installeer frontend afhanklikhede
cd web
npm install
cd ..

# Installeer TA-Lib (vereis)
# macOS:
brew install ta-lib

# Ubuntu/Debian:
sudo apt-get install libta-lib0-dev
```

### 4. Maak Jou Veranderinge

- Volg die [kodering standaarde](#kodering-standaarde)
- Skryf toetse vir nuwe kenmerke
- Opdateer dokumentasie soos nodig
- Hou commits gefokus en atomies

### 5. Toets Jou Veranderinge

```bash
# Loop agterkant toetse
go test ./...

# Bou agterkant
go build -o nofx

# Loop frontend in dev modus
cd web
npm run dev

# Bou frontend
npm run build
```

### 6. Commit Jou Veranderinge

Volg die [commit boodskap riglyne](#commit-boodskap-riglyne):

```bash
git add .
git commit -m "feat: voeg ondersteuning vir OKX ruil integrasie by"
```

### 7. Push en Skep PR

```bash
# Push na jou fork
git push origin feature/jou-kenmerk-naam

# Gaan na GitHub en skep 'n Pull Request
# Gebruik die PR sjabloon en vul alle afdelings in
```

---

## 📝 PR Inhandiging Riglyne

### Voor Inhandiging

- [ ] Kode kompileer suksesvol (`go build` en `npm run build`)
- [ ] Alle toetse slaag (`go test ./...`)
- [ ] Geen linting foute nie (`go fmt`, `go vet`)
- [ ] Dokumentasie is opgedateer
- [ ] Commits volg konvensionele commits formaat
- [ ] Tak is gebaseer op nuutste `dev`

### PR Titel Formaat

Gebruik [Konvensionele Commits](https://www.conventionalcommits.org/) formaat:

```
<type>(<scope>): <subject>

Voorbeelde:
feat(exchange): voeg OKX ruil integrasie by
fix(trader): los posisie opsporing fout op
docs(readme): opdateer installasie instruksies
perf(ai): optimaliseer prompt generering
refactor(core): onttrek gemeenskaplike ruil koppelvlak
```

**Tipes:**
- `feat` - Nuwe kenmerk
- `fix` - Fout regstelling
- `docs` - Dokumentasie
- `style` - Kode styl (formatering, geen logika verandering)
- `refactor` - Kode herstrukturering
- `perf` - Prestasie verbetering
- `test` - Toets opdaterings
- `chore` - Bou/konfigurasie veranderinge
- `ci` - CI/CD veranderinge
- `security` - Sekuriteit verbeteringe

### PR Beskrywing

Gebruik die [PR sjabloon](../../../.github/PULL_REQUEST_TEMPLATE.md) en verseker:

1. **Duidelike beskrywing** van wat en waarom
2. **Tipe verandering** is gemerk
3. **Verwante kwessies** is gekoppel
4. **Toets stappe** is gedokumenteer
5. **Skermskote** vir UI veranderinge
6. **Alle merkblokkies** is voltooi

### PR Grootte

Hou PR's gefokus en redelik groot:

- ✅ **Klein PR** (< 300 reëls): Ideaal, vinnige hersiening
- ⚠️ **Medium PR** (300-1000 reëls): Aanvaarbaar, mag langer neem
- ❌ **Groot PR** (> 1000 reëls): Breek asseblief in kleiner PR's

---

## 💻 Kodering Standaarde

### Go Kode

```go
// ✅ Goed: Duidelike naamgewing, behoorlike fout hantering
func ConnectToExchange(apiKey, secret string) (*Exchange, error) {
    if apiKey == "" || secret == "" {
        return nil, fmt.Errorf("API geloofsbriewe is vereis")
    }

    client, err := createClient(apiKey, secret)
    if err != nil {
        return nil, fmt.Errorf("kon nie kliënt skep nie: %w", err)
    }

    return &Exchange{client: client}, nil
}

// ❌ Sleg: Swak naamgewing, geen fout hantering
func ce(a, s string) *Exchange {
    c := createClient(a, s)
    return &Exchange{client: c}
}
```

**Beste Praktyke:**
- Gebruik betekenisvolle veranderlike name
- Hanteer alle foute eksplisiet
- Voeg kommentaar by vir komplekse logika
- Volg Go idioom en konvensies
- Loop `go fmt` voor committing
- Gebruik `go vet` en `golangci-lint`

### TypeScript/React Kode

```typescript
// ✅ Goed: Tipe-veilig, duidelike naamgewing
interface TraderConfig {
  id: string;
  exchange: 'binance' | 'hyperliquid' | 'aster';
  aiModel: string;
  enabled: boolean;
}

const TraderCard: React.FC<{ trader: TraderConfig }> = (props) => {
  const [running, setRunning] = useState(false);
  const handleStart = () => {
    startTrader(props.trader.id);
    setRunning(true);
  };
  
  return <div>...</div>;
};

// ❌ Sleg: Enige tipe, onduidelike naamgewing
const TC = (props) => {
  const [r, setR] = useState(false);
  const h = () => { startTrader(props.t.id); setR(true); };
  return <div>...</div>;
};
```

**Beste Praktyke:**
- Gebruik TypeScript streng modus
- Definieer koppelvlakke vir alle data strukture
- Vermy `any` tipe
- Gebruik funksionele komponente met hooks
- Volg React beste praktyke
- Loop `npm run lint` voor committing

### Lêer Struktuur

```
NOFX/
├── cmd/               # Hoof toepassings
├── internal/          # Privaat kode
│   ├── exchange/      # Ruil adapters
│   ├── trader/        # Handels logika
│   ├── ai/           # KI integrasies
│   └── api/          # API handelaars
├── pkg/              # Openbare biblioteke
├── web/              # Frontend
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── hooks/
│   │   └── utils/
│   └── public/
└── docs/             # Dokumentasie
```

---

## 📋 Commit Boodskap Riglyne

### Formaat

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Voorbeelde

```
feat(exchange): voeg OKX futures API integrasie by

- Implementeer order plasing en kansellasie
- Voeg balans en posisie onttrekking by
- Ondersteun hefboomfinansiering konfigurasie

Sluit #123
```

```
fix(trader): voorkom duplikaat posisie opening

Die handelaar het veelvuldige posisies in dieselfde rigting
vir dieselfde simbool geopen. Bygevoeg kontrole om hierdie 
gedrag te voorkom.

Herstel #456
```

```
docs: opdateer Docker ontplooiings gids

- Voeg probleemoplossing afdeling by
- Opdateer omgewingsveranderlikes
- Voeg voorbeelde vir algemene scenario's by
```

### Reëls

- Gebruik teenwoordige tyd ("add" nie "added" nie)
- Gebruik gebiedende wijs ("move" nie "moves" nie)
- Eerste reël ≤ 72 karakters
- Verwys na kwessies en PRs
- Verduidelik "wat" en "waarom", nie "hoe" nie

---

## 🔍 Hersieningsproses

### Tydlyn

- **Aanvanklike hersiening:** Binne 2-3 besigheidsdae
- **Opvolg hersienings:** Binne 1-2 besigheidsdae
- **Beloning PRs:** Prioriteit hersiening binne 1 besigheidsdag

### Hersiening Kriterias

Hersieners sal nagaan:

1. **Funksionaliteit**
   - Werk dit soos bedoel?
   - Word randgevalle hanteer?
   - Geen regressie in bestaande kenmerke nie?

2. **Kode Kwaliteit**
   - Volg kodering standaarde?
   - Goed gestruktureer en leesbaar?
   - Behoorlike fout hantering?

3. **Toetsing**
   - Voldoende toets dekking?
   - Toetse slaag in CI?
   - Handmatige toetsing gedokumenteer?

4. **Dokumentasie**
   - Kode kommentaar waar nodig?
   - README/docs opgedateer?
   - API veranderinge gedokumenteer?

5. **Sekuriteit**
   - Geen hardgekodeerde geheime nie?
   - Invoer validering?
   - Geen bekende kwesbaarhede nie?

### Reaksie Op Terugvoer

- Spreek alle hersiening kommentaar aan
- Vra vrae as onduidelik
- Merk gesprekke as opgelos
- Herversoek hersiening na veranderinge

### Goedkeuring en Saamvoeging

- Vereis **1 goedkeuring** van onderhouers
- Alle CI kontroles moet slaag
- Geen onopgeloste gesprekke nie
- Onderhouers sal saamvoeg (squash merge vir klein PRs, merge commit vir kenmerke)

---

## 💰 Beloningsprogram

### Hoe Dit Werk

1. Gaan [oop beloningskwessies](https://github.com/NoFxAiOS/nofx/labels/bounty) na
2. Kommentaar om op te eis (eerste kom, eerste dien)
3. Voltooi werk binne sperdatum
4. Dien PR in met belonings eis afdeling ingevul
5. Kry betaling by saamvoeging

### Riglyne

- Lees [Belonings Gids](../../community/bounty-guide.md)
- Voldoen aan alle aanvaardingskriteria
- Sluit demo video/skermskote in
- Volg alle bydrae riglyne
- Payment besonderhede word privaat bespreek

---

## ❓ Vrae?

- **Algemene vrae:** Sluit aan by ons [Telegram Gemeenskap](https://t.me/nofx_dev_community)
- **Tegniese vrae:** Open 'n [Bespreking](https://github.com/NoFxAiOS/nofx/discussions)
- **Sekuriteit kwessies:** Sien [Sekuriteit Beleid](../../../SECURITY.md)
- **Fout rapporte:** Gebruik [Fout Rapporteer Sjabloon](../../../.github/ISSUE_TEMPLATE/bug_report.md)

---

## 📚 Bykomende Hulpbronne

- [Projek Padkaart](../../roadmap/README.md)
- [Argitektuur Dokumentasie](../../architecture/README.md)
- [Ontplooiings Gids](../../getting-started/docker-deploy.en.md)

---

## 🙏 Dankie!

Jou bydraes maak NOFX beter vir almal. Ons waardeer jou tyd en moeite!

*Hierdie gids is geïnspireer deur die [Open Source Guide](https://opensource.guide/how-to-contribute/).
