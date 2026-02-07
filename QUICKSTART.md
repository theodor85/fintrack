# Quick Start Guide

## ✅ Implementation Status: COMPLETE

All phases of the Chart of Accounts module have been successfully implemented and tested.

## 🚀 Start Using the Application

### Option 1: Development Mode (Recommended for Testing)

```bash
wails dev
```

This will:
- Compile the Go backend
- Build the Vue frontend
- Open the application in a native window
- Enable hot reload for development

### Option 2: Production Build

```bash
wails build
```

The compiled application will be in:
```
build/bin/fintrack
```

Run it:
```bash
./build/bin/fintrack
```

## 📋 What You'll See

When the application starts, you'll see:

1. **Header**: "План счетов" (Chart of Accounts)
2. **Create Button**: "Создать счёт" (Create Account)
3. **Empty Table**: Initially no accounts

## 🎯 First Steps

### 1. Create Your First Account

Click "Создать счёт" and fill in:
- **Тип счёта**: Активы (Assets)
- **Название**: Денежные средства (Cash)
- **Валюта**: USD
- **Родительский счёт**: Leave empty (root account)
- **Описание**: Optional

Click "Создать" → You'll get account with code **1010**

### 2. Create a Sub-Account

Click the **➕** button next to the account you just created:
- **Название**: Касса (Cash Register)
- **Валюта**: RUB

Click "Создать" → You'll get account with code **1011**

### 3. Explore Other Features

- **Edit**: Click ✏️ to modify name, currency, or description
- **Delete**: Click 🗑️ to remove accounts (only works if no sub-accounts)
- **Add Sub**: Click ➕ to create a child account

## 📊 Test Results

All automated tests pass:
```
✅ Database: 6/6 tests
✅ Repository: 14/14 tests
✅ Service: 13/13 tests
✅ Total: 33/33 tests passing
✅ Coverage: 71.4%
```

## 🗄️ Database Location

Your data is stored at:
```
~/.fintrack/fintrack.db
```

To inspect the database:
```bash
sqlite3 ~/.fintrack/fintrack.db

# View all accounts
SELECT id, code, name, account_type FROM accounts ORDER BY code;

# View currencies
SELECT * FROM currencies;
```

## 📖 Documentation

- **IMPLEMENTATION_SUMMARY.md** - Detailed technical overview
- **TESTING_CHECKLIST.md** - 18 manual test scenarios
- **README_RU.md** - Complete Russian documentation

## 🎨 Code Generation Examples

### Root Accounts
- 1st Asset: **1010**
- 2nd Asset: **1020**
- 1st Liability: **2010**
- 1st Equity: **3010**
- 1st Income: **4010**
- 1st Expense: **5010**

### Sub-Accounts (under 1010)
- 1st Sub: **1011**
- 2nd Sub: **1012**
- 3rd Sub: **1013**
- ...max 9: **1019**

## ⚠️ Constraints

- Maximum 99 root accounts per type
- Maximum 9 sub-accounts per parent
- Cannot delete accounts with children
- Account codes never reused (gaps remain after deletion)

## 🐛 Troubleshooting

### Database is Locked
```bash
# Kill any running fintrack processes
pkill fintrack

# Or reset the database
rm -rf ~/.fintrack/
```

### Rebuild Frontend
```bash
cd frontend
npm run build
cd ..
```

### Regenerate Wails Bindings
```bash
wails generate module
```

## 📞 Need Help?

1. Check **TESTING_CHECKLIST.md** for detailed test scenarios
2. Review **README_RU.md** for API documentation
3. Run tests: `go test ./... -v`
4. Check database: `sqlite3 ~/.fintrack/fintrack.db`

---

## 🎉 You're Ready!

The Chart of Accounts module is fully implemented and ready to use. Start with `wails dev` and begin creating your accounts!

**Happy Accounting!** 📊✨
