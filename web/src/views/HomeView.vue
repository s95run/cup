<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { api } from "../api";
import { formatStageDate, registrationCountdown } from "../domain/format";
import { pickFeaturedStage, stageStatusLabel } from "../domain/home";
import { useSession } from "../stores/session";
import type { MyTeam, Season, StageDetail, StageSummary, Standing } from "../types";

const tab = ref<"stages" | "standings">("stages");
const seasons = ref<Season[]>([]);
const year = ref<number | null>(null);
const season = ref<Season | null>(null);
const stages = ref<StageSummary[]>([]);
const standings = ref<Standing[]>([]);
const featuredDetail = ref<StageDetail | null>(null);
const myTeams = ref<MyTeam[]>([]);
const error = ref("");
const now = ref(Date.now());
const session = useSession();

const current = computed(() => seasons.value.find((item) => item.year === year.value) ?? null);
const featured = computed(() => pickFeaturedStage(stages.value, now.value));
const standingsTop = computed(() => standings.value.slice(0, 10));
const personalLine = computed(() => {
  const withStage = myTeams.value.find((team) => team.next_stage);
  if (!withStage?.next_stage) return null;
  if (withStage.relation === "member" && withStage.roster_preview.some((m) => m.is_me)) {
    return {
      text: `Вы в заявке: ${withStage.name} · этап ${withStage.next_stage.stage_number}`,
      to: "/team",
    };
  }
  if (withStage.relation === "captain") {
    const open = new Date(withStage.next_stage.registration_closes_at).getTime() > now.value;
    return {
      text: open ? `Заявка открыта: ${withStage.name}` : `Ваша команда: ${withStage.name}`,
      to: "/team",
    };
  }
  return null;
});

onMounted(async () => {
  window.setInterval(() => {
    now.value = Date.now();
  }, 30_000);
  try {
    if (!session.loaded) await session.load();
    seasons.value = await api<Season[]>("/api/v1/seasons");
    if (seasons.value.length === 0) return;
    year.value = seasons.value[0].year;
    await loadYear();
    if (session.user) {
      myTeams.value = await api<MyTeam[]>("/api/v1/me/teams").catch(() => []);
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : "не удалось загрузить сезон";
  }
});

watch(() => session.user?.user_id, async (id) => {
  if (!id) {
    myTeams.value = [];
    return;
  }
  myTeams.value = await api<MyTeam[]>("/api/v1/me/teams").catch(() => []);
});

async function loadYear() {
  if (year.value == null) return;
  error.value = "";
  featuredDetail.value = null;
  const payload = await api<{ season: Season; stages: StageSummary[] }>(`/api/v1/seasons/${year.value}`);
  season.value = payload.season;
  stages.value = payload.stages ?? [];
  standings.value = await api<Standing[]>(`/api/v1/seasons/${year.value}/standings`);
  const focus = pickFeaturedStage(stages.value, now.value);
  if (focus) {
    featuredDetail.value = await api<StageDetail>(`/api/v1/stages/${focus.id}`).catch(() => null);
  }
}

function featuredCTA(stage: StageSummary): { label: string; to: string } | null {
  const open = stage.status === "upcoming" && new Date(stage.registration_closes_at).getTime() > now.value;
  if (open) return { label: "Подать заявку", to: "/team" };
  return { label: "Открыть этап", to: `/stages/${stage.id}` };
}
</script>

<template>
  <section class="mb-6">
    <h1 class="text-3xl">{{ season?.title || "Сезон Кубка С95" }}</h1>
    <p class="text-ink-muted">Этапы, заявки команд и общий зачёт.</p>
    <p v-if="personalLine" class="mt-2 text-sm">
      <router-link :to="personalLine.to">{{ personalLine.text }}</router-link>
    </p>
  </section>

  <div v-if="seasons.length > 1" class="radio-tabs mb-4" role="tablist" aria-label="Сезон">
    <button
      v-for="item in seasons"
      :key="item.id"
      type="button"
      class="radio-tab-label"
      :class="{ 'radio-tab-label--active': year === item.year }"
      @click="year = item.year; loadYear()"
    >
      {{ item.year }}
    </button>
  </div>

  <p v-if="error" class="mb-4 text-danger">{{ error }}</p>
  <p v-if="seasons.length === 0 && !error" class="card text-ink-muted">Сезон ещё не опубликован.</p>

  <template v-else-if="season">
    <article v-if="featured" class="card mb-6 space-y-3">
      <p class="text-xs uppercase tracking-wide text-ink-muted">Сейчас</p>
      <h2 class="text-xl">
        <router-link :to="`/stages/${featured.id}`">
          Этап {{ featured.stage_number }} · {{ featured.event_name || featured.event_code }}
        </router-link>
      </h2>
      <p class="text-sm text-ink-muted">
        {{ formatStageDate(featured.stage_date) }} · {{ registrationCountdown(featured.registration_closes_at, now) }}
        · {{ stageStatusLabel(featured, now) }}
      </p>
      <p v-if="featuredDetail" class="text-sm">
        Заявлено команд: {{ (featuredDetail.teams ?? []).length }}
        <span v-if="(featuredDetail.teams ?? []).some((t) => t.rank != null)" class="text-ink-muted">
          · есть протокол
        </span>
      </p>
      <div v-if="(featuredDetail?.teams ?? []).some((t) => t.rank != null)" class="text-sm">
        <p class="mb-1 text-ink-muted">Топ этапа</p>
        <ol class="list-decimal space-y-1 pl-5">
          <li v-for="team in (featuredDetail?.teams ?? []).filter((t) => t.rank != null).slice(0, 5)" :key="team.registration_id">
            <router-link :to="`/teams/${team.slug}`">{{ team.name }}</router-link>
            <span class="text-ink-muted"> · {{ team.total_points }} оч.</span>
          </li>
        </ol>
      </div>
      <router-link
        v-if="featuredCTA(featured)"
        :to="featuredCTA(featured)!.to"
        class="btn btn-accent inline-flex w-fit no-underline"
      >
        {{ featuredCTA(featured)!.label }}
      </router-link>
    </article>

    <div class="radio-tabs mb-4" role="tablist">
      <button type="button" class="radio-tab-label" :class="{ 'radio-tab-label--active': tab === 'stages' }" @click="tab = 'stages'">
        Этапы
      </button>
      <button type="button" class="radio-tab-label" :class="{ 'radio-tab-label--active': tab === 'standings' }" @click="tab = 'standings'">
        Общий зачёт
      </button>
    </div>

    <div v-if="tab === 'stages'" class="space-y-2">
      <article
        v-for="stage in stages"
        :key="stage.id"
        class="flex flex-wrap items-center justify-between gap-2 border-b border-line py-3"
      >
        <div>
          <router-link :to="`/stages/${stage.id}`" class="font-medium no-underline hover:underline">
            Этап {{ stage.stage_number }} · {{ stage.event_name || stage.event_code }}
          </router-link>
          <p class="text-sm text-ink-muted">{{ formatStageDate(stage.stage_date) }}</p>
        </div>
        <span class="text-sm text-ink-muted">{{ stageStatusLabel(stage, now) }}</span>
      </article>
      <p v-if="stages.length === 0" class="text-ink-muted">Сетка этапов пуста.</p>
    </div>

    <div v-else>
      <p class="mb-3 text-sm text-ink-muted">
        В зачёт попадают команды минимум с {{ current?.min_stages ?? season.min_stages }} этапами.
        Показан топ-{{ standingsTop.length || 10 }}.
      </p>
      <div class="data-table-shell">
        <table class="data-table">
          <thead>
            <tr>
              <th>Место</th>
              <th>Команда</th>
              <th class="cell-num">База</th>
              <th class="cell-num">Доп.</th>
              <th class="cell-num">Итого</th>
              <th class="cell-num">Этапы</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in standingsTop" :key="row.team_id">
              <td>{{ row.place }}</td>
              <td><router-link :to="`/teams/${row.slug}`">{{ row.name }}</router-link></td>
              <td class="cell-num">{{ row.base_points }}</td>
              <td class="cell-num">{{ row.bonus_points }}</td>
              <td class="cell-num">{{ row.points }}</td>
              <td class="cell-num">{{ row.stages }}</td>
            </tr>
            <tr v-if="standingsTop.length === 0">
              <td colspan="6" class="text-ink-muted">Пока никто не набрал нужное число этапов.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </template>
</template>
