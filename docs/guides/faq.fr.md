# Foire Aux Questions (FAQ)

Réponses rapides aux questions courantes. Pour un dépannage détaillé, consultez le [Guide de dépannage](TROUBLESHOOTING.md).

---

## Questions générales

### Qu'est-ce que NOFX ?
NOFX est un bot de trading de cryptomonnaies alimenté par l'IA qui utilise des grands modèles de langage (LLM) pour prendre des décisions de trading sur les marchés à terme.

### Quels exchanges sont pris en charge ?
- ✅ Binance Futures
- ✅ Hyperliquid
- 🚧 D'autres exchanges à venir

### NOFX est-il rentable ?
Le trading par IA est **expérimental** et **rien ne garantit** qu'il soit rentable. Commencez toujours avec de petites sommes et n'investissez jamais plus que ce que vous pouvez vous permettre de perdre.

### Puis-je exécuter plusieurs traders simultanément ?
Oui ! NOFX permet d'exécuter plusieurs traders avec différentes configurations, modèles d'IA et stratégies de trading.

---

## Configuration et installation

### Quelles sont les configuration requises ?
- **OS** : Linux, macOS ou Windows (Docker recommandé)
- **RAM** : 2 Go minimum, 4 Go recommandés
- **Disque** : 1 Go pour l'application + les logs
- **Réseau** : Connexion Internet stable

### Ai-je besoin d'expérience en programmation ?
Non ! NOFX dispose d'une interface web pour toute la configuration. Cependant, des connaissances de base en ligne de commande facilitent l'installation et le dépannage.

### Comment obtenir des clés API ?
1. **Binance** : Compte → Gestion des API → Créer une API → Activer Futures
2. **Hyperliquid** : Visitez l'application [Hyperliquid App](https://app.hyperliquid.xyz/) → Paramètres API

### Dois-je utiliser un sous-compte ?
**Recommandé** : Oui, utilisez un sous-compte dédié à NOFX pour une meilleure isolation des risques. Veuillez toutefois noter que certains sous-comptes ont des restrictions (par ex., un effet de levier max de 5x sur Binance).

---

## Questions sur le trading

### Pourquoi mon trader n'effectue-t-il aucun trade ?
Raisons courantes :
- L'IA a décidé d'« attendre » en raison des conditions du marché
- Solde ou marge insuffisant
- Limites de position atteintes (par défaut : max 3 positions)
- Voir les diagnostics détaillés dans le [Guide de dépannage](TROUBLESHOOTING.md#-ai-always-says-wait--hold)

### À quelle fréquence l'IA prend-elle des décisions ?
C'est configurable ! Par défaut, c'est toutes les **3 à 5 minutes**. Trop fréquent = surtrading, trop lent = opportunités manquées.

### Puis-je personnaliser la stratégie de trading ?
Oui ! Vous pouvez :
- Ajuster les paramètres de levier
- Modifier le pool de sélection des cryptos
- Changer les intervalles de décision
- Personnaliser les invites système (avancé)

### Quel est le nombre maximum de positions simultanées ?
Par défaut : **3 positions**. Il s'agit d'une limite indicative définie dans l'invite de l'IA, et non codée en dur. Voir `decision/engine.go:266`.

---

## Problèmes techniques

### Erreur de mode de position Binance (code=-4061)

**Erreur** : `Order's position side does not match user's setting`

**Solution** : Passez en **Mode de couverture (Hedge Mode)** (双向持仓)
1. Connectez-vous à [Binance Futures](https://www.binance.com/en/futures/BTCUSDT)
2. Cliquez sur **⚙️ Préférences** (en haut à droite)
3. Sélectionnez **Mode de position** → **Mode de couverture**
4. ⚠️ Fermez d'abord toutes les positions

**Pourquoi** : NOFX utilise `PositionSide(LONG/SHORT)` ce qui nécessite le Mode de couverture.

Voir l'[Issue #202](https://github.com/NoFxAiOS/nofx/issues/202) et le [Guide de dépannage](TROUBLESHOOTING.md#-only-opening-short-positions-issue-202).

---

### Le backend ne démarre pas / Port déjà utilisé

**Solution** :
```bash
# Vérifier ce qui utilise le port 8080
lsof -i :8080

# Changer le port dans .env
NOFX_BACKEND_PORT=8081
```

---

### L'interface web affiche « Chargement... » indéfiniment

**Vérification rapide** :
```bash
# Le backend est-il en cours d'exécution ?
curl http://localhost:8080/api/health

# Devrait retourner : {"status":"ok"}
```

Si ce n'est pas le cas, consultez le [Guide de dépannage](TROUBLESHOOTING.md#-frontend-cant-connect-to-backend).

---

### Erreur de verrouillage de la base de données (Database locked)

**Solution** :
```bash
# Arrêter tous les processus NOFX
docker compose down
# OU
pkill nofx

# Redémarrer
docker compose up -d
```

---

## Questions sur l'IA et les modèles

### Quels modèles d'IA sont pris en charge ?
- **DeepSeek** (recommandé pour le rapport coût/performance)
- **Qwen** (Alibaba Cloud Tongyi Qianwen)
- **APIs personnalisées compatibles OpenAI** (peuvent être utilisées pour OpenAI, Claude via proxy, ou d'autres fournisseurs)

### Combien coûtent les appels API ?
Cela dépend de votre modèle et de la fréquence des décisions :
- **DeepSeek** : ~$0,10-0,50 par jour (1 trader, intervalles de 5 min)
- **Qwen** : ~$0,20-0,80 par jour
- **API personnalisée** (ex. : OpenAI GPT-4) : ~$2-5 par jour

*Estimations basées sur une utilisation typique. Les coûts réels varient selon le fournisseur et l'utilisation.*

### Puis-je utiliser plusieurs modèles d'IA ?
Oui ! Chaque trader peut utiliser un modèle d'IA différent. Vous pouvez même faire des tests A/B de différents modèles.

### L'IA apprend-elle de ses erreurs ?
Oui, dans une certaine mesure. NOFX fournit des retours sur les performances historiques dans chaque invite de décision, permettant à l'IA d'ajuster sa stratégie.

---

## Données et confidentialité

### Où mes données sont-elles stockées ?
Toutes les données sont stockées **localement** dans PostgreSQL (volume Docker `postgres_data`) plus :
- `decision_logs/` - Enregistrements des décisions de l'IA

### Ma clé API est-elle sécurisée ?
Les clés API sont stockées dans des bases de données locales. Ne partagez jamais vos bases de données ou vos fichiers `.env`. Nous recommandons d'utiliser des clés API avec des restrictions de liste blanche IP.

### Puis-je exporter mon historique de trading ?
Oui ! Utilisez `pg_dump` ou `psql` pour exporter les données :
```bash
docker compose exec postgres \
  psql -U nofx -d nofx -c "SELECT * FROM trades;"
```

---

## Dépannage

### Où puis-je trouver un dépannage détaillé ?
Consultez le [Guide de dépannage](TROUBLESHOOTING.md) complet pour :
- Des diagnostics étape par étape
- Des méthodes de collecte de logs
- Des solutions aux erreurs courantes
- Des procédures de réinitialisation d'urgence

### Comment signaler un bug ?
1. Consultez d'abord le [Guide de dépannage](TROUBLESHOOTING.md)
2. Recherchez dans les [issues existantes](https://github.com/NoFxAiOS/nofx/issues)
3. Si vous ne trouvez rien, utilisez notre [Modèle de rapport de bug](../../.github/ISSUE_TEMPLATE/bug_report.md)

### Où puis-je obtenir de l'aide ?
- [Discussions GitHub](https://github.com/NoFxAiOS/nofx/discussions)
- [Communauté Telegram](https://t.me/nofx_dev_community)
- [Issues GitHub](https://github.com/NoFxAiOS/nofx/issues)

---

## Contribution

### Puis-je contribuer à NOFX ?
Oui ! Nous accueillons les contributions :
- Corrections de bugs et nouvelles fonctionnalités
- Améliorations de la documentation
- Traductions
- Voir le [Guide de contribution](../CONTRIBUTING.md)

### Comment suggérer de nouvelles fonctionnalités ?
Ouvrez une [Feature Request](https://github.com/NoFxAiOS/nofx/issues/new/choose) avec votre idée !

---

**Dernière mise à jour :** 2025-11-02
