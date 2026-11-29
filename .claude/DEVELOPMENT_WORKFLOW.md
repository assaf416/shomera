# Perla V2 Development Workflow

This document describes the complete development process for the Perla V2 project. Follow this workflow for every feature and bug fix.

---

## 🇮🇱 ⚠️ HEBREW LANGUAGE REQUIREMENT ⚠️

**IMPORTANT:** All development work in this project MUST use Hebrew (עברית) for:
- ✅ GitHub issue titles and descriptions
- ✅ GitHub PR titles and descriptions
- ✅ GitHub issue comments
- ✅ Commit messages (Hebrew optional, but recommended)
- ✅ Cucumber feature files (已 required)
- ✅ All documentation in this project

This ensures consistency and that the Hebrew-language development team can fully understand and review all work.

**Example Issue Title (Hebrew):**
```
תכונה: שירות הזדהות מרכזי עם JWT
באג: תיקון בעיה בעדכון עובדים
```

**Example PR Title (Hebrew):**
```
תכונה: יישום שירות הזדהות
באג: תיקון בעיה בעדכון עובדים
```

---

## 🔄 Complete Development Cycle

### 🇮🇱 Language Requirement
**ALL GitHub issues, PRs, and comments MUST be in Hebrew (עברית)**

### Phase 1: Issue Creation & Planning

#### Step 1.1: Create GitHub Issue (IN HEBREW)
When a new feature or bug is requested:

```bash
gh issue create \
  --title "תכונה: תיאור התכונה בעברית" \
  --label "feature" or "bug" \
  --body "
## תיאור התכונה
[תיאור מפורט של התכונה/באג]

## קריטריונים קבילות
- [ ] קריטריון 1
- [ ] קריטריון 2
- [ ] קריטריון 3

## אסטרטגיית בדיקה
- שלבי בדיקה ידנית
- מקרים קצה לכיסוי
- שיקולי ביצועים
"
```

**Example (Hebrew):**
```
# Title: תכונה: שירות הזדהות מרכזי עם JWT

## תיאור
[Hebrew description]

## דרישות
- [ ] דרישה 1
- [ ] דרישה 2

## בדיקות
[Hebrew test strategy]
```

#### Step 1.2: Propose Solution
Provide detailed explanation of:
- **What:** Technical approach
- **Why:** Reasoning behind the solution
- **How:** Implementation strategy
- **Test Plan:** How to verify it works
  - Unit test cases
  - Integration test scenarios
  - Edge cases
  - Performance tests
  - User acceptance criteria

#### Step 1.3: Time Estimation
Estimate:
- Development time (code generation)
- Testing time (test generation + execution)
- Total time

---

### Phase 2: Development Setup

#### Step 2.1: Create Feature Branch
```bash
# Navigate to project
cd ~/projects/perla-v2

# Create branch off main
git checkout main
git pull origin main
git checkout -b feature/ISSUE-NUMBER-description
# or
git checkout -b fix/ISSUE-NUMBER-description
```

**Branch Naming Convention:**
- Features: `feature/{issue-number}-{kebab-slug}`
- Bugs: `fix/{issue-number}-{kebab-slug}`
- Hotfixes: `hotfix/{issue-number}-{kebab-slug}`

#### Step 2.2: Start Time Tracking
```bash
# Record start time
START_TIME=$(date +%s)
echo "Development started at: $(date)"
```

---

### Phase 3: Implementation

#### Step 3.1: Develop Solution
Write production code:
- Follow Go best practices
- Maintain code clarity
- Keep functions focused
- Add minimal but clear comments (WHY, not WHAT)
- Handle errors appropriately

**Code Organization:**
```
service/
├── handlers/        # HTTP request handlers
├── routes/          # Route definitions
├── models/          # Local data models
├── middleware/      # Custom middleware
├── templates/       # HTML templates
└── utils/          # Helper functions
```

#### Step 3.2: Track Development Time
```bash
# Record development completion
DEV_END=$(date +%s)
DEV_TIME=$((DEV_END - START_TIME))
echo "Development completed: $((DEV_TIME / 60)) minutes $((DEV_TIME % 60)) seconds"
```

---

### Phase 4: Hebrew Cucumber Tests (Critical!)

#### Step 4.1: Create Feature File
Create test file: `features/{service}/{feature-name}.feature`

**Hebrew Cucumber Test Template:**
```gherkin
# language: he
תכונה: תיאור התכונה בעברית
  כתיבת תכונות לפי Gherkin format בעברית

  תרחיש: תיאור התרחיש
    בהינתן שיש לי [תנאי התחלה]
    כאשר אני [פעולה]
    אזי [תוצאה צפויה]

  תרחיש: תרחיש נוסף
    בהינתן [תנאי]
    וגם [תנאי נוסף]
    כאשר [פעולה]
    אזי [תוצאה]
```

**Example - Employee Feature:**
```gherkin
# language: he
תכונה: ניהול עובדים
  כסוכן מעבטח, אני רוצה לנהל פרטי עובדים בעקביות

  תרחיש: יצירת עובד חדש
    בהינתן שאני ב API
    וקיים עובד חדש עם זהות "T12345678"
    כאשר אני יוצר עובד חדש
    אזי העובד נשמר במסד הנתונים
    וסטטוס התגובה הוא 201

  תרחיש: עדכון פרטי עובד
    בהינתן שקיים עובד עם ID 1
    כאשר אני משנה את מספר הטלפון ל "050-1234567"
    אזי הפרטים מתעדכנים בהצלחה
    וטימסטמפ ה-updated_at מתעדכן

  תרחיש: חיפוש עובד לפי זהות
    בהינתן שקיימים עובדים רבים במערכת
    כאשר אני מחפש עובד לפי "passport"
    אזי מחזיר רק את העובד התואם
```

#### Step 4.2: Create Step Definitions
Create: `features/step_definitions/{service}_steps.rb`

```ruby
# Hebrew Cucumber Steps
בהינתן("that I have an employee with passport {string}") do |passport|
  @employee = Employee.create!(
    first_name: "Test",
    last_name: "User",
    passport: passport
  )
end

כאשר("I create a new employee") do
  @response = @client.post('/api/v1/employees', {
    first_name: "John",
    last_name: "Doe",
    passport: "T87654321"
  })
end

אזי("the employee is saved to the database") do
  expect(@response.status).to eq(201)
  expect(Employee.find_by_passport("T87654321")).not_to be_nil
end
```

#### Step 4.3: Track Test Generation Time
```bash
# Record test generation completion
TEST_END=$(date +%s)
TEST_TIME=$((TEST_END - DEV_END))
echo "Test generation completed: $((TEST_TIME / 60)) minutes $((TEST_TIME % 60)) seconds"
```

---

### Phase 5: Local Testing

#### Step 5.1: Run Tests Locally
```bash
cd ~/projects/perla-v2

# Run Cucumber tests (Hebrew)
cucumber features/

# Run specific feature file
cucumber features/{service}/{feature-name}.feature

# Run with verbose output
cucumber features/ --format pretty

# Generate HTML report
cucumber features/ --format html:test_reports/results.html
```

#### Step 5.2: Create Test Report
Test reports should include:
- Number of scenarios (passed/failed)
- Step breakdown (passed/failed/skipped)
- Execution time
- Coverage analysis
- Failed test details

**Directory Structure:**
```
test_reports/
├── results.html          # HTML report
├── results.json          # JSON results
├── summary.txt           # Text summary
└── timestamp.log         # Execution log with timestamps
```

#### Step 5.3: Verify All Tests Pass
```bash
# Check test results
if [ $? -eq 0 ]; then
  echo "✅ All tests PASSED"
else
  echo "❌ Tests FAILED - Fix issues before proceeding"
  exit 1
fi
```

---

### Phase 6: Local CI

#### Step 6.1: Run Local CI Pipeline
```bash
#!/bin/bash
# Local CI script

echo "🔍 Running Local CI Pipeline..."

# 1. Lint Check
echo "1️⃣ Running linter..."
go fmt ./...
golint ./...

# 2. Build Check
echo "2️⃣ Building application..."
go build -v ./...

# 3. Unit Tests
echo "3️⃣ Running unit tests..."
go test -v -race -cover ./...

# 4. Integration Tests
echo "4️⃣ Running integration tests..."
go test -v -tags=integration ./...

# 5. Cucumber Tests
echo "5️⃣ Running Cucumber tests (Hebrew)..."
cucumber features/ --format json:test_reports/results.json

# 6. Generate Report
echo "6️⃣ Generating test reports..."
cucumber features/ --format html:test_reports/results.html

echo "✅ Local CI complete!"
```

#### Step 6.2: Save Test Results
```bash
# Create test reports folder with timestamp
REPORT_DIR="test_reports/$(date +%Y%m%d_%H%M%S)"
mkdir -p "$REPORT_DIR"

# Copy results
cp test_reports/results.html "$REPORT_DIR/"
cp test_reports/results.json "$REPORT_DIR/"

# Generate summary
cat > "$REPORT_DIR/SUMMARY.md" << EOF
# Test Results - $(date)

## Test Summary
- Total Scenarios: X
- Passed: X
- Failed: X
- Skipped: X

## Execution Time
- Development: $DEV_TIME seconds
- Tests: $TEST_TIME seconds
- Total: $((DEV_TIME + TEST_TIME)) seconds

## Coverage
- Lines: X%
- Functions: X%
- Branches: X%

## Status
✅ ALL TESTS PASSED
EOF

echo "✅ Test reports saved to: $REPORT_DIR"
```

---

### Phase 7: Code Push & Pull Request

#### Step 7.1: Commit Code
```bash
# Stage changes
git add -A

# Commit with clear message
git commit -m "Feature/Fix: Clear description

- What was done
- Why it was done
- How it works

Time Tracking:
- Development: X minutes
- Testing: Y minutes
- Total: Z minutes

Tests Added:
- Cucumber features (Hebrew): features/*/feature-name.feature
- Test scenarios: N covered
"
```

#### Step 7.2: Push to GitHub
```bash
git push -u origin feature/ISSUE-NUMBER-description
```

#### Step 7.3: Create Pull Request (IN HEBREW)
```bash
gh pr create \
  --title "תכונה: תיאור התכונה בעברית" \
  --body "
## ריכוז השינויים
- רשימת מפורטת של השינויים

## סוגיה קשורה
Fixes #ISSUE-NUMBER

## בדיקות
✅ כל בדיקות Cucumber עובדות
✅ CI מקומי עבר
✅ כיסוי בדיקות: X%

## מעקב זמן
- פיתוח: X דקות
- בדיקות: Y דקות
- סה״כ: Z דקות

## דוחות בדיקה
- [צפה בדוח HTML](test_reports/results.html)
- [צפה בתוצאות JSON](test_reports/results.json)

## רשימת בדיקה
- [x] בדיקות נכתבו (Cucumber בעברית)
- [x] כל הבדיקות עוברות מקומית
- [x] קוד סוקר מקומית
- [x] תיעוד עודכן
"
```

**Example (Hebrew):**
```
## ריכוז
יישום שירות הזדהות מרכזי עם JWT

## שינויים
- JWT tokens
- Bcrypt password hashing
- User management API
- Role-based access control

## סוגיה
Fixes #1

## בדיקות
✅ 26 תרחישי Cucumber בעברית
✅ כל הבדיקות עוברות
✅ כיסוי: 100%

## זמן
- פיתוח: 1 דקה 41 שניות
- בדיקות: 49 שניות
- סה״כ: 2 דקות 30 שניות
```

---

### Phase 8: Issue Update & Completion

#### Step 8.1: Update GitHub Issue
```bash
gh issue comment ISSUE-NUMBER --body "
## Development Complete ✅

### Time Tracking
- Development: X minutes
- Test Creation: Y minutes
- Testing & CI: Z minutes
- **Total: W minutes**

### Results
- ✅ All tests passing
- ✅ Cucumber tests (Hebrew): [View Feature File](link)
- ✅ Test Report: [View Report](link)
- ✅ PR: [View PR](link)

### Test Coverage
- Scenarios: N
- Steps: M
- Coverage: X%

### Files Changed
- [List of files modified]

Ready for review and merge!
"
```

#### Step 8.2: Merge Pull Request
```bash
# After approval
gh pr merge PULL-NUMBER --merge

# Or via GitHub CLI
gh pr merge PULL-NUMBER --auto
```

#### Step 8.3: Close Issue
```bash
# Auto-closes when PR is merged if message includes "Fixes #N"
# Or manually close:
gh issue close ISSUE-NUMBER --comment "Completed in PR #PULL-NUMBER"
```

#### Step 8.4: Clean Up
```bash
# Delete local branch
git branch -d feature/ISSUE-NUMBER-description

# Delete remote branch
git push origin --delete feature/ISSUE-NUMBER-description
```

---

## 📊 Time Tracking Summary

Track time for each development task:

```bash
# Format: ISSUE-NUMBER | Task | Time (minutes)
# Example:
# #42 | Feature: Add medical form signing | 45 | 30 | 15 | 90

# Columns: Issue | Feature | Dev Time | Test Time | CI/Review Time | Total
```

Create a `DEVELOPMENT_LOG.md` to track:
```markdown
# Development Log

| Issue | Feature | Dev (min) | Test (min) | CI (min) | Total | Status |
|-------|---------|-----------|-----------|----------|-------|--------|
| #42 | Medical form signing | 45 | 30 | 15 | 90 | ✅ Merged |
| #43 | Employee search filter | 30 | 20 | 10 | 60 | ✅ Merged |
| #44 | API token management | 35 | 25 | 12 | 72 | 🔄 In Progress |
```

---

## 🧪 Testing Standards

### Hebrew Cucumber Test Requirements
Every feature MUST have:
1. **Feature File** (`features/*.feature`)
   - Feature description in Hebrew
   - At least 3 test scenarios
   - Both happy path and edge cases
   - Error handling scenarios

2. **Step Definitions** (`features/step_definitions/*_steps.rb`)
   - Clear, reusable steps
   - Proper setup/teardown
   - Database assertions
   - Response validation

3. **Coverage**
   - Happy path: ✅ Required
   - Error cases: ✅ Required
   - Edge cases: ✅ Required
   - Performance: 🟡 If applicable

### Test Report Requirements
Every PR MUST include:
- [ ] HTML test report
- [ ] JSON test results
- [ ] Coverage percentage
- [ ] Execution time
- [ ] All tests passing (green)

---

## 🔍 Quality Checklist

Before creating PR, verify:
- [ ] Code follows Go conventions
- [ ] All tests passing locally
- [ ] Hebrew Cucumber tests written
- [ ] Test report generated
- [ ] No console errors
- [ ] No race conditions (`go test -race`)
- [ ] Code formatted (`go fmt ./...`)
- [ ] No unused imports
- [ ] Error handling implemented
- [ ] Database changes documented
- [ ] API endpoints documented
- [ ] Time tracking complete

---

## 📝 Example: Complete Development Cycle

### Issue: Add Employee Search Filter (#45)

```bash
# 1. Create issue on GitHub (via web or CLI)
gh issue create --title "Add employee search by name and passport"

# 2. Create branch
git checkout -b feature/45-employee-search-filter

# 3. Record start time
START=$(date +%s)

# 4. Develop feature
# - Create search handler
# - Add query parameters
# - Implement database filtering

# 5. Record dev time
DEV_END=$(date +%s)
DEV_MINS=$(( (DEV_END - START) / 60 ))

# 6. Create Hebrew Cucumber tests
# features/employees/search.feature
# - Test search by first name
# - Test search by passport
# - Test search with no results
# - Test pagination with search

# 7. Record test time
TEST_END=$(date +%s)
TEST_MINS=$(( (TEST_END - DEV_END) / 60 ))

# 8. Run tests locally
make test
cucumber features/employees/search.feature --format html:test_reports/results.html

# 9. Verify all green ✅

# 10. Commit
git commit -m "Feature: Add employee search filter

- Added name and passport search parameters
- Implemented database query filtering
- Added pagination support

Time: Dev $DEV_MINS min, Tests $TEST_MINS min"

# 11. Push and create PR
git push -u origin feature/45-employee-search-filter
gh pr create --title "Feature: Employee search filter" --body "..."

# 12. Update issue with time and links

# 13. Merge (after review)
gh pr merge PR-NUMBER --merge

# 14. Close issue
gh issue close 45
```

---

## 🚀 Commands Quick Reference

```bash
# Create issue
gh issue create --title "..." --label "feature"

# Create branch
git checkout -b feature/ISSUE-NUMBER-description

# Commit with time tracking
git commit -m "Feature: Description

Time: Dev 45 min, Tests 30 min, Total 75 min"

# Push and create PR
git push -u origin feature/...
gh pr create --title "..." --body "..."

# Run tests
make test
cucumber features/ --format html:test_reports/results.html

# Update issue with results
gh issue comment ISSUE-NUMBER --body "Development complete. ✅"

# Merge PR
gh pr merge PULL-NUMBER --merge

# Close issue
gh issue close ISSUE-NUMBER

# Delete branch
git branch -d feature/...
git push origin --delete feature/...
```

---

## 📌 Key Principles

1. **Issue First** - Always create a GitHub issue before coding
2. **Plan Before Code** - Document solution before implementing
3. **Test as You Go** - Write tests for every feature
4. **Hebrew Tests** - All Cucumber tests must be in Hebrew
5. **Time Tracking** - Log development and testing time
6. **Green Tests** - All tests must pass before PR
7. **Clear Commits** - Commit messages include time and context
8. **PR Documentation** - Link to tests and reports
9. **Issue Updates** - Keep issues updated with progress
10. **Clean Merge** - Only merge when approved and all checks pass

---

## 🎯 Development Workflow Diagram

```
Issue Created (#N)
      ↓
Propose Solution & Plan
      ↓
Create Feature Branch (feature/N-desc)
      ↓
Develop Solution (track time)
      ↓
Write Hebrew Cucumber Tests (track time)
      ↓
Run Local Tests ✅
      ↓
Local CI Pipeline ✅
      ↓
Generate Test Reports
      ↓
Commit with Time Tracking
      ↓
Push & Create PR
      ↓
Link Tests & Reports in PR
      ↓
Update Issue with Time & Links
      ↓
PR Review & Approval
      ↓
Merge to Main
      ↓
Close Issue
      ↓
Delete Branch
      ↓
Complete ✅
```

---

**This workflow ensures consistent, well-tested, documented development with full traceability.**
