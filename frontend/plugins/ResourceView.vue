<script setup lang="ts">
import { computed } from 'vue'
import { VChip } from 'vuetify/components'
import type { ApplicationViewProps, FormContext } from '@gomnium/vue'
import { GomniumGrid, gridSource, useTranslate } from '@gomnium/vue'
import { employeeDeleteMessage, employeeForm, resources } from '../resources.js'
const props = defineProps<ApplicationViewProps>()
const t = useTranslate()
const resource = computed(() => resources.find(r => r.id === props.page))
const source = computed(() => resource.value && gridSource(props.client, resource.value))
function prepareForm(context: FormContext) { return employeeForm(context, props.session.permissions) }
</script>
<template>
  <GomniumGrid v-if="resource && source" :key="resource.id" :source="source" :detail-route="resource.detailRoute" hide-quick-search
    :editor-presentation="resource.id === 'employees' ? 'page' : 'dialog'"
    :editor-layout-user="session.user.id"
    :prepare-form="resource.id === 'employees' ? prepareForm : undefined"
    :delete-message="resource.id === 'employees' ? row => employeeDeleteMessage(row, t) : undefined" panel>
    <template #cell-status="{value, field}"><VChip size="small" :color="value === 'active' ? 'primary' : undefined">{{ t(field.choices?.find(c => c.value === value)?.labelKey, String(value)) }}</VChip></template>
  </GomniumGrid>
</template>
