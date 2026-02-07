<template>
  <tr :class="{ 'sub-account': isSubAccount }">
    <td class="code-cell">{{ account.code }}</td>
    <td class="name-cell">
      <span :style="{ paddingLeft: isSubAccount ? '20px' : '0' }">
        {{ account.name }}
      </span>
    </td>
    <td class="currency-cell">{{ account.currencyCode }}</td>
    <td class="description-cell">{{ account.description }}</td>
    <td class="actions-cell">
      <button @click="$emit('edit', account)" class="btn-edit" title="Редактировать">
        ✏️
      </button>
      <button @click="$emit('addSub', account)" class="btn-add" title="Добавить субсчёт">
        ➕
      </button>
      <button @click="$emit('delete', account)" class="btn-delete" title="Удалить">
        🗑️
      </button>
    </td>
  </tr>
</template>

<script setup lang="ts">
import type { AccountView } from '../../types/account'

defineProps<{
  account: AccountView
  isSubAccount: boolean
}>()

defineEmits<{
  (e: 'edit', account: AccountView): void
  (e: 'delete', account: AccountView): void
  (e: 'addSub', account: AccountView): void
}>()
</script>

<style scoped>
tr {
  border-bottom: 1px solid #e0e0e0;
}

tr:hover {
  background-color: #f5f5f5;
}

.sub-account {
  background-color: #fafafa;
  font-size: 0.95em;
}

td {
  padding: 12px 8px;
}

.code-cell {
  font-family: 'Courier New', monospace;
  font-weight: 600;
  color: #333;
}

.name-cell {
  font-weight: 500;
}

.currency-cell {
  text-align: center;
  color: #666;
}

.description-cell {
  color: #777;
  font-size: 0.9em;
}

.actions-cell {
  text-align: right;
  white-space: nowrap;
}

button {
  background: none;
  border: none;
  cursor: pointer;
  padding: 4px 8px;
  font-size: 1.1em;
  opacity: 0.6;
  transition: opacity 0.2s;
}

button:hover {
  opacity: 1;
}

.btn-edit:hover {
  filter: brightness(1.2);
}

.btn-delete:hover {
  filter: brightness(1.2);
}

.btn-add:hover {
  filter: brightness(1.2);
}
</style>
