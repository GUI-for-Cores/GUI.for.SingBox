<script setup lang="ts" generic="T extends string | number | boolean">
import { useI18n } from 'vue-i18n'

interface Props {
  options?: readonly { label: string; value: NoInfer<T> }[]
  size?: 'default' | 'small'
}

const model = defineModel<T>({ required: true })

withDefaults(defineProps<Props>(), {
  options: () => [],
  size: 'default',
})

const emits = defineEmits<{ change: [value: T, oldValue: T] }>()

const { t } = useI18n()

const handleSelect = (val: T) => {
  const oldValue = model.value
  if (oldValue === val) {
    return
  }
  model.value = val
  emits('change', val, oldValue)
}
</script>

<template>
  <div
    :class="[size]"
    class="gui-radio inline-flex rounded-full text-12 overflow-hidden"
    role="radiogroup"
  >
    <div
      v-for="o in options"
      :key="o.value.toString()"
      v-tips.slow="o.label"
      :aria-checked="o.value === model"
      :class="{ active: o.value === model }"
      class="gui-radio-button cursor-pointer px-12 py-6 duration-200 line-clamp-1 break-all"
      role="radio"
      @click="handleSelect(o.value)"
    >
      {{ t(o.label) }}
    </div>
  </div>
</template>

<style lang="less" scoped>
.gui-radio {
  border: 1px solid var(--primary-color);
  &-button {
    color: var(--radio-normal-color);
    background-color: var(--radio-normal-bg);
    border-left: 1px solid var(--primary-color);
    &:nth-child(1) {
      border-left: none;
    }
    &:hover {
      color: var(--radio-normal-hover-color);
    }
  }
  .active {
    color: var(--radio-primary-color);
    background-color: var(--radio-primary-bg);
    &:hover {
      background-color: var(--radio-primary-hover-bg);
    }
    &:active {
      background-color: var(--radio-primary-active-bg);
    }
  }
}

.small {
  .gui-radio-button {
    font-size: 10px;
    padding: 4px 8px;
  }
}
</style>
