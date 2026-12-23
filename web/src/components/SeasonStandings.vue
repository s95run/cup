<script setup lang="ts">
import { computed, ref } from "vue";
import type { Standing } from "../types";
import { visibleRows } from "../domain/home";
const props = defineProps<{rows:Standing[]; ids:number[]; min:number; finished:boolean}>();
const full = ref(false);
const shown = computed(() => visibleRows(props.rows,props.ids,full.value));
const expanded = ref(0);
</script>

<template>
  <section class="mt-6">
    <h2 class="text-lg sm:text-xl mb-3">{{ finished ? 'Итоговый' : 'Общий' }} зачёт</h2>
    <p v-if="!rows.length">Пока нет команд в зачёте. Минимум этапов для участия — {{ min }}.</p>
    <table v-else class="w-full text-left text-sm sm:text-base tabular-nums">
      <thead class="text-ink-muted text-sm">
        <tr><th>№</th><th>Команда</th><th class="text-right">Этапы</th><th class="text-right">Очки</th></tr>
      </thead>
      <tbody v-for="r in shown" :key="r.team_id" class="border-b border-line"
        :class="{'bg-accent-subtle':ids.includes(r.team_id)}">
        <tr>
          <td class="px-1">{{ r.place }}</td>
          <td class="p-2"><router-link :to="'/teams/'+r.slug">{{ r.name }}</router-link>
            <span v-if="ids.includes(r.team_id)" class="text-accent"> · вы</span>
          </td>
          <td class="text-right">{{ r.stages }}</td>
          <td class="text-right whitespace-nowrap">
            <button class="font-bold min-w-11" :aria-expanded="expanded===r.team_id"
              :aria-label="r.points+' очков, детализация '+r.name"
              @click="expanded=expanded===r.team_id ? 0 : r.team_id">
              {{ r.points }} {{ expanded===r.team_id ? '−' : '+' }}
            </button>
          </td>
        </tr>
        <tr v-if="expanded===r.team_id">
          <td colspan="4" class="p-2 text-right text-sm">Базовые {{ r.base_points }} · Дополнительные {{ r.bonus_points }}</td>
        </tr>
      </tbody>
    </table>
    <button v-if="rows.length>10" @click="full=!full">{{ full ? 'Свернуть ↑' : 'Все команды ↓' }}</button>
  </section>
</template>
