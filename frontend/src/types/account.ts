// Re-export Wails-generated types
export type { view as WailsView } from '../../wailsjs/go/models'

// Use Wails-generated types directly to avoid conflicts
import type { view } from '../../wailsjs/go/models'

export type AccountView = view.AccountView
export type AccountGroupView = view.AccountGroupView
export type AccountCreateRequest = view.AccountCreateRequest
export type AccountUpdateRequest = view.AccountUpdateRequest
export type CurrencyView = view.CurrencyView

export const ACCOUNT_TYPES = {
  asset: 'Активы',
  liability: 'Обязательства',
  equity: 'Капитал',
  income: 'Доходы',
  expense: 'Расходы'
} as const

export type AccountType = keyof typeof ACCOUNT_TYPES
