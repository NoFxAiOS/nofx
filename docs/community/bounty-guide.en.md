# 📝 How to Publish Integration Tasks (Bounties) on GitHub

> Translator's note: this is the English translation of [bounty-guide.md](bounty-guide.md). Structure, code blocks, URLs, and reward examples match the Chinese source; please update both files when the process changes.

## 🎯 Publishing steps

### Method 1: Create a GitHub Issue directly (recommended)

1. **Visit the project's Issues page**
   ```
   https://github.com/NoFxAiOS/nofx/issues
   ```

2. **Click the "New Issue" button**

3. **Select the "Feature Request" template** (if available)

4. **Fill in the issue content**

#### Hyperliquid integration issue:

```markdown
Title: [BOUNTY] Integrate Hyperliquid Exchange Support 🚀

Content: copy the full contents of INTEGRATION_BOUNTY_HYPERLIQUID.md
```

#### Aster integration issue:

```markdown
Title: [BOUNTY] Integrate Aster Exchange Support 🚀

Content: copy the full contents of INTEGRATION_BOUNTY_ASTER.md
```

5. **Add labels**
   - `enhancement` - new feature
   - `bounty` - bounty task
   - `help wanted` - help wanted
   - `good first issue` - suitable for newcomers (if applicable)

6. **Click "Submit new issue"**

---

### Method 2: Use the GitHub CLI (for command-line users)

```bash
# Install the GitHub CLI (if not already installed)
brew install gh  # macOS
# or visit https://cli.github.com/

# Log in
gh auth login

# Create the Hyperliquid integration issue
gh issue create \
  --title "[BOUNTY] Integrate Hyperliquid Exchange Support 🚀" \
  --body-file INTEGRATION_BOUNTY_HYPERLIQUID.md \
  --label "enhancement,bounty,help wanted"

# Create the Aster integration issue
gh issue create \
  --title "[BOUNTY] Integrate Aster Exchange Support 🚀" \
  --body-file INTEGRATION_BOUNTY_ASTER.md \
  --label "enhancement,bounty,help wanted"
```

---

## 💰 Setting the bounty amount

### Option 1: State it directly in the GitHub Issue

Write at the top of the issue:
```markdown
## 💰 Bounty Reward
- **$500 USD** for complete Hyperliquid integration
- **Bonus $200** for websocket real-time data support
- **Bonus $100** for comprehensive tests and docs
```

### Option 2: Use a bounty platform

**Gitcoin Bounties**
- Website: https://gitcoin.co/
- Supports crypto payments
- Steps:
  1. Create a Gitcoin account
  2. Click "Post a Bounty"
  3. Link your GitHub Issue
  4. Set the amount and conditions

**Bountysource**
- Website: https://www.bountysource.com/
- Supports fiat and crypto
- Steps:
  1. Import the GitHub Issue
  2. Set the bounty amount
  3. Funds are held in escrow until completion

**IssueHunt**
- Website: https://issuehunt.io/
- Focused on open-source projects
- Steps:
  1. Connect the GitHub repository
  2. Set a bounty for a specific issue
  3. Automatic payment when the contributor completes it

---

## 📢 Promoting your bounty

### 1. Social media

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

### 2. Developer communities

**Reddit:**
- r/CryptoCurrency
- r/algotrading
- r/opensource
- r/forhire

**Discord:**
- Related crypto trading communities
- Developer channels

### 3. Developer platforms

**Dev.to / Hashnode:**
Write a blog post:
- Introduce the project
- Explain the integration requirements
- Show the bounty reward
- Link to the GitHub Issue

---

## 📋 Issue management best practices

### 1. Reply promptly
- Reply to all questions within 24 hours
- Provide clear technical guidance
- Encourage potential contributors

### 2. Post progress updates
Update the issue regularly with:
- Current progress
- Contributors so far
- Remaining work
- Deadline (if any)

### 3. Set milestones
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
- Review the code quickly
- Give constructive feedback
- Test that the feature works
- Pay the bounty promptly after merging

---

## ⚠️ Things to keep in mind

### Legal & compliance
- ✅ Make clear this is an open-source contribution, not an employment relationship
- ✅ Make sure contributors agree to the AGPL-3.0 License
- ✅ Keep the final merge decision

### Funds management
- ✅ Use an escrow service (Gitcoin, Bountysource)
- ✅ State the payment conditions clearly in the Issue
- ✅ Pay promptly on completion

### Quality control
- ✅ Require code review
- ✅ Test coverage is required
- ✅ Documentation updates are required
- ✅ Do not break existing features

---

## 📞 Need help?

- **GitHub Issues**: https://github.com/NoFxAiOS/nofx/issues
- **Telegram**: https://t.me/nofx_dev_community
- **Twitter/X**: [@Web3Tinkle](https://x.com/Web3Tinkle)

---

**Good luck recruiting great developers!** 🎉
