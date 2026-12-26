<script setup lang="ts">
defineOptions({ name: 'StatusHistoryPage' })
import { useQuery } from '@pinia/colada'
import { ArrowLeft, ArrowRight } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import AudioSplash from '@/components/status/AudioSplash.vue'
import StatusFooter from '@/components/status/StatusFooter.vue'
import StatusHeader from '@/components/status/StatusHeader.vue'
import YearSelect from '@/components/status/YearSelect.vue'
import { fetchEventFeed } from '@/services/status.service'

const weekOffset = ref(0)
const selectedYear = ref(new Date().getUTCFullYear())

const range = computed(() => {
  const now = new Date()
  const base =
    selectedYear.value < now.getUTCFullYear()
      ? new Date(Date.UTC(selectedYear.value, 11, 31, 23, 59, 59))
      : now
  const end = new Date(base)
  end.setUTCDate(end.getUTCDate() - weekOffset.value * 7)
  const start = new Date(end)
  start.setUTCDate(start.getUTCDate() - 7)
  return {
    from: start.toISOString(),
    to: end.toISOString(),
    label: `${start.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })} – ${end.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })}`,
  }
})

const { data: feed, isPending } = useQuery({
  key: () => ['public-history', selectedYear.value, weekOffset.value],
  query: () => fetchEventFeed(range.value.from, range.value.to, selectedYear.value),
})
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <AudioSplash />
    <StatusHeader title="Lifetime Status" subtitle="Updates history view" />

    <main class="max-w-[980px] w-full mx-auto px-4 flex-1">
      <div class="mb-4">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1.5 text-[13px] font-medium text-[#687790] dark:text-[#94a3b8] hover:text-[#131a26] dark:hover:text-white transition-colors"
        >
          <ArrowLeft class="w-4 h-4" />
          <span>See the current status</span>
        </RouterLink>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-4 mb-5">
        <h2 class="text-[22px] font-bold text-[#131a26] dark:text-white m-0">
          Status update history
        </h2>

        <div class="flex flex-wrap items-center gap-2">
          <YearSelect v-model="selectedYear" />
          <button
            type="button"
            class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[#131a26] dark:text-white cursor-pointer"
            @click="weekOffset += 1"
          >
            <ArrowLeft class="w-4 h-4" />
          </button>
          <div
            class="px-3 py-1.5 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] text-[13px] font-medium text-[#131a26] dark:text-white"
          >
            {{ range.label }}
          </div>
          <button
            type="button"
            class="p-2 rounded-lg border border-[#e5e5e5] dark:border-[#243044] bg-white dark:bg-[#131a26] hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] text-[#131a26] dark:text-white disabled:opacity-40 cursor-pointer"
            :disabled="weekOffset === 0"
            @click="weekOffset = Math.max(0, weekOffset - 1)"
          >
            <ArrowRight class="w-4 h-4" />
          </button>
        </div>
      </div>

      <div id="weekly-feed" class="status-card p-6">
        <div v-if="isPending" class="py-8 text-center text-[14px] text-[#687790] dark:text-[#94a3b8]">
          Loading history...
        </div>
        <div
          v-else-if="!feed || (feed.announcements.length === 0 && feed.events.length === 0)"
          class="py-8 text-center text-[14px] text-[#687790] dark:text-[#94a3b8]"
        >
          No updates for this date.
        </div>
        <div v-else class="divide-y divide-[#e5e5e5] dark:divide-[#243044]">
          <div v-for="ev in feed.events" :key="ev.id" class="py-4 first:pt-0 last:pb-0">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2.5">
                <span
                  class="px-2 py-0.5 rounded text-[11px] font-bold uppercase"
                  :class="
                    ev.class === 'danger'
                      ? 'bg-[#df484a]/10 text-[#df484a]'
                      : 'bg-[#3bd671]/15 text-[#26b859]'
                  "
                >
                  {{ ev.label }}
                </span>
                <RouterLink
                  :to="`/server/${ev.monitor_id}`"
                  class="font-bold text-[#131a26] dark:text-white hover:underline"
                >
                  {{ ev.monitor_name }}
                </RouterLink>
              </div>
              <span class="text-[13px] text-[#687790] dark:text-[#94a3b8]">{{ ev.date }}</span>
            </div>
            <p class="mt-1.5 text-[14px] text-[#687790] dark:text-[#94a3b8]">
              <strong class="text-[#131a26] dark:text-white">
                <template v-if="ev.reason_code">{{ ev.reason_code }} </template>{{ ev.reason_short }}
              </strong>
              — {{ ev.reason_full }}
              <span v-if="ev.duration && ev.duration !== '0 seconds'" class="ml-1">
                (Duration: {{ ev.duration }})
              </span>
            </p>
          </div>
        </div>
      </div>
    </main>

    <StatusFooter :simple="true" />
  </div>
</template>
