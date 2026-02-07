# Спецификация: План счетов (Chart of Accounts) — CRUD

## 1. Обзор задачи

Реализовать модуль «План счетов» для десктопного приложения учёта личных финансов на основе двойной записи. Модуль включает полный CRUD для счетов с иерархией (субсчета), автогенерацией кодов и справочник валют.

**Скоуп:** только план счетов. Транзакции, проводки, отчёты — не входят в эту задачу.

---

## 2. Технологический стек

| Слой | Технология |
|------|-----------|
| Desktop framework | Wails v2 (Go) |
| Frontend | Vue 3 + TypeScript + Vite |
| Backend | Go |
| База данных | SQLite |
| Go SQL-библиотека | sqlx |
| Миграции | Собственный скрипт на Go |

---

## 3. Инициализация проекта

Создать проект Wails с нуля:

```bash
wails init -n fintrack -t vue-ts
```

После инициализации привести структуру к целевой (см. раздел 8).

---

## 4. Модель данных

### 4.1 Типы счетов (Account Types)

| Код типа | Тип | Первая цифра кода |
|----------|-----|-------------------|
| `asset` | Активы | 1 |
| `liability` | Обязательства | 2 |
| `equity` | Капитал | 3 |
| `income` | Доходы | 4 |
| `expense` | Расходы | 5 |

Типы хранятся как `TEXT` в БД. Валидация — на уровне Go (константы/enum).

### 4.2 Формирование кода счёта

Код — 4-значное число в формате `XYZN`:
- **X** — тип счёта (1–5, см. таблицу выше)
- **YZ** — порядковый номер внутри типа (01–99), автоинкремент
- **N** — номер субсчёта (0 для корневых счетов, 1–9 для субсчетов)

Примеры:
- `1010` — первый счёт типа Asset, корневой (N=0)
- `1011` — первый субсчёт счёта 1010
- `1012` — второй субсчёт счёта 1010
- `1020` — второй счёт типа Asset, корневой
- `5030` — третий счёт типа Expense, корневой

**Правила автогенерации:**
1. При создании корневого счёта (parent_id = NULL): найти максимальный YZ для данного типа X, взять следующий. N = 0.
2. При создании субсчёта: взять XYZ от родителя, найти максимальный N среди его потомков, взять следующий.
3. Валидация: YZ не может превышать 99, N не может превышать 9. При превышении — ошибка.

### 4.3 Таблица `currencies`

```sql
CREATE TABLE currencies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,        -- ISO 4217: 'USD', 'EUR', 'RUB'
    name TEXT NOT NULL,               -- 'US Dollar', 'Euro', 'Russian Ruble'
    symbol TEXT NOT NULL,             -- '$', '€', '₽'
    decimal_places INTEGER NOT NULL DEFAULT 2,
    created_at DATETIME NOT NULL DEFAULT (datetime('now'))
);
```

**Seed-данные** (вставляются в миграции):

| code | name | symbol | decimal_places |
|------|------|--------|----------------|
| USD | US Dollar | $ | 2 |
| EUR | Euro | € | 2 |
| RUB | Russian Ruble | ₽ | 2 |
| RSD | Serbian Dinar | дин. | 0 |

CRUD для валют **не реализуется** — только справочник.

### 4.4 Таблица `accounts`

```sql
CREATE TABLE accounts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,            -- '1010', '5031'
    name TEXT NOT NULL,                   -- 'Наличные', 'Продукты'
    account_type TEXT NOT NULL,           -- 'asset','liability','equity','income','expense'
    currency_id INTEGER NOT NULL,
    parent_id INTEGER,                    -- NULL для корневых счетов
    description TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1, -- 1 = active, 0 = inactive (soft deleted)
    created_at DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at DATETIME NOT NULL DEFAULT (datetime('now')),

    FOREIGN KEY (currency_id) REFERENCES currencies(id),
    FOREIGN KEY (parent_id) REFERENCES accounts(id)
);

CREATE INDEX idx_accounts_type ON accounts(account_type);
CREATE INDEX idx_accounts_parent ON accounts(parent_id);
CREATE INDEX idx_accounts_code ON accounts(code);
```

### 4.5 Таблица `migrations`

```sql
CREATE TABLE migrations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    applied_at DATETIME NOT NULL DEFAULT (datetime('now'))
);
```

---

## 5. Миграции

### 5.1 Структура файлов миграций

```
db/
  migrations/
    001_create_initial_tables.up.sql
    001_create_initial_tables.down.sql
  schema.sql          -- актуальный снимок схемы (обновляется вручную после миграции)
```

### 5.2 Первая миграция: `001_create_initial_tables.up.sql`

Создаёт:
1. Таблицу `migrations`
2. Таблицу `currencies` + seed-данные
3. Таблицу `accounts` + индексы

### 5.3 Откат: `001_create_initial_tables.down.sql`

```sql
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS currencies;
DROP TABLE IF EXISTS migrations;
```

### 5.4 Скрипт миграций

Go-пакет `internal/database/migrator.go`:

- `Migrate(db)` — применяет все непримененные миграции по порядку
- `Rollback(db, steps)` — откатывает N последних миграций
- Каждая миграция выполняется в транзакции
- Проверяет таблицу `migrations`, какие уже применены
- Файлы читаются из встроенного embed.FS (Go embed)

---

## 6. Архитектура бэкенда (Go)

### 6.1 Entity

```go
// internal/entity/account.go
type Account struct {
    ID          int64     `db:"id"`
    Code        string    `db:"code"`
    Name        string    `db:"name"`
    AccountType string    `db:"account_type"`
    CurrencyID  int64     `db:"currency_id"`
    ParentID    *int64    `db:"parent_id"`     // nil для корневых
    Description string    `db:"description"`
    IsActive    bool      `db:"is_active"`
    CreatedAt   time.Time `db:"created_at"`
    UpdatedAt   time.Time `db:"updated_at"`
}
```

```go
// internal/entity/currency.go
type Currency struct {
    ID            int64     `db:"id"`
    Code          string    `db:"code"`
    Name          string    `db:"name"`
    Symbol        string    `db:"symbol"`
    DecimalPlaces int       `db:"decimal_places"`
    CreatedAt     time.Time `db:"created_at"`
}
```

### 6.2 Repository

```go
// internal/repository/account_repository.go
type AccountRepository interface {
    Create(ctx context.Context, account *entity.Account) (int64, error)
    GetByID(ctx context.Context, id int64) (*entity.Account, error)
    GetByCode(ctx context.Context, code string) (*entity.Account, error)
    GetAll(ctx context.Context) ([]entity.Account, error)
    GetByType(ctx context.Context, accountType string) ([]entity.Account, error)
    GetChildren(ctx context.Context, parentID int64) ([]entity.Account, error)
    Update(ctx context.Context, account *entity.Account) error
    Delete(ctx context.Context, id int64) error             // hard delete
    Deactivate(ctx context.Context, id int64) error          // soft delete (is_active = 0)
    GetMaxCodeByType(ctx context.Context, accountType string) (*string, error)
    GetMaxSubCode(ctx context.Context, parentID int64) (*string, error)
    HasChildren(ctx context.Context, id int64) (bool, error)
}
```

```go
// internal/repository/currency_repository.go
type CurrencyRepository interface {
    GetAll(ctx context.Context) ([]entity.Currency, error)
    GetByID(ctx context.Context, id int64) (*entity.Currency, error)
}
```

Реализация: `internal/repository/sqlite/account_repository.go`, `currency_repository.go`.

### 6.3 View Objects

```go
// internal/view/account_view.go

// AccountView — для отображения одного счёта
type AccountView struct {
    ID           int64  `json:"id"`
    Code         string `json:"code"`
    Name         string `json:"name"`
    AccountType  string `json:"accountType"`
    CurrencyCode string `json:"currencyCode"`
    CurrencyID   int64  `json:"currencyId"`
    ParentID     *int64 `json:"parentId"`
    ParentName   string `json:"parentName,omitempty"`
    Description  string `json:"description"`
    IsActive     bool   `json:"isActive"`
}

// AccountGroupView — для отображения списка, сгруппированного по типу
type AccountGroupView struct {
    AccountType     string        `json:"accountType"`
    AccountTypeName string        `json:"accountTypeName"` // "Активы", "Расходы" и т.д.
    Accounts        []AccountView `json:"accounts"`
}

// AccountCreateRequest — входные данные для создания счёта
type AccountCreateRequest struct {
    Name        string `json:"name"`
    AccountType string `json:"accountType"`
    CurrencyID  int64  `json:"currencyId"`
    ParentID    *int64 `json:"parentId"`
    Description string `json:"description"`
}

// AccountUpdateRequest — входные данные для обновления счёта
type AccountUpdateRequest struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    CurrencyID  int64  `json:"currencyId"`
    Description string `json:"description"`
}

// CurrencyView — для выпадающего списка валют
type CurrencyView struct {
    ID     int64  `json:"id"`
    Code   string `json:"code"`
    Name   string `json:"name"`
    Symbol string `json:"symbol"`
}
```

### 6.4 Service

```go
// internal/service/account_service.go
type AccountService struct {
    accountRepo  repository.AccountRepository
    currencyRepo repository.CurrencyRepository
}
```

**Методы (вызываются из фронтенда через Wails bindings):**

| Метод | Возвращает | Описание |
|-------|-----------|----------|
| `GetAccountList()` | `[]AccountGroupView` | Все счета, сгруппированные по типу |
| `GetAccount(id int64)` | `AccountView` | Один счёт по ID |
| `CreateAccount(req AccountCreateRequest)` | `AccountView` | Создать счёт, автогенерация кода |
| `UpdateAccount(req AccountUpdateRequest)` | `AccountView` | Обновить имя, описание, валюту |
| `DeleteAccount(id int64)` | `error` | Удалить/деактивировать (логика ниже) |
| `GetCurrencies()` | `[]CurrencyView` | Список валют для формы |

**Бизнес-логика:**

**CreateAccount:**
1. Валидация: name не пустой, accountType из допустимых, currencyID существует
2. Если parentID задан — проверить, что родитель существует и имеет тот же accountType
3. Автогенерация кода (см. раздел 4.2)
4. Сохранение через repository

**UpdateAccount:**
- Нельзя менять: code, accountType, parentID
- Можно менять: name, description, currencyID

**DeleteAccount:**
- Если у счёта есть дочерние счета — ошибка («Сначала удалите субсчета»)
- *На данном этапе транзакций нет, поэтому всегда hard delete*
- В будущем (когда появятся транзакции): если есть связанные проводки — soft delete (is_active = false), иначе — hard delete

---

## 7. Фронтенд (Vue 3 + TypeScript)

### 7.1 Страница «План счетов»

**Макет:** плоская таблица, визуально сгруппированная по типу счёта.

Столбцы:
| Код | Название | Валюта | Описание | Действия |
|-----|----------|--------|----------|----------|

- Группы разделены заголовками типов: «Активы», «Обязательства» и т.д.
- Субсчета визуально отличаются от корневых (отступ слева или мелкий шрифт)
- Деактивированные счета показываются серым (при наличии фильтра)

**Действия для каждого счёта:**
- Редактировать (открывает форму/модальное окно)
- Удалить (с подтверждением)
- Добавить субсчёт (для корневых счетов)

**Кнопка «Добавить счёт»** — открывает форму создания.

### 7.2 Форма создания/редактирования счёта

Поля:
- **Тип счёта** — выпадающий список (только при создании, заблокирован при редактировании)
- **Название** — текстовое поле, обязательное
- **Валюта** — выпадающий список (из GetCurrencies)
- **Родительский счёт** — выпадающий список (опционально, только при создании, фильтруется по выбранному типу)
- **Описание** — текстовое поле, опционально

Код счёта **не показывается в форме** — генерируется автоматически.

### 7.3 TypeScript типы

```typescript
// frontend/src/types/account.ts

interface AccountView {
  id: number
  code: string
  name: string
  accountType: string
  currencyCode: string
  currencyId: number
  parentId: number | null
  parentName?: string
  description: string
  isActive: boolean
}

interface AccountGroupView {
  accountType: string
  accountTypeName: string
  accounts: AccountView[]
}

interface AccountCreateRequest {
  name: string
  accountType: string
  currencyId: number
  parentId: number | null
  description: string
}

interface AccountUpdateRequest {
  id: number
  name: string
  currencyId: number
  description: string
}

interface CurrencyView {
  id: number
  code: string
  name: string
  symbol: string
}
```

### 7.4 Компоненты Vue

```
frontend/src/
  views/
    AccountsPage.vue           -- основная страница плана счетов
  components/
    accounts/
      AccountTable.vue         -- таблица с группировкой
      AccountGroup.vue         -- группа счетов одного типа
      AccountRow.vue           -- строка одного счёта
      AccountFormModal.vue     -- модальное окно создания/редактирования
      DeleteConfirmModal.vue   -- модальное окно подтверждения удаления
```

---

## 8. Структура проекта

```
fintrack/
├── main.go                           # Wails entrypoint
├── app.go                            # Wails app struct, lifecycle
├── wails.json
├── go.mod
├── go.sum
│
├── db/
│   ├── migrations/
│   │   ├── 001_create_initial_tables.up.sql
│   │   └── 001_create_initial_tables.down.sql
│   └── schema.sql
│
├── internal/
│   ├── database/
│   │   ├── database.go               # Инициализация SQLite + sqlx
│   │   └── migrator.go               # Скрипт миграций
│   │
│   ├── entity/
│   │   ├── account.go
│   │   └── currency.go
│   │
│   ├── repository/
│   │   ├── account_repository.go     # Интерфейс
│   │   ├── currency_repository.go    # Интерфейс
│   │   └── sqlite/
│   │       ├── account_repository.go # Реализация
│   │       └── currency_repository.go
│   │
│   ├── service/
│   │   └── account_service.go        # Бизнес-логика + Wails bindings
│   │
│   └── view/
│       ├── account_view.go
│       └── currency_view.go
│
├── frontend/
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   └── src/
│       ├── App.vue
│       ├── main.ts
│       ├── types/
│       │   └── account.ts
│       ├── views/
│       │   └── AccountsPage.vue
│       └── components/
│           └── accounts/
│               ├── AccountTable.vue
│               ├── AccountGroup.vue
│               ├── AccountRow.vue
│               ├── AccountFormModal.vue
│               └── DeleteConfirmModal.vue
```

---

## 9. Wails Bindings

В `app.go` (или отдельном файле) зарегистрировать `AccountService` как Wails binding:

```go
// app.go
func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
}

// В main.go при создании приложения:
app := NewApp()
accountService := service.NewAccountService(accountRepo, currencyRepo)

err := wails.Run(&options.App{
    Title:  "FinTrack",
    Width:  1200,
    Height: 800,
    Bind: []interface{}{
        app,
        accountService,
    },
    // ...
})
```

Фронтенд вызывает методы через сгенерированные Wails-обёртки:

```typescript
import { GetAccountList, CreateAccount, UpdateAccount, DeleteAccount, GetCurrencies } from '../../wailsjs/go/service/AccountService'
```

---

## 10. Обработка ошибок

### Бэкенд

Сервис возвращает структурированные ошибки:

```go
// internal/service/errors.go
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

func (e *AppError) Error() string { return e.Message }
```

Коды ошибок:
- `VALIDATION_ERROR` — невалидные входные данные
- `NOT_FOUND` — счёт не найден
- `HAS_CHILDREN` — нельзя удалить счёт с субсчетами
- `CODE_LIMIT_EXCEEDED` — превышен лимит кодов (99 счетов или 9 субсчетов)
- `DUPLICATE_NAME` — счёт с таким именем уже существует в рамках типа

### Фронтенд

Ошибки от Wails приходят как rejected promise. Показывать пользователю через уведомления (toast/alert).

---

## 11. Порядок реализации

1. **Инициализация проекта** — `wails init`, настройка структуры папок
2. **База данных** — database.go (инициализация SQLite + PRAGMA), migrator.go, первая миграция
3. **Entities** — account.go, currency.go
4. **Repositories** — интерфейсы + SQLite реализация
5. **View objects** — структуры для фронтенда
6. **Service** — AccountService с бизнес-логикой и автогенерацией кодов
7. **Wails bindings** — подключение сервиса в main.go/app.go
8. **Frontend: типы** — TypeScript интерфейсы
9. **Frontend: компоненты** — таблица, форма, модальные окна
10. **Frontend: страница** — AccountsPage, интеграция с Wails bindings

---

## 12. SQLite конфигурация

При инициализации БД выполнить:

```sql
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;
```

Файл базы данных: `~/.fintrack/fintrack.db` (или configurable path).

---

## 13. Тестирование

### 13.1 Общие принципы

- Используем стандартную библиотеку `testing` — без testify и других фреймворков
- **Table-driven tests** — основной паттерн для всех тестов
- Тестируем и успешные сценарии, и ошибки
- Хелперы помечаем `t.Helper()`
- `t.Fatalf` — для ошибок setup (продолжение бессмысленно), `t.Errorf` — для assertion failures
- Моки — простые структуры, реализующие интерфейсы (без mock-фреймворков)
- Тестируем публичный API, не детали реализации
- Имена тестов: `TestFunctionName_Scenario` (например `TestCreateAccount_ValidInput`, `TestCreateAccount_DuplicateName`)
- Имена кейсов в таблицах — описательные: `"creates root asset account"`, а не `"test1"`

### 13.2 Что тестируем

#### Repository (интеграционные тесты с SQLite in-memory)

Файл: `internal/repository/sqlite/account_repository_test.go`

Используем реальную SQLite БД в памяти (`:memory:`) — SQLite достаточно лёгкий, моки не нужны.

**Setup helper:**

```go
func setupTestDB(t *testing.T) *sqlx.DB {
    t.Helper()
    db, err := sqlx.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("failed to open test db: %v", err)
    }
    // Применить миграции
    // Вставить seed-данные currencies
    return db
}
```

**AccountRepository — тест-кейсы:**

| Тест | Кейсы |
|------|-------|
| `TestAccountRepo_Create` | успешное создание; дубликат кода — ошибка; несуществующий currency_id — ошибка; несуществующий parent_id — ошибка |
| `TestAccountRepo_GetByID` | существующий счёт; несуществующий ID |
| `TestAccountRepo_GetByCode` | существующий код; несуществующий код |
| `TestAccountRepo_GetAll` | пустая БД; несколько счетов разных типов |
| `TestAccountRepo_GetByType` | фильтрация по типу; тип без счетов — пустой слайс |
| `TestAccountRepo_GetChildren` | счёт с субсчетами; счёт без субсчетов — пустой слайс |
| `TestAccountRepo_Update` | успешное обновление; обновление updated_at |
| `TestAccountRepo_Delete` | успешное удаление; удаление несуществующего |
| `TestAccountRepo_Deactivate` | is_active становится false |
| `TestAccountRepo_GetMaxCodeByType` | тип с несколькими счетами; тип без счетов — nil |
| `TestAccountRepo_GetMaxSubCode` | родитель с субсчетами; родитель без субсчетов — nil |
| `TestAccountRepo_HasChildren` | с детьми — true; без детей — false |

**CurrencyRepository — тест-кейсы:**

| Тест | Кейсы |
|------|-------|
| `TestCurrencyRepo_GetAll` | возвращает все seed-валюты |
| `TestCurrencyRepo_GetByID` | существующая валюта; несуществующий ID |

#### Service (unit-тесты с моками)

Файл: `internal/service/account_service_test.go`

Используем mock-реализации репозиториев:

```go
type mockAccountRepo struct {
    accounts    map[int64]*entity.Account
    nextID      int64
    err         error // для имитации ошибок БД
}

type mockCurrencyRepo struct {
    currencies map[int64]*entity.Currency
    err        error
}
```

**AccountService — тест-кейсы:**

| Тест | Кейсы |
|------|-------|
| `TestCreateAccount_RootAccount` | создание корневого счёта каждого типа; код генерируется верно (первый — X010, второй — X020) |
| `TestCreateAccount_SubAccount` | создание субсчёта; код = родительский XYZ + N; тип наследуется от родителя |
| `TestCreateAccount_Validation` | пустое имя — ошибка; невалидный тип — ошибка; несуществующая валюта — ошибка; несуществующий родитель — ошибка; тип субсчёта ≠ типу родителя — ошибка |
| `TestCreateAccount_CodeLimits` | превышение 99 счетов на тип — ошибка `CODE_LIMIT_EXCEEDED`; превышение 9 субсчетов — ошибка |
| `TestGetAccountList` | группировка по типу; порядок групп (asset → liability → equity → income → expense); подстановка currencyCode и parentName |
| `TestGetAccount` | существующий счёт — view с заполненными полями; несуществующий — ошибка `NOT_FOUND` |
| `TestUpdateAccount` | успешное обновление name, description, currencyId; невалидные данные — ошибка |
| `TestDeleteAccount` | счёт без детей — hard delete; счёт с детьми — ошибка `HAS_CHILDREN` |
| `TestGetCurrencies` | возвращает список CurrencyView |

#### Автогенерация кодов (unit-тесты, отдельный фокус)

Если логика генерации кода вынесена в отдельную функцию — тестируем её изолированно:

| Тест | Кейсы |
|------|-------|
| `TestGenerateCode_FirstRoot` | первый счёт типа asset → `"1010"` |
| `TestGenerateCode_NextRoot` | после `"1030"` → `"1040"` |
| `TestGenerateCode_FirstSub` | субсчёт к `"1010"` → `"1011"` |
| `TestGenerateCode_NextSub` | после `"1013"` → `"1014"` |
| `TestGenerateCode_TypeMapping` | asset→1, liability→2, equity→3, income→4, expense→5 |

### 13.3 Паттерн тестов (шаблон)

```go
func TestCreateAccount_Validation(t *testing.T) {
    tests := []struct {
        name    string
        req     view.AccountCreateRequest
        wantErr string // код ошибки или пустая строка
    }{
        {
            name:    "empty name returns validation error",
            req:     view.AccountCreateRequest{Name: "", AccountType: "asset", CurrencyID: 1},
            wantErr: "VALIDATION_ERROR",
        },
        {
            name:    "invalid account type returns validation error",
            req:     view.AccountCreateRequest{Name: "Test", AccountType: "invalid", CurrencyID: 1},
            wantErr: "VALIDATION_ERROR",
        },
        // ...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            svc := setupTestService() // с моками
            _, err := svc.CreateAccount(tt.req)

            if tt.wantErr == "" {
                if err != nil {
                    t.Fatalf("unexpected error: %v", err)
                }
                return
            }

            if err == nil {
                t.Fatal("expected error, got nil")
            }
            var appErr *service.AppError
            if !errors.As(err, &appErr) {
                t.Fatalf("expected AppError, got %T: %v", err, err)
            }
            if appErr.Code != tt.wantErr {
                t.Errorf("error code = %q, want %q", appErr.Code, tt.wantErr)
            }
        })
    }
}
```

### 13.4 Структура тестовых файлов

```
internal/
├── repository/
│   └── sqlite/
│       ├── account_repository.go
│       ├── account_repository_test.go
│       ├── currency_repository.go
│       ├── currency_repository_test.go
│       └── testhelpers_test.go        # setupTestDB и общие хелперы
├── service/
│   ├── account_service.go
│   ├── account_service_test.go
│   └── mock_test.go                   # mock-реализации репозиториев
└── database/
    ├── migrator.go
    └── migrator_test.go               # тест apply + rollback на :memory:
```

### 13.5 Запуск тестов

```bash
# Все тесты
go test ./...

# Конкретный пакет
go test ./internal/service/

# Конкретный тест
go test ./internal/service/ -run TestCreateAccount_Validation

# С покрытием
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## 14. Важные ограничения на этом этапе

- **Транзакций (проводок) нет** — удаление всегда hard delete
- **Нет мультивалютных операций** — валюта просто атрибут счёта
- **Нет аутентификации** — десктопное приложение, один пользователь
- **Нет экспорта/импорта** плана счетов
- **CRUD для валют не реализуется** — только seed-данные
