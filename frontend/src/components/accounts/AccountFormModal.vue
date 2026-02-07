<template>
  <div v-if="show" class="modal-overlay" @click.self="$emit('cancel')">
    <div class="modal-content">
      <h2>{{ mode === 'create' ? 'Создать счёт' : 'Редактировать счёт' }}</h2>

      <form @submit.prevent="handleSubmit">
        <div class="form-group">
          <label for="accountType">Тип счёта <span class="required">*</span></label>
          <select
            id="accountType"
            v-model="formData.accountType"
            :disabled="mode === 'edit'"
            required
          >
            <option value="">Выберите тип</option>
            <option value="asset">Активы</option>
            <option value="liability">Обязательства</option>
            <option value="equity">Капитал</option>
            <option value="income">Доходы</option>
            <option value="expense">Расходы</option>
          </select>
        </div>

        <div class="form-group">
          <label for="name">Название <span class="required">*</span></label>
          <input
            id="name"
            v-model="formData.name"
            type="text"
            required
            placeholder="Введите название счёта"
          />
        </div>

        <div class="form-group">
          <label for="currency">Валюта <span class="required">*</span></label>
          <select id="currency" v-model="formData.currencyId" required>
            <option value="">Выберите валюту</option>
            <option v-for="currency in currencies" :key="currency.id" :value="currency.id">
              {{ currency.code }} - {{ currency.name }} ({{ currency.symbol }})
            </option>
          </select>
        </div>

        <div v-if="mode === 'create'" class="form-group">
          <label for="parent">Родительский счёт</label>
          <select id="parent" v-model="formData.parentId">
            <option :value="undefined">Без родителя (корневой счёт)</option>
            <option
              v-for="parent in filteredParentAccounts"
              :key="parent.id"
              :value="parent.id"
            >
              {{ parent.code }} - {{ parent.name }}
            </option>
          </select>
        </div>

        <div class="form-group">
          <label for="description">Описание</label>
          <textarea
            id="description"
            v-model="formData.description"
            rows="3"
            placeholder="Описание счёта (опционально)"
          />
        </div>

        <div class="modal-actions">
          <button type="button" @click="$emit('cancel')" class="btn-cancel">
            Отмена
          </button>
          <button type="submit" class="btn-submit">
            {{ mode === 'create' ? 'Создать' : 'Сохранить' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import type { AccountView, CurrencyView, AccountCreateRequest, AccountUpdateRequest } from '../../types/account'

const props = defineProps<{
  show: boolean
  mode: 'create' | 'edit'
  account?: AccountView
  currencies: CurrencyView[]
  parentAccounts: AccountView[]
}>()

const emit = defineEmits<{
  (e: 'submit', request: AccountCreateRequest | AccountUpdateRequest): void
  (e: 'cancel'): void
}>()

const formData = ref({
  accountType: '',
  name: '',
  currencyId: undefined as number | undefined,
  parentId: undefined as number | undefined,
  description: ''
})

// Filter parent accounts by selected type
const filteredParentAccounts = computed(() => {
  if (!formData.value.accountType) return []
  return props.parentAccounts.filter(
    acc => acc.accountType === formData.value.accountType && acc.parentId === null
  )
})

// Watch for show/account changes to reset form
watch(() => props.show, (newShow) => {
  if (newShow) {
    if (props.mode === 'edit' && props.account) {
      formData.value = {
        accountType: props.account.accountType,
        name: props.account.name,
        currencyId: props.account.currencyId,
        parentId: undefined, // Not editable
        description: props.account.description
      }
    } else {
      formData.value = {
        accountType: '',
        name: '',
        currencyId: undefined,
        parentId: undefined,
        description: ''
      }
    }
  }
})

// Handle form submission
const handleSubmit = () => {
  if (props.mode === 'create') {
    const request: AccountCreateRequest = {
      name: formData.value.name.trim(),
      accountType: formData.value.accountType,
      currencyId: formData.value.currencyId!,
      parentId: formData.value.parentId,
      description: formData.value.description.trim()
    }
    emit('submit', request)
  } else if (props.account) {
    const request: AccountUpdateRequest = {
      id: props.account.id,
      name: formData.value.name.trim(),
      currencyId: formData.value.currencyId!,
      description: formData.value.description.trim()
    }
    emit('submit', request)
  }
}
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  padding: 24px;
  border-radius: 8px;
  max-width: 500px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

h2 {
  margin-top: 0;
  color: #333;
  margin-bottom: 20px;
}

.form-group {
  margin-bottom: 16px;
}

label {
  display: block;
  margin-bottom: 4px;
  color: #555;
  font-weight: 500;
}

.required {
  color: #d32f2f;
}

input[type="text"],
select,
textarea {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  font-family: inherit;
  box-sizing: border-box;
}

input[type="text"]:focus,
select:focus,
textarea:focus {
  outline: none;
  border-color: #1976d2;
}

select:disabled {
  background-color: #f5f5f5;
  cursor: not-allowed;
}

textarea {
  resize: vertical;
}

.modal-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  margin-top: 24px;
}

button {
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: background-color 0.2s;
}

.btn-cancel {
  background-color: #e0e0e0;
  color: #333;
}

.btn-cancel:hover {
  background-color: #d0d0d0;
}

.btn-submit {
  background-color: #1976d2;
  color: white;
}

.btn-submit:hover {
  background-color: #1565c0;
}
</style>
