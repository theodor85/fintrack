<template>
  <div class="accounts-page">
    <div class="page-header">
      <h1>План счетов</h1>
      <button @click="openCreateForm" class="btn-create">+ Создать счёт</button>
    </div>

    <div v-if="loading" class="loading">Загрузка...</div>

    <div v-else-if="error" class="error">
      {{ error }}
    </div>

    <AccountTable
      v-else
      :groups="accountGroups"
      @edit="openEditForm"
      @delete="openDeleteConfirm"
      @addSub="openCreateSubForm"
    />

    <AccountFormModal
      :show="showFormModal"
      :mode="formMode"
      :account="editingAccount"
      :currencies="currencies"
      :parent-accounts="allAccounts"
      @submit="handleFormSubmit"
      @cancel="closeFormModal"
    />

    <DeleteConfirmModal
      :show="showDeleteModal"
      :account-name="deletingAccount?.name || ''"
      @confirm="handleDeleteConfirm"
      @cancel="closeDeleteModal"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import type { AccountView, AccountGroupView, CurrencyView, AccountCreateRequest, AccountUpdateRequest } from '../types/account'
import AccountTable from '../components/accounts/AccountTable.vue'
import AccountFormModal from '../components/accounts/AccountFormModal.vue'
import DeleteConfirmModal from '../components/accounts/DeleteConfirmModal.vue'
import {
  GetAccountList,
  GetCurrencies,
  CreateAccount,
  UpdateAccount,
  DeleteAccount
} from '../../wailsjs/go/service/AccountService'

// State
const loading = ref(false)
const error = ref<string | null>(null)
const accountGroups = ref<AccountGroupView[]>([])
const currencies = ref<CurrencyView[]>([])

// Form state
const showFormModal = ref(false)
const formMode = ref<'create' | 'edit'>('create')
const editingAccount = ref<AccountView | undefined>()
const createParentId = ref<number | undefined>(undefined)

// Delete state
const showDeleteModal = ref(false)
const deletingAccount = ref<AccountView | undefined>()

// Computed
const allAccounts = computed(() => {
  const accounts: AccountView[] = []
  accountGroups.value.forEach(group => {
    accounts.push(...group.accounts)
  })
  return accounts
})

// Load data
const loadData = async () => {
  loading.value = true
  error.value = null

  try {
    const [groups, currs] = await Promise.all([
      GetAccountList(),
      GetCurrencies()
    ])

    accountGroups.value = groups
    currencies.value = currs
  } catch (e) {
    error.value = `Ошибка загрузки данных: ${e}`
  } finally {
    loading.value = false
  }
}

// Form handlers
const openCreateForm = () => {
  formMode.value = 'create'
  editingAccount.value = undefined
  createParentId.value = undefined
  showFormModal.value = true
}

const openCreateSubForm = (parent: AccountView) => {
  formMode.value = 'create'
  editingAccount.value = undefined
  createParentId.value = parent.id
  showFormModal.value = true
}

const openEditForm = (account: AccountView) => {
  formMode.value = 'edit'
  editingAccount.value = account
  showFormModal.value = true
}

const closeFormModal = () => {
  showFormModal.value = false
  editingAccount.value = undefined
  createParentId.value = undefined
}

const handleFormSubmit = async (request: AccountCreateRequest | AccountUpdateRequest) => {
  try {
    if ('accountType' in request) {
      // Create request
      const createReq = request as AccountCreateRequest
      // If we have a parent ID from the "add sub" action, use it
      if (createParentId.value !== undefined) {
        createReq.parentId = createParentId.value
      }
      await CreateAccount(createReq)
    } else {
      // Update request
      await UpdateAccount(request as AccountUpdateRequest)
    }

    closeFormModal()
    await loadData()
  } catch (e: any) {
    if (e.code) {
      // AppError from backend
      const errorMessages: Record<string, string> = {
        'VALIDATION_ERROR': 'Ошибка валидации: ' + e.message,
        'CODE_LIMIT_EXCEEDED': 'Превышен лимит: ' + e.message,
        'INVALID_PARENT': 'Неверный родительский счёт: ' + e.message,
        'HAS_CHILDREN': 'Невозможно удалить: ' + e.message
      }
      error.value = errorMessages[e.code] || e.message
    } else {
      error.value = `Ошибка сохранения: ${e}`
    }

    // Clear error after 5 seconds
    setTimeout(() => {
      error.value = null
    }, 5000)
  }
}

// Delete handlers
const openDeleteConfirm = (account: AccountView) => {
  deletingAccount.value = account
  showDeleteModal.value = true
}

const closeDeleteModal = () => {
  showDeleteModal.value = false
  deletingAccount.value = undefined
}

const handleDeleteConfirm = async () => {
  if (!deletingAccount.value) return

  try {
    await DeleteAccount(deletingAccount.value.id)
    closeDeleteModal()
    await loadData()
  } catch (e: any) {
    closeDeleteModal()

    if (e.code) {
      const errorMessages: Record<string, string> = {
        'HAS_CHILDREN': 'Невозможно удалить счёт с субсчетами',
        'NOT_FOUND': 'Счёт не найден'
      }
      error.value = errorMessages[e.code] || e.message
    } else {
      error.value = `Ошибка удаления: ${e}`
    }

    // Clear error after 5 seconds
    setTimeout(() => {
      error.value = null
    }, 5000)
  }
}

// Load data on mount
onMounted(() => {
  loadData()
})
</script>

<style scoped>
.accounts-page {
  padding: 24px;
  max-width: 1400px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

h1 {
  color: #333;
  margin: 0;
}

.btn-create {
  background-color: #1976d2;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: background-color 0.2s;
}

.btn-create:hover {
  background-color: #1565c0;
}

.loading {
  text-align: center;
  padding: 40px;
  color: #666;
  font-size: 1.1em;
}

.error {
  background-color: #ffebee;
  color: #c62828;
  padding: 16px;
  border-radius: 4px;
  margin-bottom: 16px;
  border-left: 4px solid #c62828;
}
</style>
