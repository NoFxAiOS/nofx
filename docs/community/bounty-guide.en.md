> Translator's note: This is an English translation of the original Chinese document `bounty-guide.md`. Commands, environment variable names, URLs, and reward examples are reproduced unchanged.

# 📝 How to Publish an Integration Task (Bounty) on GitHub

## 🎯 Publishing Steps

### Method 1: Create a GitHub Issue Directly (Recommended)

1. **Visit the project Issues page**
   ```
   https://github.com/NoFxAiOS/nofx/issues
   ```

2. **Click the "New Issue" button**

3. **Select the "Feature Request" template** (if available)

4. **Fill in the Issue content**

#### Hyperliquid Integration Issue:

```markdown
Title: [BOUNTY] Integrate Hyperliquid Exchange Support 🚀

Content: Copy all contents of INTEGRATION_BOUNTY_HYPERLIQUID.md
```

#### Aster Integration Issue:

```markdown
Title: [BOUNTY] Integrate Aster Exchange Support 🚀

Content: Copy all contents of INTEGRATION_BOUNTY_ASTER.md
```

5. **Add Labels**
   - `enhancement` - new feature
   - `bounty` - bounty task
   - `help wanted` - seeking help
   - `good first issue` - suitable for beginners (if applicable)

6. **Click "Submit new issue"**

---

### Method 2: Using GitHub CLI (for command-line users)

```bash
# Install GitHub CLI (if not already installed)
brew install gh  # macOS
# or visit https://cli.github.com/

# Log in
gh auth login

# Create Hyperliquid integration Issue
gh issue create \
  --title "[BOUNTY] Integrate Hyperliquid Exchange Support 🚀" \
  --body-file INTEGRATION_BOUNTY_HYPERLIQUID.md \
  --label "enhancement,bounty,help wanted"

# Create Aster integration Issue
gh issue create \
  --title "[BOUNTY] Integrate Aster Exchange Support 🚀" \
  --body-file INTEGRATION_BOUNTY_ASTER.md \
  --label "enhancement,bounty,help wanted"
```

---

## 💰 Setting the Bounty Amount

### Option 1: State it directly in the GitHub Issue

Write at the beginning of the Issue:
```markdown
## 💰 Bounty Reward
- **$500 USD** for complete Hyperliquid integration
- **Bonus $200** for websocket real-time data support
- **Bonus $100** for comprehensive tests and docs
```

### Option 2: Use a Bounty Platform

**Gitcoin Bounties**
- Website: https://gitcoin.co/
- Supports cryptocurrency payments
- Steps:
  1. Create a Gitcoin account
  2. Click "Post a Bounty"
  3. Link to your GitHub Issue
  4. Set the bounty amount and conditions

**Bountysource**
- Website: https://www.bountysource.com/
- Supports fiat and cryptocurrency
- Steps:
  1. Import the GitHub Issue
  2. Set the bounty amount
  3. Hold funds until completion

**IssueHunt**
- Website: https://issuehunt.io/
- Focused on open-source projects
- Steps:
  1. Connect the GitHub repository
  2. Set a bounty for a specific Issue
  3. Automatically pay contributors upon completion

---

## 📢 Promoting Your Bounty

### 1. Social Media Promotion

**Twitter/X:**
```
🚀 $500 Bounty! 🚀

Looking for devs to integrate Hyperliquid exchange into NOFX AI Trading System

✅ Add perpetual contracts support
✅ Unified API interface
✅ Full testing & docs

Issue: [GitHub link]
Details: [details link]

#Bounty #OpenSource #Crypto #Trading
```

**Telegram:**
- Post in the NOFX developer community: https://t.me/nofx_dev_community
- Share in relevant developer groups

### 2. Developer Communities

**Reddit:**
- r/CryptoCurrency
- r/algotrading
- r/opensource
- r/forhire

**Discord:**
- Relevant cryptocurrency trading communities
- Developer channels

### 3. Developer Platforms

**Dev.to / Hashnode:**
Write a blog post:
- Introduce the project
- Explain the integration requirements
- Showcase the bounty reward
- Link to the GitHub Issue

---

## 📋 Issue Management Best Practices

### 1. Respond Promptly
- Reply to all questions within 24 hours
- Provide clear technical guidance
- Encourage potential contributors

### 2. Update Progress
Regularly update the Issue with:
- Current progress
- Existing contributors
- Remaining work
- Deadline (if any)

### 3. Set Milestones
```markdown
## 📅 Milestones

**Phase 1 (Week 1-2):** API Wrapper
- [ ] Basic API integration
- [ ] Account & position fetching

**Phase 2 (Week 3):** Trading Functions
- [ ] Order execution
- [ ] Position management

**Phase 3 (Week 4):** Testing & Docs
- [ ] Comprehensive tests
- [ ] Documentation updates
```

### 4. Review PRs
When someone submits a Pull Request:
- Conduct code review promptly
- Provide constructive feedback
- Test whether functionality works
- Pay the bounty promptly after merging

---

## ⚠️ Notes

### Legal & Compliance
- ✅ Clearly state this is an open-source contribution, not an employment relationship
- ✅ Ensure contributors agree to the AGPL-3.0 License
- ✅ Retain final merge decision rights

### Fund Management
- ✅ Use escrow services (Gitcoin, Bountysource)
- ✅ Clearly state payment conditions in the Issue
- ✅ Pay promptly after completion

### Quality Control
- ✅ Require code review
- ✅ Must have test coverage
- ✅ Must update documentation
- ✅ Must not break existing functionality

---

## 📞 Need Help?

- **GitHub Issues**: https://github.com/NoFxAiOS/nofx/issues
- **Telegram**: https://t.me/nofx_dev_community
- **Twitter/X**: [@Web3Tinkle](https://x.com/Web3Tinkle)

---

**Good luck recruiting excellent developers!** 🎉
