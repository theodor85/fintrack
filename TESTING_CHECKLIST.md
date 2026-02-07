# Manual Testing Checklist

## Prerequisites
- Run `wails dev` to start the application
- The application will open in a desktop window

## Test Scenarios

### 1. Initial Load ✓
- [ ] Application loads without errors
- [ ] "План счетов" header is visible
- [ ] "Создать счёт" button is visible
- [ ] No accounts are shown initially

### 2. Create First Root Accounts ✓
- [ ] Click "Создать счёт"
- [ ] Select type: Активы
- [ ] Enter name: "Денежные средства"
- [ ] Select currency: USD
- [ ] Leave parent empty (root account)
- [ ] Add description: "Наличные и банковские счета"
- [ ] Click "Создать"
- [ ] **Verify**: Account appears with code **1010**

- [ ] Create another asset account named "Дебиторская задолженность"
- [ ] **Verify**: Code is **1020**

- [ ] Create liability account named "Кредиты"
- [ ] **Verify**: Code is **2010**

- [ ] Create equity account named "Уставный капитал"
- [ ] **Verify**: Code is **3010**

- [ ] Create income account named "Продажи"
- [ ] **Verify**: Code is **4010**

- [ ] Create expense account named "Расходы на персонал"
- [ ] **Verify**: Code is **5010**

### 3. Account Grouping ✓
- [ ] **Verify**: Accounts are grouped by type
- [ ] **Verify**: Groups appear in order:
  1. Активы
  2. Обязательства
  3. Капитал
  4. Доходы
  5. Расходы

### 4. Create Sub-Accounts ✓
- [ ] Click "➕" button on account 1010 (Денежные средства)
- [ ] **Verify**: Form opens with parent pre-selected
- [ ] **Verify**: Account type is locked to "Активы"
- [ ] Enter name: "Касса"
- [ ] Select currency: RUB
- [ ] Click "Создать"
- [ ] **Verify**: Sub-account appears with code **1011**
- [ ] **Verify**: Sub-account is indented under parent

- [ ] Create another sub-account under 1010 named "Расчётный счёт"
- [ ] **Verify**: Code is **1012**

### 5. Visual Differentiation ✓
- [ ] **Verify**: Sub-accounts have visual indentation (20px padding)
- [ ] **Verify**: Sub-accounts have slightly different background color

### 6. Edit Account ✓
- [ ] Click "✏️" on account 1010
- [ ] **Verify**: Form opens in edit mode
- [ ] **Verify**: Account type field is disabled
- [ ] **Verify**: Parent field is not shown
- [ ] Change name to: "Денежные средства и эквиваленты"
- [ ] Change currency to: EUR
- [ ] Update description
- [ ] Click "Сохранить"
- [ ] **Verify**: Changes are saved
- [ ] **Verify**: Code remains **1010** (unchanged)
- [ ] **Verify**: Account type remains "Активы" (unchanged)

### 7. Delete Validation - Has Children ✓
- [ ] Click "🗑️" on account 1010 (has sub-accounts)
- [ ] Click "Удалить" in confirmation dialog
- [ ] **Verify**: Error message appears: "Невозможно удалить счёт с субсчетами"
- [ ] **Verify**: Account is NOT deleted

### 8. Delete Success - Leaf Node ✓
- [ ] Click "🗑️" on account 1011 (sub-account with no children)
- [ ] Click "Удалить" in confirmation dialog
- [ ] **Verify**: Account is deleted successfully
- [ ] **Verify**: Account disappears from list

### 9. Delete Success - After Children Removed ✓
- [ ] Delete all remaining sub-accounts under 1010
- [ ] Click "🗑️" on account 1010
- [ ] Click "Удалить" in confirmation dialog
- [ ] **Verify**: Account 1010 is now deleted successfully

### 10. Parent Type Validation ✓
- [ ] Create a new asset account (will be 1010 or 1030)
- [ ] Try to add a sub-account
- [ ] In the form, parent dropdown should only show asset accounts
- [ ] **Verify**: Liability, equity, income, expense accounts are NOT in parent dropdown

### 11. Code Limits - Root Accounts ✓
- [ ] Create 99 asset accounts total
- [ ] Try to create 100th asset account
- [ ] **Verify**: Error message: "Превышен лимит: Maximum number of root accounts (99) reached for this type"

### 12. Code Limits - Sub-Accounts ✓
- [ ] Create a root account
- [ ] Add 9 sub-accounts to it (1011 through 1019)
- [ ] Try to add 10th sub-account
- [ ] **Verify**: Error message: "Превышен лимит: Maximum number of sub-accounts (9) reached for this parent"

### 13. Sequential Code Generation ✓
- [ ] Create 5 asset accounts sequentially
- [ ] **Verify**: Codes are: 1010, 1020, 1030, 1040, 1050
- [ ] Delete account 1030
- [ ] Create a new asset account
- [ ] **Verify**: Code is **1060** (not 1030 - codes never reuse)

### 14. Form Validation ✓
- [ ] Try to create account with empty name
- [ ] **Verify**: Browser validation prevents submission
- [ ] Try to create without selecting type
- [ ] **Verify**: Validation error
- [ ] Try to create without selecting currency
- [ ] **Verify**: Validation error

### 15. Data Persistence ✓
- [ ] Create several accounts
- [ ] Close the application
- [ ] Restart with `wails dev`
- [ ] **Verify**: All accounts are still present
- [ ] **Verify**: Data is persisted in `~/.fintrack/fintrack.db`

### 16. Database Verification ✓
```bash
# Check database exists
ls -la ~/.fintrack/fintrack.db

# Open database and verify
sqlite3 ~/.fintrack/fintrack.db

# In SQLite prompt:
SELECT * FROM currencies;
-- Should show: USD, EUR, RUB, RSD

SELECT * FROM migrations;
-- Should show: 001_create_initial_tables

SELECT id, code, name, account_type FROM accounts ORDER BY code;
-- Should show all your created accounts
```

### 17. UI Polish ✓
- [ ] **Verify**: Russian language throughout UI
- [ ] **Verify**: Error messages are in Russian
- [ ] **Verify**: Button hover effects work
- [ ] **Verify**: Modal overlays are centered
- [ ] **Verify**: Form fields have proper labels
- [ ] **Verify**: Required fields are marked with *
- [ ] **Verify**: Loading state appears when fetching data

### 18. Currency Display ✓
- [ ] **Verify**: Currency codes are displayed in the table
- [ ] **Verify**: Currency dropdown shows: code, name, symbol
- [ ] Create accounts with different currencies
- [ ] **Verify**: Currency changes persist correctly

## Known Limitations (As Per Spec)
- ✓ No soft delete (accounts are hard deleted)
- ✓ Codes are never reused (gaps after deletion)
- ✓ No authentication (single-user desktop app)
- ✓ No search/filter functionality (future enhancement)
- ✓ No transaction/journal entries yet (future module)

## Performance Tests
- [ ] Create 50+ accounts
- [ ] **Verify**: UI remains responsive
- [ ] **Verify**: List renders quickly

## Edge Cases
- [ ] Try very long account names (255+ characters)
- [ ] Try special characters in description
- [ ] Try creating accounts rapidly (stress test)
- [ ] Verify foreign key constraints work (parent must exist)

## Test Summary
- Total test scenarios: 18
- Critical path tests: 15
- Edge case tests: 3
- Performance tests: 1

---

**Testing Complete!** ✅

If all tests pass, the Chart of Accounts module is ready for production use.
