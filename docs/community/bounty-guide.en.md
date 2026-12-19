# 📝 How to Publish a GitHub Bounty

> **Translator's note:** This is an English translation of [`bounty-guide.md`](bounty-guide.md) (the original, in Chinese). Structure, headings, code blocks and URLs are unchanged from the source — please update both files when one changes.

## 🎯 Publishing Steps

### Method 1: Create a GitHub Issue Directly (Recommended)

1. **Visit the project's Issues page**
   ```
   https://github.com/NoFxAiOS/nofx/issues
   ```

2. **Click the "New Issue" button**

3. **Choose the "Feature Request" template** (if available)

4. **Fill in the issue content**

#### Hyperliquid Integration Issue:

```markdown
Title: [BOUNTY] Integrate Hyperliquid Exchange Support 🚀

Content: Copy the full contents of INTEGRATION_BOUNTY_HYPERLIQUID.md
```

#### Aster Integration Issue:

```markdown
Title: [BOUNTY] Integrate Aster Exchange Support 🚀

Content: Copy the full contents of INTEGRATION_BOUNTY_ASTER.md
```

5. **Add labels**
   - `enhancement` - New feature
   - `bounty` - Bounty task
   - `help wanted` - Looking for help
   - `good first issue` - Good for newcomers (if applicable)

6. **Click "Submit new issue"**

---

### Method 2: Use the GitHub CLI (for Command-Line Users)

```bash
# Install GitHub CLI (if not already installed)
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

## 💰 Setting the Bounty Reward

### Option 1: State It Directly in the GitHub Issue
Write it at the top of the issue:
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
  3. Link to your GitHub issue
  4. Set the reward amount and conditions

**Bountysource**
- Website: https://www.bountysource.com/
- Supports both fiat and cryptocurrency
- Steps:
  1. Import the GitHub issue
  2. Set the bounty amount
  3. Escrow the funds until completion

**IssueHunt**
- Website: https://issuehunt.io/
- Focused on open-source projects
- Steps:
  1. Connect your GitHub repository
  2. Set a bounty for a specific issue
  3. Contributors are paid automatically once it's done

---

## 📢 Promoting Your Bounty

### 1. Social Media Announcements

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
- Post it in the NOFX developer community: https://t.me/nofx_dev_community
- Share it in relevant developer groups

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
Write a blog post that:
- Introduces the project
- Explains the integration requirements
- Showcases the bounty reward
- Links to the GitHub issue

---

## 📋 Issue Management Best Practices

### 1. Respond Promptly
- Reply to all questions within 24 hours
- Provide clear technical guidance
- Encourage potential contributors

### 2. Update Progress
Update the issue regularly with:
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
When someone submits a pull request:
- Review the code promptly
- Provide constructive feedback
- Test that the feature works correctly
- Pay the bounty promptly after merging

---

## ⚠️ Notes

### Legal & Compliance
- ✅ Clearly state this is an open-source contribution, not an employment relationship
- ✅ Make sure contributors agree to the AGPL-3.0 License
- ✅ Retain final say over merge decisions

### Fund Management
- ✅ Use an escrow service (Gitcoin, Bountysource)
- ✅ State payment conditions clearly in the issue
- ✅ Pay promptly after completion

### Quality Control
- ✅ Require code review
- ✅ Require test coverage
- ✅ Require documentation updates
- ✅ Must not break existing functionality

---

## 📞 Need Help?

- **GitHub Issues**: https://github.com/NoFxAiOS/nofx/issues
- **Telegram**: https://t.me/nofx_dev_community
- **Twitter/X**: [@Web3Tinkle](https://x.com/Web3Tinkle)

---

**Good luck recruiting great developers!** 🎉
