<script setup lang="ts">
import { useQuery } from '@pinia/colada'
import { ChevronDown } from 'lucide-vue-next'
import { computed } from 'vue'
import { fetchAvailableYears } from '@/services/status.service'

const modelValue = defineModel<number>({ required: true })

const { data: yearsData } = useQuery({
  key: () => ['public-available-years'],
  query: () => fetchAvailableYears(),
})

const years = computed(() => yearsData.value?.years ?? [new Date().getUTCFullYear()])
</script>

<template>
  <div class="relative inline-block">
    <select
      aria-label="Select Year"
      :value="modelValue"
      class="appearance-none pl-3 pr-9 py-1.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[13px] font-medium text-[#131a26] dark:text-white focus:border-[#10b981] focus:outline-none cursor-pointer"
      @change="modelValue = Number(($event.target as HTMLSelectElement).value)"
    >
      <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
    </select>
    <ChevronDown
      class="w-4 h-4 text-[#687790] dark:text-[#94a3b8] pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2"
    />
  </div>
</template>
