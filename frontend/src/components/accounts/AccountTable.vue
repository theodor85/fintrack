<template>
  <div class="account-table-container">
    <div class="table-header">
      <div class="header-cell code">Код</div>
      <div class="header-cell name">Название</div>
      <div class="header-cell currency">Валюта</div>
      <div class="header-cell description">Описание</div>
      <div class="header-cell actions">Действия</div>
    </div>

    <AccountGroup
      v-for="group in groups"
      :key="group.accountType"
      :group="group"
      @edit="$emit('edit', $event)"
      @delete="$emit('delete', $event)"
      @addSub="$emit('addSub', $event)"
    />
  </div>
</template>

<script setup lang="ts">
import type { AccountGroupView, AccountView } from '../../types/account'
import AccountGroup from './AccountGroup.vue'

defineProps<{
  groups: AccountGroupView[]
}>()

defineEmits<{
  (e: 'edit', account: AccountView): void
  (e: 'delete', account: AccountView): void
  (e: 'addSub', account: AccountView): void
}>()
</script>

<style scoped>
.account-table-container {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 16px;
}

.table-header {
  display: grid;
  grid-template-columns: 100px 1fr 100px 1fr 120px;
  gap: 8px;
  padding: 12px 8px;
  background-color: #f5f5f5;
  border-radius: 4px;
  margin-bottom: 16px;
  font-weight: 600;
  color: #555;
}

.header-cell {
  padding: 0 8px;
}

.header-cell.code {
  text-align: left;
}

.header-cell.currency {
  text-align: center;
}

.header-cell.actions {
  text-align: right;
}
</style>
