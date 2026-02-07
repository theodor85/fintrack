<template>
  <div class="account-group">
    <h3 class="group-title">{{ group.accountTypeName }}</h3>
    <table class="accounts-table">
      <tbody>
        <template v-for="account in rootAccounts" :key="account.id">
          <AccountRow
            :account="account"
            :is-sub-account="false"
            @edit="$emit('edit', account)"
            @delete="$emit('delete', account)"
            @addSub="$emit('addSub', account)"
          />
          <AccountRow
            v-for="subAccount in getSubAccounts(account.id)"
            :key="subAccount.id"
            :account="subAccount"
            :is-sub-account="true"
            @edit="$emit('edit', subAccount)"
            @delete="$emit('delete', subAccount)"
            @addSub="$emit('addSub', subAccount)"
          />
        </template>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { AccountGroupView, AccountView } from '../../types/account'
import AccountRow from './AccountRow.vue'

const props = defineProps<{
  group: AccountGroupView
}>()

defineEmits<{
  (e: 'edit', account: AccountView): void
  (e: 'delete', account: AccountView): void
  (e: 'addSub', account: AccountView): void
}>()

const rootAccounts = computed(() =>
  props.group.accounts.filter(a => a.parentId === null)
)

const getSubAccounts = (parentId: number) =>
  props.group.accounts.filter(a => a.parentId === parentId)
</script>

<style scoped>
.account-group {
  margin-bottom: 32px;
}

.group-title {
  color: #1976d2;
  font-size: 1.2em;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 2px solid #1976d2;
}

.accounts-table {
  width: 100%;
  border-collapse: collapse;
}
</style>
