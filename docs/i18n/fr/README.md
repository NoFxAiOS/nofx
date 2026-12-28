<p align="center">
  <img src="../../assets/nofx-banner.svg" alt="nofx — L'intelligence qui trade. Un système de trading ouvert que vous exécutez vous-même." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">Commencer</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#community">Communauté</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="GitHub stars"></a>
  <a href="../../../LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="License: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="Telegram community"></a>
</p>

<p align="center">
  <a href="../../../README.md">English</a> ·
  <a href="../zh-CN/README.md">中文</a> ·
  <a href="../ja/README.md">日本語</a> ·
  <a href="../ko/README.md">한국어</a> ·
  <a href="../ru/README.md">Русский</a> ·
  <a href="../uk/README.md">Українська</a> ·
  <a href="../vi/README.md">Tiếng Việt</a> ·
  <a href="README.md">Français</a>
</p>

NOFX est un système de trading open-source que vous exécutez sur votre propre machine. Utilisez **Frontier** pour élaborer un trade avec l'IA, comparer les entrées sur un graphique et approuver vous-même l'ordre. Utilisez **Autopilot** pour exécuter une stratégie en continu. Les deux utilisent vos modèles et comptes d'échange configurés.

Développé avec [Vergex](https://vergex.trade). Accès à l'IA et aux données via [Claw402](https://claw402.ai).

<a id="run-locally"></a>

## Exécution locale

**Installation en une ligne — Linux / macOS**

Installez et démarrez Docker avec Compose, puis exécutez :

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Ouvrez **http://127.0.0.1:3000** dans votre navigateur de bureau.

L'installateur génère les clés d'environnement manquantes et démarre NOFX en utilisant les images Docker publiées. Aucune configuration Go ou Node.js n'est nécessaire. Continuez avec [votre première session](#your-first-session), ou consultez [les builds source et autres options](#source-builds-and-other-options).

## Frontier

Un graphique, une conversation et un trade que vous pouvez inspecter avant de le placer.

1. **Choisissez un marché.** Parcourez les instruments à fort volume, recherchez les symboles natifs des échanges ou utilisez la liste Binance AI500. Les marchés liés aux actions apparaissent lorsque la plateforme les prend en charge.
2. **Comparez les modes d'entrée.** Demandez des plans market, limit, ladder pondéré et TWAP. Consultez les prix d'entrée, stop loss, objectifs, levier, valeur de position et marge estimée ensemble.
3. **Vérifiez et tradez.** Sélectionnez un plan pour focaliser le graphique. Vérifiez le compte actuel et les détails de l'ordre, puis approuvez explicitement l'exécution.
4. **Gérez la position.** Vérifiez les positions en direct et les ordres d'échange sous le graphique, avec des contrôles pour les entrées manuelles et la fermeture des positions.

Frontier prend en charge **Binance USDT perpetuals, Hyperliquid, OKX et Bitget**. Vous pouvez parcourir les marchés publics avant de connecter un compte d'exécution ; le trading nécessite un compte correspondant. La génération d'un plan ne soumet pas d'ordre.

| Entrée | Fonctionnement |
| :----- | :------------- |
| **Market** | Entrez au prix du marché disponible après approbation ; l'entrée affichée est une estimation. |
| **Limit** | Soumettez une entrée à un prix choisi. |
| **Ladder** | Répartissez la position sur des niveaux de prix pondérés. |
| **TWAP** | Libérez une séquence finie d'ordres dans le temps, dans les limites de prix approuvées. |

Les ordres limit et les tranches planifiées peuvent rester non exécutés. [Détails d'exécution et récupération](../../features/trade-planning.md).

## Autopilot

Pour les stratégies que vous souhaitez exécuter en continu, configurez un trader avec un modèle, un compte d'échange et une stratégie. Autopilot lit le marché, prend des décisions et achemine les ordres via le runtime d'échange NOFX. Le Dashboard affiche les positions, les performances et l'historique des décisions.

**Frontier nécessite une approbation pour chaque trade. Autopilot peut placer des ordres pendant son exécution.** Démarrer ou arrêter Autopilot est une action distincte.

| Espace de travail | Ce que vous y faites |
| :---------------- | :------------------- |
| **Config** | Connectez les modèles, approvisionnez le wallet IA et gérez les comptes de trading. |
| **Frontier** | Explorez les marchés, comparez les plans d'entrée et placez des ordres vérifiés. |
| **Dashboard** | Suivez vos traders en cours, positions et historique des décisions. |
| **Strategy** | Configurez la sélection de marchés, indicateurs, taille et instructions de trading. |
| **Leaderboard** | Comparez les performances des traders publiées. |

<a id="your-first-session"></a>

## Votre première session

1. **Créez votre compte local.** Connectez-vous à l'instance que vous venez de démarrer.
2. **Configurez l'IA dans Config.** Choisissez un modèle. Avec Claw402, créez ou importez un wallet de frais IA, sauvegardez sa clé privée et approvisionnez son adresse avec **USDC sur Base**. Ce solde paie les requêtes de modèle et de données payantes.
3. **Ajoutez un compte de trading.** Connectez l'échange que vous souhaitez utiliser. Vérifiez ses capitaux propres et solde disponible. Les fonds de trading restent séparés de votre wallet de frais IA.
4. **Ouvrez Frontier.** Sélectionnez l'échange, le compte et le marché. Générez des plans, comparez-les sur le graphique et vérifiez un ordre lorsque vous êtes prêt.

Pour le trading continu, configurez et démarrez Autopilot séparément.

### Mise à jour d'une installation par installateur

Après avoir arrêté les traders Autopilot actifs et vérifié toute exécution Frontier en cours, exécutez ces commandes depuis votre répertoire d'installation (par défaut `~/nofx`) :

```bash
docker compose pull
docker compose up -d
```

Conservez `.env` et le répertoire `data/` lors de la mise à niveau ; ils contiennent la configuration, le matériel de chiffrement et l'état de l'application sauvegardé.

Après le redémarrage, vérifiez les positions et ordres sur l'échange, réconciliez les enregistrements d'exécution en attente avant de trader. Arrêter le processus ne ferme pas les positions.

<a id="source-builds-and-other-options"></a>

## Builds source et autres options

<details>
<summary>Développeurs : build et mise à jour depuis les sources</summary>

Pour développer NOFX ou essayer les changements avant qu'ils n'atteignent les images publiées. Installez Git et Docker avec Compose, puis démarrez Docker.

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

Le script de démarrage crée `.env` si nécessaire et génère les clés de chiffrement manquantes. Si vous avez cloné sans sous-modules, exécutez `git submodule update --init web/vendor/charting` avant le build. Le matériel de charting TradingView est soumis à ses licences respectives. Voir [l'intégration du charting](../../features/trade-planning.md#harness-chart-and-plugins).

Pour mettre à jour une installation depuis les sources, arrêtez les traders Autopilot actifs, vérifiez toute exécution Frontier en cours, puis exécutez :

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Déploiement Windows, Railway et environnements distants</summary>

**Windows**

Installez Docker Desktop et un environnement Bash comme WSL2, puis exécutez la commande d'installation en une ligne ci-dessus.

**Railway**

[![Déployer sur Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**Environnements distants**

L'installateur utilise la configuration Compose production et expose les ports sur toutes les interfaces réseau de l'hôte par défaut. La configuration Compose source lie le frontend et l'API à `127.0.0.1` par défaut. Avant d'exposer une instance distante, configurez les liaisons et un proxy HTTPS authentifié.

</details>

<details>
<summary>Développement sans Docker</summary>

Utilisez Go tel que spécifié dans [go.mod](../../../go.mod), Node.js 24 (identique au build Docker frontend) et TA-Lib. Initialisez le sous-module de charting avant de démarrer le frontend, et configurez l'environnement en suivant [.env.example](../../../.env.example).

```bash
# Backend
go build -o nofx .
./nofx

# Frontend (dans un autre terminal)
cd web
npm install
npm run build
npm run dev
```

</details>

## Configuration

NOFX lit la configuration depuis les variables d'environnement. L'installateur crée `.env` pour vous. Pour une configuration manuelle, copiez `.env.example` vers `.env` et modifiez les valeurs.

| Clé | Description | Défaut |
| :-- | :---------- | :----- |
| `NOFX_BACKEND_PORT` | Port d'écoute de l'API | `8080` |
| `NOFX_FRONTEND_PORT` | Port d'écoute du frontend | `3000` |
| `NOFX_DATA_DIR` | Répertoire pour les données persistantes | `./data` |
| `NOFX_ENCRYPTION_KEY` | Clé pour chiffrer les identifiants d'échange | générée |
| `NOFX_JWT_SECRET` | Secret pour signer les tokens de session | généré |

Voir [.env.example](../../../.env.example) pour toutes les variables disponibles.

## Guides de démarrage rapide

| Guide | Contenu |
| :---- | :------ |
| [API Binance](../../getting-started/binance-api.md) | Configurer les clés API Binance Futures |
| [API Hyperliquid](../../getting-started/hyperliquid-agent-wallet.md) | Configurer le wallet agent Hyperliquid |
| [API OKX](../../getting-started/okx-api.md) | Configurer les clés API OKX |
| [API personnalisée](../../getting-started/custom-api.en.md) | Connecter d'autres fournisseurs compatibles OpenAI |
| [HTTPS](../../getting-started/https.md) | Configurer HTTPS pour l'accès distant |

## Exchanges pris en charge

| Exchange | Statut | Inscription |
| :------- | :----: | :---------- |
| <img src="../../../web/public/exchange-icons/binance.svg" width="20" height="20" style="vertical-align: middle;"/> **Binance**         |   ✅   | [Inscription](https://accounts.binance.com/register?ref=TMAW9XS5)                    |
| <img src="../../../web/public/exchange-icons/hyperliquid.svg" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** |   ✅   | [Inscription](https://app.hyperliquid.xyz/join/NOFX)                                |
| <img src="../../../web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX**             |   ✅   | [Inscription](https://www.okx.com/join/NOFX)                                        |
| <img src="../../../web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget**        |   ✅   | [Inscription](https://www.bitget.com/express/register?ref_code=nofx)                |
| <img src="../../../web/public/exchange-icons/bybit.svg" width="20" height="20" style="vertical-align: middle;"/> **Bybit**          |   ✅   | [Inscription](https://www.bybit.com/invite?ref=NOFX)                                |
| <img src="../../../web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin**         |   ✅   | [Inscription](https://www.kucoin.com/r/broker/CXEV7XKK)                                |
| <img src="../../../web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate**             |   ✅   | [Inscription](https://www.gatenode.xyz/share/VQBGUAxY)                                 |
| <img src="../../../web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster**           |   ✅   | [Inscription](https://www.asterdex.com/en/referral/fdfc0e)                             |
| <img src="../../../web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter**       |   ✅   | [Inscription](https://app.lighter.xyz/?referral=68151432)                              |

## À propos de l'exécution des ordres

Les décisions de plan et de stratégie s'exécutent via les adaptateurs d'échange NOFX existants. Les prompts du modèle ne contiennent jamais la clé privée du wallet ni les identifiants d'échange.

- **Ordres vérifiables avant approbation.** Frontier affiche le compte, la taille de l'ordre, les détails d'entrée et de sortie. Autopilot suit sa stratégie configurée et les limites d'exécution.
- **Dimensionnement conscient du compte.** Frontier utilise le levier sélectionné et la marge disponible actuelle, avec les coûts d'exécution réservés. Les limites de quantité, taille de tick et de la plateforme s'appliquent toujours.
- **Sorties côté échange.** Le runtime place les ordres stop-loss et take-profit pris en charge lorsque les remplissages sont observés. L'entrée et la protection ne sont pas atomiques ; inspectez l'échange si la protection échoue.
- **Réconciliation des ordres.** Les résultats de soumission incertains sont vérifiés auprès de l'échange plutôt que resoumis aveuglément. Les exécutions non résolues peuvent mettre en pause les entrées suivantes.
- **Configuration locale.** Les identifiants d'échange sont stockés chiffrés par le serveur NOFX. Votre installation détient également le matériel de signature, donc protégez ses fichiers et sauvegardes.

## Architecture

```text
Navigateur de bureau
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Frontier planning         Autopilot
  Vérification et approbation  Boucle de stratégie
       └────────────┬────────────┘
              Exécution partagée
              Adaptateurs d'échange
                    │
             Vos comptes de trading

Modèles et données payantes : clients fournisseurs NOFX · Claw402
Stockage : configuration locale, plans et enregistrements d'exécution
```

<details>
<summary>Présentation de l'interface antérieure</summary>

Cette vidéo montre une version antérieure de l'interface. La navigation et le design visuel ont changé depuis.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Assets de marque

- [Logo — SVG](../../../web/public/icons/nofx-flow.svg)
- [Avatar GitHub — PNG, 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [Avatar GitHub — source SVG](../../../web/public/brand/nofx-avatar.svg)
- [Bannière README — SVG](../../assets/nofx-banner.svg)

## Documentation

| Guide | Contenu |
| :---- | :------ |
| [Frontier](../../features/trade-planning.md) | Planification, exécution en direct, données et récupération |
| [Démarrage](../../getting-started/README.md) | Déploiement et guides API des échanges |
| [Architecture](../../architecture/README.md) | Conception du système et index des modules |
| [Module de stratégie](../../architecture/STRATEGY_MODULE.md) | Sélection de coins, prompts IA et exécution |
| [FAQ](../../guides/faq.fr.md) | Questions fréquentes |
| [Dépannage](../../guides/TROUBLESHOOTING.md) | Diagnostic des problèmes courants |

## Communauté


[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Dashboard en direct](https://vergex.trade/explore)

## Contribution

Le code, la documentation, les traductions et les rapports de bugs sont les bienvenus — consultez le [Guide de contribution](../../../CONTRIBUTING.md), le [Code de conduite](../../../CODE_OF_CONDUCT.md) et la [Politique de sécurité](../../../SECURITY.md).

NOFX suit les contributions significatives et a l'intention de récompenser les contributeurs à mesure que l'écosystème se développe. Les issues prioritaires ont un poids plus élevé.

| Contribution      | Poids |
| :---------------- | :----: |
| PRs d'issues épinglées  | ★★★★★★ |
| Code (PRs fusionnées) | ★★★★★  |
| Corrections de bugs         |  ★★★★  |
| Idées de fonctionnalités     |  ★★★   |
| Rapports de bugs       |   ★★   |
| Documentation     |   ★★   |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributeurs"/>
</a>

## Sponsors

<a href="https://github.com/pjl914335852-ux"><img src="https://github.com/pjl914335852-ux.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cat9999aaa"><img src="https://github.com/cat9999aaa.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/1733055465"><img src="https://github.com/1733055465.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/kolal2020"><img src="https://github.com/kolal2020.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/CyberFFarm"><img src="https://github.com/CyberFFarm.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/vip3001003"><img src="https://github.com/vip3001003.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/mrtluh"><img src="https://github.com/mrtluh.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cpcp1117-source"><img src="https://github.com/cpcp1117-source.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/match-007"><img src="https://github.com/match-007.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/leiwuhen1715"><img src="https://github.com/leiwuhen1715.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/SHAOXIA1991"><img src="https://github.com/SHAOXIA1991.png" width="50" height="50" style="border-radius:50%"/></a>

[Devenir sponsor](https://github.com/sponsors/NoFxAiOS)

<br/>

Si NOFX vous est utile, une étoile aide d'autres traders à le trouver.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## Licence

[AGPL-3.0](../../../LICENSE)

<sub>Le trading automatisé comporte des risques substantiels. Les stratégies basées sur l'IA sont expérimentales et peuvent perdre de l'argent. Dimensionnez les positions de manière appropriée, comprenez chaque plateforme et ne tradez jamais avec des fonds que vous ne pouvez pas vous permettre de perdre. [Avertissement complet](../../../DISCLAIMER.md).</sub>
