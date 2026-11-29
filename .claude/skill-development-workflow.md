# Skill: Perla V2 Development Workflow

**When to use:** Every time you request a new feature or bug fix for the Perla V2 project.

**What this skill does:** Guides the complete development process from issue creation through merge, with full time tracking and Hebrew Cucumber testing.

---

## 🇮🇱 HEBREW LANGUAGE REQUIREMENT

**ALL GitHub content MUST be in Hebrew (עברית):**
- ✅ Issue titles: `תכונה: שירות הזדהות`
- ✅ Issue descriptions: Full Hebrew text
- ✅ PR titles: `תכונה: יישום שירות הזדהות`
- ✅ PR descriptions: Full Hebrew text
- ✅ Issue comments: Full Hebrew text
- ✅ Cucumber tests: 100% Hebrew (עברית)
- ✅ Commit messages: Recommended in Hebrew

**Example:**
```
Issue Title: תכונה: שירות הזדהות מרכזי עם JWT
PR Title: תכונה: יישום שירות הזדהות מרכזי עם JWT
```

---

## Complete Workflow Steps

### 1️⃣ Issue & Planning (5-10 minutes)
- **Create GitHub issue** with full description
- **Analyze the problem** and propose solution approach
- **Plan testing strategy** including:
  - What to test (happy path, errors, edge cases)
  - How to test (manual + automated)
  - Performance considerations
- **Estimate time** (development + testing)

**GitHub Issue Template:**
```
## Description
[Problem and context]

## Acceptance Criteria
- [ ] Requirement 1
- [ ] Requirement 2
- [ ] Requirement 3

## Solution Approach
[Technical approach and reasoning]

## Testing Strategy
- Manual: [Steps]
- Automated: [Cucumber scenarios]
- Edge Cases: [What to test]
```

---

### 2️⃣ Setup & Development (Variable)
- **Create feature branch** from main: `git checkout -b feature/ISSUE-NUMBER-description`
- **Record start time** for time tracking
- **Develop the feature** following Go conventions
- **Keep code clean:** Clear naming, minimal comments (WHY not WHAT), proper error handling
- **Record dev completion time**

**Branch Naming:**
- Features: `feature/{number}-{kebab-case}`
- Bugs: `fix/{number}-{kebab-case}`
- Hotfixes: `hotfix/{number}-{kebab-case}`

---

### 3️⃣ Hebrew Cucumber Testing (Critical!)
**All features MUST have Hebrew Cucumber tests.**

- **Create feature file** at `features/{service}/{feature-name}.feature`
- **Write scenarios in Hebrew** (Gherkin format: בהינתן, כאשר, אזי)
- **Cover:**
  - Happy path (main functionality)
  - Error cases (validation, error handling)
  - Edge cases (boundary conditions)
  - At least 3 scenarios minimum

**Example Hebrew Test:**
```gherkin
# language: he
תכונה: ניהול עובדים
  תרחיש: יצירת עובד חדש
    בהינתן שאני ב API
    כאשר אני יוצר עובד חדש עם זהות "T12345678"
    אזי העובד נשמר במסד הנתונים
    וסטטוס התגובה הוא 201
```

- **Record test generation time**

---

### 4️⃣ Local Testing & CI (Variable)
- **Run tests locally:** `cucumber features/`
- **Verify all tests pass** ✅ (green)
- **Run local CI pipeline:**
  - Linting: `go fmt ./...`
  - Build: `go build ./...`
  - Unit tests: `go test -v ./...`
  - Integration tests: `go test -v -tags=integration ./...`
  - Cucumber tests: `cucumber features/`
- **Generate test report:** `cucumber features/ --format html:test_reports/results.html`
- **Create test_reports directory** with HTML, JSON, and summary

**Test Report Must Include:**
- Number of scenarios (passed/failed/skipped)
- Execution time
- Coverage percentage
- Failed test details (if any)
- Timestamp

---

### 5️⃣ Commit & Push
- **Commit code** with clear message including time tracking:
```bash
git commit -m "Feature: Clear description

- What was implemented
- Why it was done

Time Tracking:
- Development: X minutes
- Testing: Y minutes
- Total: Z minutes"
```

- **Push branch:** `git push -u origin feature/...`

---

### 6️⃣ Pull Request Creation
- **Create PR** with detailed body:

```markdown
## Changes
- Detailed list of changes

## Related Issue
Fixes #ISSUE-NUMBER

## Testing
✅ All Cucumber tests pass (Hebrew)
✅ Local CI pipeline passed
✅ Test coverage: X%
✅ All scenarios: N

## Time Tracking
- Development: X minutes
- Test Creation: Y minutes
- Testing & CI: Z minutes
- **Total: W minutes**

## Test Reports & Evidence
- [HTML Test Report](test_reports/results.html)
- [JSON Results](test_reports/results.json)
- [Feature File](features/*/feature-name.feature)

## Quality Checklist
- [x] Hebrew Cucumber tests written
- [x] All tests passing locally
- [x] Code formatted (go fmt)
- [x] No race conditions (go test -race)
- [x] Error handling implemented
- [x] Tests report generated
```

---

### 7️⃣ Issue Update with Results
**Add comment to original GitHub issue:**
```
## Development Complete ✅

### Time Summary
- **Development:** X minutes
- **Test Creation:** Y minutes  
- **Testing & CI:** Z minutes
- **Total:** W minutes

### Results
✅ All tests passing  
✅ Cucumber scenarios: N (Hebrew)  
✅ Coverage: X%  
✅ PR: [Link to PR](link)  
✅ Test Report: [View Report](link)

### Evidence
- Feature file: features/*/feature-name.feature
- Test report: test_reports/results.html
- PR: #PULL-NUMBER

Ready for merge!
```

---

### 8️⃣ Code Review & Merge
- **Wait for code review** (if applicable)
- **Address feedback** (create follow-up commits)
- **Merge to main** when approved:
```bash
gh pr merge PULL-NUMBER --merge
```

---

### 9️⃣ Completion & Cleanup
- **Close the issue:**
```bash
gh issue close ISSUE-NUMBER
```

- **Delete the branch:**
```bash
git branch -d feature/ISSUE-NUMBER-description
git push origin --delete feature/ISSUE-NUMBER-description
```

---

## ⏱️ Time Tracking Template

Log time in format:
```
Issue | Feature | Dev (min) | Test (min) | CI (min) | Total | Status
#45 | Employee search | 45 | 30 | 15 | 90 | ✅
```

Maintain `DEVELOPMENT_LOG.md` to track all tasks over time.

---

## 🧪 Testing Standards

### Cucumber Requirements
- ✅ **Language:** Hebrew (עברית)
- ✅ **Format:** Gherkin (בהינתן, כאשר, אזי)
- ✅ **Scenarios:** Minimum 3 per feature
- ✅ **Coverage:**
  - Happy path (main functionality)
  - Error scenarios
  - Edge cases
  - Validation rules

### Test Report Requirements
- ✅ **HTML Report** - User readable results
- ✅ **JSON Results** - Machine readable data
- ✅ **Summary** - Quick overview
- ✅ **Execution Time** - Performance tracking
- ✅ **Coverage %** - Code coverage percentage

### Pass Criteria
- ✅ All scenarios PASS (green)
- ✅ No skipped scenarios
- ✅ Zero errors
- ✅ Report generated
- ✅ Time tracked

---

## 📋 Quality Checklist

Before creating PR, verify:
- [ ] Code follows Go conventions
- [ ] All Cucumber tests written (Hebrew)
- [ ] All tests passing locally ✅
- [ ] Test report generated
- [ ] No console errors
- [ ] No race conditions (`go test -race`)
- [ ] Code formatted (`go fmt ./...`)
- [ ] No unused imports
- [ ] Error handling implemented
- [ ] Time tracking complete
- [ ] Issue description in PR
- [ ] Links to tests in PR
- [ ] Links to reports in PR

---

## 🔗 Key Links

- **Development Workflow Details:** `.claude/DEVELOPMENT_WORKFLOW.md`
- **Issue Tracker:** https://github.com/assaf416/shomera/issues
- **Pull Requests:** https://github.com/assaf416/shomera/pulls
- **Main Repository:** https://github.com/assaf416/shomera

---

## ⚡ Quick Command Reference

```bash
# 1. Create issue (GitHub web or CLI)
gh issue create --title "Feature: ..." --label "feature"

# 2. Create branch and develop
git checkout -b feature/ISSUE-NUMBER-description
# ... write code ...
# ... write tests ...

# 3. Run tests
make test
cucumber features/ --format html:test_reports/results.html

# 4. Commit and push
git commit -m "Feature: ... 
Time: Dev X min, Tests Y min, Total Z min"
git push -u origin feature/...

# 5. Create PR
gh pr create --title "Feature: ..." --body "... include time and test links ..."

# 6. Update issue
gh issue comment ISSUE-NUMBER --body "Development complete. ✅ [Link to PR]"

# 7. Merge
gh pr merge PULL-NUMBER --merge

# 8. Close and cleanup
gh issue close ISSUE-NUMBER
git branch -d feature/...
git push origin --delete feature/...
```

---

## 🎯 Key Principles

1. **Issue-First Development** - GitHub issue before any code
2. **Clear Communication** - Document what, why, and how
3. **Hebrew Testing** - All Cucumber tests in Hebrew 🇮🇱
4. **Full Time Tracking** - Dev + Test + CI time logged
5. **Green Tests Required** - All tests pass before merge
6. **Evidence-Based** - Links to tests and reports in PR
7. **Clean Code** - Conventions, minimal comments, error handling
8. **Transparent Progress** - Issue comments keep everyone updated
9. **Proper Cleanup** - Delete branches after merge
10. **Traceability** - Every change traced to issue, PR, and tests

---

**Use this skill for every feature request and bug fix on the Perla V2 project!**
