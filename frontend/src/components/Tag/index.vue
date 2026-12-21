<script setup lang="ts">
import { ref } from 'vue'

interface Props {
  color?: 'cyan' | 'green' | 'red' | 'default' | 'primary' | 'orange' | 'gold' | 'blue' | 'purple'
  size?: 'small' | 'default'
  closeable?: boolean
  bordered?: boolean
}

withDefaults(defineProps<Props>(), {
  color: 'default',
  closable: false,
  size: 'default',
  bordered: true,
})

const emit = defineEmits(['close'])

const show = ref(true)
const handleClose = () => {
  emit('close')
  show.value = false
}
</script>

<template>
  <div
    v-if="show"
    :class="['color-' + color, 'size-' + size, { borderless: !bordered }]"
    class="gui-tag px-8 mx-4 rounded-6 inline-block text-12 whitespace-nowrap inline-flex items-center"
  >
    <slot></slot>
    <Icon
      v-if="closeable"
      :aria-label="$t('common.close')"
      :size="size === 'small' ? 12 : 14"
      class="ml-2"
      icon="close"
      role="button"
      @click="handleClose"
    />
  </div>
</template>

<style lang="less" scoped>
.color-cyan {
  color: #22a3a7;
  background-color: #e6fffb;
  border: 1px solid #22a3a7;
}
.color-green {
  color: #389e0d;
  background-color: #f6ffed;
  border: 1px solid #389e0d;
}
.color-red {
  color: #d52e3b;
  background-color: #fff1f0;
  border: 1px solid #d52e3b;
}
.color-default {
  color: #3d3d3d;
  background-color: #ffffff;
  border: 1px solid #898989;
}
.color-primary {
  color: var(--btn-primary-color);
  background-color: var(--primary-color);
  border: 1px solid var(--secondary-color);
}
.color-orange {
  color: #d46b08;
  background-color: #fff7e6;
  border: 1px solid #d46b08;
}
.color-gold {
  color: #d48806;
  background-color: #fffbe6;
  border: 1px solid #d48806;
}
.color-blue {
  color: #0958d9;
  background-color: #e6f4ff;
  border: 1px solid #0958d9;
}
.color-purple {
  color: #531dab;
  background-color: #f9f0ff;
  border: 1px solid #531dab;
}

.gui-tag.borderless {
  border: none;
}

.size-small {
  padding: 0 4px;
  margin: 0 2px;
  font-size: 10px;
}
</style>
