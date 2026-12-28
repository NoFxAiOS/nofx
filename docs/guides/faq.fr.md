# Foire Aux Questions (FAQ)

Réponses rapides aux questions courantes. Pour un dépannage détaillé, consultez le [Guide de dépannage](TROUBLESHOOTING.md).

---

## Questions générales

### Qu'est-ce que NOFX ?
NOFX est un bot de trading de cryptomonnaies alimenté par l'IA qui utilise des modèles de langage de grande taille (LLM) pour prendre des décisions de trading sur les marchés à terme.

### Quels échanges sont pris en charge ?
- ✅ Binance Futures
- ✅ Hyperliquid
- 🚧 Davantage d'échanges bientôt disponibles

### NOFX est-il rentable ?
Le trading par IA est **expérimental** et **ne garantit pas** la rentabilité. Commencez toujours avec de petits montants et n'investissez jamais plus que ce que vous pouvez vous permettre de perdre.

### Puis-je exécuter plusieurs traders simultanément ?
Oui ! NOFX prend en charge l'exécution de plusieurs traders avec différentes configurations, modèles d'IA et stratégies de trading.

---

## Configuration et installation

### Quelle est la configuration système requise ?
- **OS** : Linux, macOS ou Windows (Docker recommandé)
- **RAM** : 2 Go minimum, 4 Go recommandés
- **Disque** : 1 Go pour l'application + les logs
- **Réseau** : Connexion internet stable

### Ai-je besoin d'une expérience en programmation ?
Non ! NOFX dispose d'une interface web pour toute la configuration. Cependant, des connaissances de base en ligne de commande aident pour l'installation et le dépannage.

### Comment obtenir des clés API ?
1. **Binance** : Compte → Gestion API → Créer une API → Activer les contrats à terme
2. **Hyperliquid** : Visitez [Hyperliquid App](https://app.hyperliquid.xyz/) → Paramètres API

### Dois-je utiliser un sous-compte ?
**Recommandé** : Oui, utilisez un sous-compte dédié à NOFX pour une meilleure isolation des risques. Cependant, notez que certains sous-comptes ont des restrictions (par exemple, levier maximum de 5x sur Binance).

---

## Questions sur le trading

### Pourquoi mon trader ne passe-t-il aucun ordre ?
Raisons courantes :
- L'IA a décidé d'"attendre" en raison des conditions du marché
- Solde ou marge insuffisant
- Limites de position atteintes (par défaut : max 3 positions)
- Consultez les diagnostics détaillés dans le [Guide de dépannage](TROUBLESHOOTING.md#-ai-always-says-wait--hold)

### À quelle fréquence l'IA prend-elle des décisions ?
Configurable ! Par défaut toutes les **3-5 minutes**. Trop fréquent = surtrading, trop lent = opportunités manquées.

### Puis-je personnaliser la stratégie de trading ?
Oui ! Vous pouvez :
- Ajuster les paramètres de levier
- Modifier le pool de sélection de coins
- Changer les intervalles de décision
- Personnaliser les prompts système (avancé)

### Quel est le nombre maximum de positions simultanées ?
Par défaut : **3 positions**. C'est une limite souple définie dans le prompt de l'IA, pas codée en dur. Voir `decision/engine.go:266`.

---

## Problèmes techniques

### Erreur de mode de position Binance (code=-4061)

**Erreur** : `Order's position side does not match user's setting`

**Solution** : Passez en **Mode Hedge** (双向持仓)
1. Connectez-vous à [Binance Futures](https://www.binance.com/en/futures/BTCUSDT)
2. Cliquez sur **⚙️ Préférences** (en haut à droite)
3. Sélectionnez **Mode de position** → **Mode Hedge**
4. ⚠️ Fermez d'abord toutes les positions

**Pourquoi** : NOFX utilise `PositionSide(LONG/SHORT)` qui nécessite le Mode Hedge.

Voir [Issue #202](https://github.com/NoFxAiOS/nofx/issues/202) et le [Guide de dépannage](TROUBLESHOOTING.md#-only-opening-short-positions-issue-202).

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

### Le frontend affiche "Chargement..." indéfiniment

**Vérification rapide** :
```bash
# Le backend est-il en cours d'exécution ?
curl http://localhost:8080/api/health

# Devrait retourner : {"status":"ok"}
```

Si ce n'est pas le cas, consultez le [Guide de dépannage](TROUBLESHOOTING.md#-frontend-cant-connect-to-backend).

---

### Erreur de base de données verrouillée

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
- **API compatibles OpenAI personnalisées** (peuvent être utilisées pour OpenAI, Claude via proxy, ou d'autres fournisseurs)

### Combien coûtent les appels API ?
Cela dépend de votre modèle et de la fréquence des décisions :
- **DeepSeek** : ~0,10-0,50 $ par jour (1 trader, intervalles de 5 min)
- **Qwen** : ~0,20-0,80 $ par jour
- **API personnalisée** (par exemple, OpenAI GPT-4) : ~2-5 $ par jour

*Estimations basées sur une utilisation typique. Les coûts réels varient selon le fournisseur et l'utilisation.*

### Puis-je utiliser plusieurs modèles d'IA ?
Oui ! Chaque trader peut utiliser un modèle d'IA différent. Vous pouvez même effectuer des tests A/B avec différents modèles.

### L'IA apprend-elle de ses erreurs ?
Oui, dans une certaine mesure. NOFX fournit un retour sur les performances historiques dans chaque prompt de décision, permettant à l'IA d'ajuster sa stratégie.

---

## Données et confidentialité

### Où mes données sont-elles stockées ?
Toutes les données sont stockées **localement** dans PostgreSQL (volume Docker `postgres_data`) plus :
- `decision_logs/` - Enregistrements des décisions de l'IA

### Ma clé API est-elle sécurisée ?
Les clés API sont stockées dans des bases de données locales. Ne partagez jamais vos bases de données ou fichiers `.env`. Nous recommandons d'utiliser des clés API avec des restrictions de liste blanche IP.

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
- Diagnostics étape par étape
- Méthodes de collecte de logs
- Solutions aux erreurs courantes
- Procédures de réinitialisation d'urgence

### Comment signaler un bug ?
1. Consultez d'abord le [Guide de dépannage](TROUBLESHOOTING.md)
2. Recherchez dans les [issues existantes](https://github.com/NoFxAiOS/nofx/issues)
3. Si non trouvé, utilisez notre [Modèle de rapport de bug](../../.github/ISSUE_TEMPLATE/bug_report.md)

### Où puis-je obtenir de l'aide ?
- [GitHub Discussions](https://github.com/NoFxAiOS/nofx/discussions)
- [Communauté Telegram](https://t.me/nofx_dev_community)
- [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

## Contribution

### Puis-je contribuer à NOFX ?
Oui ! Nous accueillons les contributions :
- Corrections de bugs et fonctionnalités
- Améliorations de la documentation
- Traductions
- Consultez le [Guide de contribution](../CONTRIBUTING.md)

### Comment suggérer de nouvelles fonctionnalités ?
Ouvrez une [Demande de fonctionnalité](https://github.com/NoFxAiOS/nofx/issues/new/choose) avec votre idée !

---

**Dernière mise à jour :** 2025-11-02
