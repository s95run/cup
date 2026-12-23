<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { api } from "../api";
import { seasonState, localDay, isOpen, rememberStage } from "../domain/home";
import { useSession } from "../stores/session";
import UpcomingStage from "../components/UpcomingStage.vue";
import SeasonStandings from "../components/SeasonStandings.vue";
import type { MyTeam, Season, StageSummary, StageDetail, Standing } from "../types";

const session = useSession();
const router = useRouter();
const seasons = ref<Season[]>([]);
const year = ref(0);
const stages = ref<StageSummary[]>([]);
const standings = ref<Standing[]>();
const details = ref<Record<number, StageDetail | null>>({});
const teams = ref<MyTeam[]>();
const now = ref(Date.now());
const loading = ref(true);
const error = ref(false);
const standingsError = ref(false);
const teamError = ref(false);
const season = computed(() => seasons.value.find(s => s.year === year.value));
const archive = computed(() => year.value < new Date(now.value).getFullYear());
const state = computed(() => seasonState(stages.value, now.value));
const previous = computed(() => state.value.previous);
const next = computed(() => state.value.next);
const ids = computed(() => teams.value?.map(t => t.id) ?? []);
const last = computed(() => details.value[previous.value?.id]);
const podium = computed(() => (last.value?.teams ?? []).filter(t =>
  ids.value.includes(t.team_id) || (!t.disqualified && t.rank != null && t.rank <= 3)));
const extra = computed(() => state.value.ordered.filter(s => s !== next.value && isOpen(s, now.value)));
let version = 0;
let timer = 0;

async function loadTeams() {
  const id = session.user?.user_id;
  teams.value = undefined;
  teamError.value = false;
  if (!id) return;
  try {
    const data = await api<MyTeam[]>("/api/v1/me/teams");
    if (session.user?.user_id === id) teams.value = data ?? [];
  } catch {
    if (session.user?.user_id === id) teamError.value = true;
  }
}
watch(() => session.user?.user_id, loadTeams, { immediate: true });

async function loadDetail(id: number, token: number) {
  const result = await api<StageDetail>("/api/v1/stages/" + id).catch(() => null);
  if (version === token) details.value[id] = result;
}

async function loadStandings(path: string, token: number) {
  const rows = await api<Standing[]>(path + "/standings").catch(() => null);
  if (version !== token) return;
  standingsError.value = rows === null;
  standings.value = rows ?? [];
}

async function loadYear(refresh = false) {
  const token = ++version;
  const path = "/api/v1/seasons/" + year.value;
  error.value = false;
  if (!refresh) {
    loading.value = true;
    standings.value = undefined;
    standingsError.value = false;
    details.value = {};
    stages.value = [];
  }
  void loadStandings(path, token);
  try {
    const data = await api<{ stages: StageSummary[] }>(path);
    if (token !== version) return;
    stages.value = data.stages ?? [];
    for (const stage of [previous.value, next.value]) {
      if (stage && !archive.value && !state.value.finished) void loadDetail(stage.id, token);
    }
  } catch {
    if (token === version) error.value = true;
  } finally {
    if (token === version) loading.value = false;
  }
}

async function init() {
  loading.value = true;
  error.value = false;
  try {
    seasons.value = await api<Season[]>("/api/v1/seasons") ?? [];
    if (!seasons.value.length) return;
    const current = new Date().getFullYear();
    year.value = seasons.value.find(s => s.year === current)?.year ?? seasons.value[0].year;
    await loadYear();
  } catch {
    error.value = true;
  } finally {
    loading.value = false;
  }
}

function tick() {
  if (document.hidden || archive.value) return;
  const before = next.value?.id;
  now.value = Date.now();
  if (before !== next.value?.id || state.value.pending.length ||
      (next.value && next.value.stage_date.slice(0,10) === localDay(next.value, now.value))) void loadYear(true);
}
function resume() {
  if (document.hidden || !year.value) return;
  now.value = Date.now();
  void loadYear(true);
}
onMounted(() => {
  timer = window.setInterval(tick, 60000);
  document.addEventListener("visibilitychange", resume);
  void init();
});
onUnmounted(() => {
  version++;
  clearInterval(timer);
  document.removeEventListener("visibilitychange", resume);
});

watch(() => session.loaded, ready => {
  if (!ready) return;
  const [id, expires] = (sessionStorage.getItem("cup-login-stage") ?? "").split(":").map(Number);
  sessionStorage.removeItem("cup-login-stage");
  if (session.user && Number.isSafeInteger(id) && id > 0 && expires > Date.now()) {
    void router.replace({path: "/team", query: {stage: id}});
  }
}, { immediate: true });

function shortDate(stage: StageSummary) {
  return new Intl.DateTimeFormat("ru", {day:"numeric", month:"short", timeZone:"UTC"}).format(new Date(stage.stage_date));
}
</script>

<template>
  <div class="season">
    <div v-if="season" class="flex flex-wrap items-center justify-between gap-2">
      <h1 class="text-xl sm:text-2xl">Сезон
        <select v-if="seasons.length > 1" v-model.number="year" aria-label="Год сезона" @change="loadYear()">
          <option v-for="s in seasons" :key="s.id" class="bg-surface">{{ s.year }}</option>
        </select>
        <span v-else>{{ year }}</span>
      </h1>
      <span v-if="stages.length" class="text-sm text-ink-muted">
        {{ state.finished ? 'Сезон завершён' : 'Прошло этапов ' + state.count + ' из ' + stages.length }}
      </span>
    </div>
    <p v-if="error" role="alert">Не удалось загрузить календарь.
      <button @click="year ? loadYear() : init()">Повторить</button>
    </p>
    <p v-if="loading" role="status">Загружаем сезон…</p>
    <p v-else-if="!error && !stages.length">{{ season ? 'Скоро опубликуем календарь' : 'Сезон ещё не опубликован' }}</p>
    <template v-if="!loading && stages.length">
      <div v-if="state.finished && standings?.length" class="my-7">
        <p class="text-accent font-semibold">Победитель Кубка С95 · {{ standings[0].points }} оч.</p>
        <h2 class="text-3xl mt-2"><router-link :to="'/teams/'+standings[0].slug">{{ standings[0].name }}</router-link></h2>
      </div>
      <SeasonStandings v-if="(archive || state.finished) && standings" :key="year"
        :rows="standings" :ids="ids" :min="season!.min_stages" :finished="state.finished" />
      <nav class="track" aria-label="Этапы сезона">
        <router-link v-for="s in state.ordered" :key="s.id" :to="'/stages/'+s.id"
          :class="{done:s.status==='completed', active:s.id===next?.id}">
          {{ shortDate(s) }} <span v-if="s.status==='completed'" aria-label="Завершён">✓</span>
          <div class="font-normal">{{ s.event_name || s.event_code }}</div>
        </router-link>
      </nav>
      <div v-if="!archive && !state.finished" class="events">
        <UpcomingStage v-if="next" :key="next.id" :stage="next" :detail="details[next.id]"
          :teams="teams" :now="now" :team-error="teamError" @retry="loadTeams(); loadYear(true)" />
        <article v-if="previous">
          <p class="eyebrow">{{ previous.status==='completed' ? 'Итоги' : 'Ждём протокол' }} · Этап {{ previous.stage_number }}</p>
          <h2 class="text-xl my-2">{{ previous.event_name || previous.event_code }}</h2>
          <p class="mb-3 text-ink-muted">{{ shortDate(previous) }} <span v-if="last">· Команд в заявках {{ last.teams.length }}</span></p>
          <button v-if="last===null" @click="loadYear(true)">Повторить загрузку результатов</button>
          <template v-if="previous.status==='completed'">
            <div v-for="t in podium" :key="t.team_id" class="flex gap-3 py-1" :class="{'bg-accent-subtle':ids.includes(t.team_id)}">
              <span>{{ t.rank ?? '—' }}</span>
              <router-link :to="'/teams/'+t.slug" class="grow">{{ t.name }}</router-link>
              <b class="shrink-0">{{ t.disqualified ? 'Вне зачёта' : t.total_points+' оч.' }}</b>
            </div>
          </template>
          <router-link class="inline-block mt-3 font-semibold" :to="'/stages/'+previous.id">
            {{ previous.status==='completed' ? 'Протокол этапа' : 'Открыть этап' }} →
          </router-link>
        </article>
      </div>
      <template v-if="!archive">
        <div v-for="s in extra" :key="s.id" class="py-2">
          <router-link v-if="session.user" :to="'/team?stage='+s.id">
            Открыта регистрация · {{ s.event_name || s.event_code }} · {{ shortDate(s) }} →
          </router-link>
          <a v-else href="/api/v1/auth/s95/login" @click="rememberStage(s.id)">
            Зарегистрировать команду · {{ s.event_name || s.event_code }} · {{ shortDate(s) }} →
          </a>
        </div>
      </template>
    </template>
    <button v-if="standingsError" @click="loadYear(true)">Не удалось загрузить зачёт. Повторить</button>
    <SeasonStandings v-else-if="season && standings && !state.finished && !archive && (stages.length || standings.length)" :key="year"
      :rows="standings" :ids="ids" :min="season.min_stages" :finished="state.finished" />
  </div>
</template>

<style>
.season { overflow-wrap:anywhere; }
.season button,.season select { cursor:pointer; }
.season button:not(.btn) { color:var(--color-link); min-height:44px; }
.season .track { display:grid;grid-auto-flow:column;grid-auto-columns:1fr;gap:5px;margin:24px 0 16px; }
.season .track a { border-top:4px solid var(--color-line);padding:10px 0;color:var(--color-ink-muted);font-weight:600; }
.season .track .done { border-color:var(--color-brand-fill);color:var(--color-ink); }
.season .track .active { border-color:var(--color-accent);color:var(--color-accent); }
.season .events { display:grid;border-block:1px solid var(--color-line);margin-bottom:20px;padding:26px 0;gap:24px; }
.season .events article+article { border-top:1px solid var(--color-line);padding-top:22px; }
.season .eyebrow { font-size:12px;letter-spacing:.08em;text-transform:uppercase;font-weight:600; }
@media(min-width:700px){
  .season .events:has(article+article) { grid-template-columns:55% 45%;gap:0; }
  .season .events article:first-child { padding-right:32px; }
  .season .events article+article { border:0;border-left:1px solid var(--color-line);padding:0 0 0 32px; }
}
@media(max-width:540px){ .season .track { font-size:12px; } }
</style>
