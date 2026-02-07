# FinTrack - Система учёта личных финансов

## Описание

Десктопное приложение для ведения учёта личных финансов на основе принципа двойной записи. Построено на Wails v2 с бэкендом на Go и фронтендом на Vue 3 + TypeScript.

## Реализованные модули

### ✅ Модуль "План счетов" (Chart of Accounts)

Полнофункциональный CRUD модуль для управления иерархическим планом счетов с автоматической генерацией кодов.

**Основные возможности:**
- Создание, редактирование, удаление счетов
- Автоматическая генерация 4-значных кодов (формат XYZN)
- 5 типов счетов: активы, обязательства, капитал, доходы, расходы
- Поддержка иерархии (корневые счета + субсчета)
- 4 валюты: USD, EUR, RUB, RSD
- Валидация и ограничения (99 корневых счетов, 9 субсчетов на родителя)

## Требования

- Go 1.23+
- Node.js 16+
- Wails v2.11.0
- SQLite3

## Установка

1. Клонировать репозиторий:
```bash
cd /home/ted/progs/golang/fintrack
```

2. Установить зависимости Go:
```bash
go mod download
```

3. Установить зависимости фронтенда:
```bash
cd frontend
npm install
cd ..
```

## Запуск

### Режим разработки
```bash
wails dev
```

### Сборка для продакшена
```bash
wails build
```

Собранное приложение будет в папке `build/bin/`

## Структура проекта

```
fintrack/
├── main.go                          # Точка входа приложения
├── migrations/                      # SQL миграции
│   ├── 001_create_initial_tables.up.sql
│   └── 001_create_initial_tables.down.sql
├── internal/
│   ├── database/                    # Инициализация БД и миграции
│   │   ├── database.go
│   │   └── migrator.go
│   ├── entity/                      # Доменные модели
│   │   ├── account.go
│   │   └── currency.go
│   ├── repository/                  # Слой доступа к данным
│   │   ├── account_repository.go
│   │   ├── currency_repository.go
│   │   └── sqlite/
│   │       ├── account_repository.go
│   │       └── currency_repository.go
│   ├── service/                     # Бизнес-логика
│   │   ├── account_service.go
│   │   └── errors.go
│   └── view/                        # DTO для API
│       ├── account_view.go
│       └── currency_view.go
└── frontend/
    └── src/
        ├── components/accounts/     # Vue компоненты
        │   ├── AccountRow.vue
        │   ├── AccountGroup.vue
        │   ├── AccountTable.vue
        │   ├── AccountFormModal.vue
        │   └── DeleteConfirmModal.vue
        ├── views/
        │   └── AccountsPage.vue     # Главная страница
        └── types/
            └── account.ts           # TypeScript типы

```

## База данных

База данных SQLite создаётся автоматически при первом запуске:
```
~/.fintrack/fintrack.db
```

### Схема БД

**Таблица `accounts`:**
- `id` - Первичный ключ
- `code` - 4-значный код (уникальный)
- `name` - Название счёта
- `account_type` - Тип: asset, liability, equity, income, expense
- `currency_id` - Валюта (FK to currencies)
- `parent_id` - Родительский счёт (FK to accounts, nullable)
- `description` - Описание
- `is_active` - Активен ли счёт
- `created_at`, `updated_at` - Временные метки

**Таблица `currencies`:**
- `id` - Первичный ключ
- `code` - Код валюты (USD, EUR, RUB, RSD)
- `name` - Полное название
- `symbol` - Символ ($, €, ₽)
- `decimal_places` - Количество знаков после запятой

## Тестирование

### Запуск всех тестов
```bash
go test ./... -v
```

### Запуск с покрытием
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Текущее покрытие
- Общее покрытие: **71.4%**
- Database layer: 69.1%
- Repository layer: 87.6%
- Service layer: 78.0%

### Количество тестов
- Всего: **33 теста**
- Database: 6 тестов
- Repository: 14 тестов
- Service: 13 тестов

Все тесты проходят успешно ✅

## Примеры использования

### Создание корневого счёта

1. Нажать "Создать счёт"
2. Выбрать тип: "Активы"
3. Ввести название: "Денежные средства"
4. Выбрать валюту: USD
5. Оставить родителя пустым
6. Добавить описание (опционально)
7. Нажать "Создать"

Результат: счёт с кодом **1010**

### Создание субсчёта

1. Нажать кнопку ➕ на счёте 1010
2. Ввести название: "Касса"
3. Выбрать валюту: RUB
4. Нажать "Создать"

Результат: счёт с кодом **1011**

### Генерация кодов

**Корневые счета:**
- Активы: 1010, 1020, 1030, ...
- Обязательства: 2010, 2020, 2030, ...
- Капитал: 3010, 3020, 3030, ...
- Доходы: 4010, 4020, 4030, ...
- Расходы: 5010, 5020, 5030, ...

**Субсчета (родитель 1010):**
- Первый: 1011
- Второй: 1012
- Третий: 1013
- ...
- Девятый: 1019

## Ограничения

- Максимум 99 корневых счетов каждого типа
- Максимум 9 субсчетов на один родительский счёт
- Нельзя удалить счёт, у которого есть субсчета
- Коды никогда не переиспользуются (после удаления остаётся пробел)

## API (Wails Bindings)

Доступные методы в фронтенде:

```typescript
// Получить все счета, сгруппированные по типам
GetAccountList(): Promise<AccountGroupView[]>

// Получить один счёт по ID
GetAccount(id: number): Promise<AccountView>

// Создать счёт (код генерируется автоматически)
CreateAccount(req: AccountCreateRequest): Promise<AccountView>

// Обновить счёт (можно изменить: название, валюту, описание)
UpdateAccount(req: AccountUpdateRequest): Promise<AccountView>

// Удалить счёт (только если нет субсчетов)
DeleteAccount(id: number): Promise<void>

// Получить список валют
GetCurrencies(): Promise<CurrencyView[]>
```

## Обработка ошибок

Все ошибки возвращаются в формате:
```typescript
{
  code: string,    // VALIDATION_ERROR, NOT_FOUND, HAS_CHILDREN, etc.
  message: string  // Описание ошибки на русском
}
```

Коды ошибок:
- `VALIDATION_ERROR` - Ошибка валидации входных данных
- `NOT_FOUND` - Счёт не найден
- `HAS_CHILDREN` - Нельзя удалить счёт с субсчетами
- `CODE_LIMIT_EXCEEDED` - Превышен лимит кодов
- `INVALID_PARENT` - Неверный родительский счёт

## Разработка

### Архитектура

Приложение построено по слоистой архитектуре:

1. **Database Layer** - SQLite с миграциями
2. **Entity Layer** - Доменные модели
3. **Repository Layer** - Абстракция доступа к данным
4. **Service Layer** - Бизнес-логика
5. **View Layer** - DTO для API
6. **UI Layer** - Vue 3 компоненты

### Паттерны проектирования

- Repository pattern
- Service layer pattern
- DTO pattern
- Mock repositories для тестирования
- Embedded FS для миграций

### Добавление новых миграций

1. Создать файлы в `migrations/`:
   - `002_название_миграции.up.sql`
   - `002_название_миграции.down.sql`

2. При запуске приложения миграции применятся автоматически

3. Откат миграции (если нужно):
```go
database.Rollback(db, 1) // откатить последнюю миграцию
```

## Устранение неполадок

### База данных заблокирована
```bash
# Проверить процессы, использующие БД
lsof ~/.fintrack/fintrack.db

# Убить процессы если нужно
```

### Сброс базы данных
```bash
# Удалить БД и запустить заново
rm -rf ~/.fintrack/
wails dev
```

### Пересоздать bindings
```bash
wails generate module
```

## Будущие возможности

- [ ] Модуль транзакций и проводок
- [ ] Журнал операций
- [ ] Отчёты (Баланс, P&L)
- [ ] Экспорт/импорт плана счетов
- [ ] Поиск и фильтрация счетов
- [ ] Мультивалютные операции
- [ ] Бюджетирование
- [ ] Аналитика

## Лицензия

MIT

## Контакты

Вопросы и предложения: [GitHub Issues](https://github.com/yourusername/fintrack/issues)

---

**Версия:** 0.1.0
**Дата:** 2026-02-07
**Статус:** ✅ Готово к использованию
