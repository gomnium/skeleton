<script setup lang="ts">
import { VChip } from 'vuetify/components'
import { GomniumGridPage, useTranslate, type ApplicationViewProps, type GridRow } from '@gomnium/vue'
const props = defineProps<ApplicationViewProps>()
const t = useTranslate()
function deleteMessage({ values }: GridRow) {
  const name = [values.first_name, values.last_name].filter(Boolean).join(' ')
  return t('directory.employee_delete', undefined, { Name: name || t('directory.this_employee') })
}
</script>
<template>
  <GomniumGridPage v-bind="props" hide-quick-search :delete-message="deleteMessage">
    <template #cell-status="{value, field}"><VChip size="small" :color="value === 'active' ? 'primary' : undefined">{{ t(field.choices?.find(c => c.value === value)?.labelKey, String(value)) }}</VChip></template>
  </GomniumGridPage>
</template>
