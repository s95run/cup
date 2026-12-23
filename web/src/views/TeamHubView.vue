<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch, nextTick } from "vue";
import { useRoute } from "vue-router";
import { requestedId, isOpen } from "../domain/home";
import { api, ApiError } from "../api";
import LoginPanel from "../components/LoginPanel.vue";
import { formatAthleteLabel, formatStageDate, registrationCountdown } from "../domain/format";
import { isQualified, rosterSummary, type SlotAthlete } from "../domain/roster";
import { useSession } from "../stores/session";
import type { AthleteHit, Location, MyTeam, Season, StageSummary, Team } from "../types";

interface Slot {
  athlete: SlotAthlete | null;
  query: string;
  hits: AthleteHit[];
}

const route = useRoute();
let initialized = false;
let firstVisit = true;
let rosterVersion = 0;
const busy = ref(false);
const form = ref<HTMLElement>();
const session = useSession();
const locations = ref<Location[]>([]);
const myTeams = ref<MyTeam[]>([]);
const stages = ref<StageSummary[]>([]);
const teamID = ref(0);
const stageID = ref(0);
const teamName = ref("");
const homeEvent = ref("");
const clubName = ref("");
const slots = ref<Slot[]>(emptySlots());
const error = ref("");
const notice = ref("");
const registrationID = ref<number | null>(null);
const now = ref(Date.now());
let searchTimer = 0;

const summary = computed(() => rosterSummary(slots.value.map((slot) => slot.athlete)));
const openStages = computed(() => stages.value.filter((stage) => isOpen(stage, now.value)));
const captainedTeams = computed(() => myTeams.value.filter((team) => team.relation === "captain"));
const memberTeams = computed(() => myTeams.value.filter((team) => team.relation === "member"));

function emptySlots(): Slot[] {
  return Array.from({ length: 5 }, () => ({ athlete: null, query: "", hits: [] }));
}

function draftKey() {
  return `cup_roster_draft_${teamID.value}_${stageID.value}`;
}

function saveDraft() {
  if (!teamID.value || !stageID.value) return;
  const athletes = slots.value.map((slot) => slot.athlete).filter((athlete): athlete is SlotAthlete => athlete != null);
  if (athletes.length === 0) {
    localStorage.removeItem(draftKey());
    return;
  }
  localStorage.setItem(draftKey(), JSON.stringify(athletes));
}

function loadDraft(): boolean {
  const raw = localStorage.getItem(draftKey());
  if (!raw) return false;
  try {
    const athletes = JSON.parse(raw) as SlotAthlete[];
    slots.value = emptySlots();
    athletes.slice(0, 5).forEach((athlete, index) => {
      slots.value[index].athlete = athlete;
      slots.value[index].query = formatAthleteLabel(athlete);
    });
    return athletes.length > 0;
  } catch {
    localStorage.removeItem(draftKey());
    return false;
  }
}

function toSlot(hit: AthleteHit): SlotAthlete {
  return { ...hit };
}

onMounted(async () => {
  const timer = window.setInterval(() => {
    now.value = Date.now();
  }, 30_000);
  onUnmounted(() => { clearInterval(timer); clearTimeout(searchTimer); });
  if (!session.loaded) await session.load();
  locations.value = await api<Location[]>("/api/v1/locations");
  if (locations.value.length && !homeEvent.value) homeEvent.value = locations.value[0].code_name;
  initialized = true;
  if (session.user) await loadCabinet();
});

watch(() => session.user?.user_id, async (id) => {
  if (id && initialized) await loadCabinet();
  if (!id) {
    rosterVersion++;
    teamID.value = 0;
    stageID.value = 0;
    firstVisit = true;
    slots.value = emptySlots();
  }
});

function selectContext() {
  const {team, stage} = route.query;
  teamID.value = requestedId(captainedTeams.value, team);
  stageID.value = requestedId(openStages.value, stage);
  if (stage && !stageID.value) error.value = "Регистрация на выбранный этап недоступна.";
  if (team && !teamID.value) error.value = "Выберите команду, в которой вы капитан.";
}

async function loadCabinet() {
  error.value = "";
  myTeams.value = await api<MyTeam[]>("/api/v1/me/teams");
  const seasons = await api<Season[]>("/api/v1/seasons");
  const lists = await Promise.all(seasons.map((season) => api<{ stages: StageSummary[] }>(`/api/v1/seasons/${season.year}`)));
  stages.value = lists.flatMap((list) => list.stages ?? []);
  if (firstVisit) selectContext();
  firstVisit = false;
  await loadExistingRoster();
  if (route.query.stage && teamID.value && stageID.value) {
    await nextTick();
    form.value?.scrollIntoView();
  }
}

async function loadExistingRoster() {
  const token = ++rosterVersion;
  registrationID.value = null;
  busy.value = false;
  slots.value = emptySlots();
  if (!stageID.value || !teamID.value) return;
  busy.value = true;
  try {
    const saved = await api<{ registration_id: number; athletes: AthleteHit[] }>(
      `/api/v1/stages/${stageID.value}/registration?team_id=${teamID.value}`,
    );
    if (token !== rosterVersion) return;
    registrationID.value = saved.registration_id;
    if (loadDraft()) return;
    saved.athletes.slice(0, 5).forEach((hit, index) => {
      slots.value[index].athlete = toSlot(hit);
      slots.value[index].query = formatAthleteLabel(hit);
    });
  } catch (err) {
    if (token !== rosterVersion) return;
    if (err instanceof ApiError && err.status === 404) loadDraft();
    else {
      error.value = "Не удалось получить состав. Выберите этап повторно.";
      stageID.value = 0;
    }
  } finally {
    if (token === rosterVersion) busy.value = false;
  }
}

async function createTeam() {
  error.value = "";
  notice.value = "";
  try {
    const team = await api<Team>("/api/v1/teams", {
      method: "POST",
      body: JSON.stringify({ name: teamName.value, home_event_code: homeEvent.value, club_name: clubName.value }),
    });
    teamName.value = "";
    clubName.value = "";
    notice.value = "Команда создана";
    teamID.value = team.id;
    await loadCabinet();
  } catch (err) {
    error.value = err instanceof Error ? err.message : "не удалось создать команду";
  }
}

function scheduleSearch(index: number) {
  window.clearTimeout(searchTimer);
  searchTimer = window.setTimeout(() => search(index), 250);
}

async function search(index: number) {
  const slot = slots.value[index];
  if (slot.query.trim().length < 2) {
    slot.hits = [];
    return;
  }
  const payload = await api<{ athletes: AthleteHit[] }>(`/api/v1/athletes/search?q=${encodeURIComponent(slot.query.trim())}`);
  slot.hits = payload.athletes ?? [];
}

function pick(index: number, hit: AthleteHit) {
  slots.value[index].athlete = toSlot(hit);
  slots.value[index].query = formatAthleteLabel(hit);
  slots.value[index].hits = [];
  saveDraft();
}

function clearSlot(index: number) {
  slots.value[index] = { athlete: null, query: "", hits: [] };
  saveDraft();
}

async function saveRoster() {
  error.value = "";
  notice.value = "";
  const athletes = slots.value.map((slot) => slot.athlete).filter((athlete): athlete is SlotAthlete => athlete != null);
  try {
    const saved = await api<{ registration_id: number }>(`/api/v1/stages/${stageID.value}/registration`, {
      method: "PUT",
      body: JSON.stringify({
        team_id: teamID.value,
        athletes,
      }),
    });
    registrationID.value = saved.registration_id;
    notice.value = "Заявка сохранена";
    localStorage.removeItem(draftKey());
    await loadCabinet();
  } catch (err) {
    error.value = err instanceof Error ? err.message : "заявка не сохранена";
  }
}

async function withdraw() {
  error.value = "";
  await api(`/api/v1/stages/${stageID.value}/registration?team_id=${teamID.value}`, { method: "DELETE" });
  registrationID.value = null;
  slots.value = emptySlots();
  localStorage.removeItem(draftKey());
  notice.value = "Заявка снята";
  await loadCabinet();
}
</script>

<template>
  <h1 class="mb-4 text-3xl">Команда</h1>
  <LoginPanel v-if="!session.user" />
  <div v-else class="space-y-6">
    <p v-if="error" class="text-danger">{{ error }}</p>
    <p v-if="notice" class="text-success">{{ notice }}</p>

    <section v-if="memberTeams.length" class="space-y-3">
      <h2 class="text-lg">Вы в составе</h2>
      <article v-for="team in memberTeams" :key="`m-${team.id}`" class="card space-y-3">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div>
            <p class="font-display text-lg">
              <router-link :to="`/teams/${team.slug}`">{{ team.name }}</router-link>
            </p>
            <p class="text-sm text-ink-muted">
              Участник · капитан {{ team.captain_name || "—" }}
              <span v-if="team.club_name"> · {{ team.club_name }}</span>
            </p>
          </div>
          <span class="badge-ok">участник</span>
        </div>
        <p v-if="team.next_stage" class="text-sm">
          <router-link :to="`/stages/${team.next_stage.id}`">
            Этап {{ team.next_stage.stage_number }} · {{ team.next_stage.event_name || team.next_stage.event_code }}
          </router-link>
          <span class="text-ink-muted">
            · {{ formatStageDate(team.next_stage.stage_date) }}
            · {{ registrationCountdown(team.next_stage.registration_closes_at, now) }}
          </span>
        </p>
        <ul v-if="team.roster_preview.length" class="text-sm">
          <li v-for="member in team.roster_preview" :key="member.athlete_id" :class="{ 'font-medium': member.is_me }">
            {{ member.name }}<span v-if="member.is_me" class="text-ink-muted"> · вы</span>
          </li>
        </ul>
        <p v-else class="text-sm text-ink-muted">Состав на ближайший этап ещё не сохранён.</p>
      </article>
    </section>

    <section class="card space-y-3">
      <h2 class="text-lg">Новая команда</h2>
      <form class="grid gap-3 sm:grid-cols-3" @submit.prevent="createTeam">
        <input v-model="teamName" class="field" placeholder="Название" required />
        <select v-model="homeEvent" class="field" required>
          <option v-for="location in locations" :key="location.code_name" :value="location.code_name">
            {{ location.name }}
          </option>
        </select>
        <input v-model="clubName" class="field" placeholder="Клуб" />
        <button class="btn btn-accent sm:col-span-3 sm:w-fit" type="submit">Создать</button>
      </form>
    </section>

    <section v-if="captainedTeams.length === 0 && memberTeams.length === 0" class="text-ink-muted">
      Вас ещё не заявили в состав. Создайте свою команду или дождитесь заявки капитана.
    </section>
    <section v-else-if="captainedTeams.length === 0" class="text-ink-muted">
      У вас нет своей команды — можно создать выше. Заявку на этап подаёт капитан.
    </section>
    <section v-else ref="form" class="space-y-4">
      <h2 class="text-lg">Заявка на этап</h2>
      <div class="grid gap-3 sm:grid-cols-2">
        <label class="text-sm">
          Команда
          <select v-model.number="teamID" class="field mt-1" @change="loadExistingRoster">
            <option :value="0" disabled>Выберите команду</option>
            <option v-for="team in captainedTeams" :key="team.id" :value="team.id">{{ team.name }}</option>
          </select>
        </label>
        <label class="text-sm">
          Этап
          <select v-model.number="stageID" class="field mt-1" @change="loadExistingRoster">
            <option :value="0" disabled>Выберите этап</option>
            <option v-for="stage in openStages" :key="stage.id" :value="stage.id">
              {{ stage.event_name || stage.event_code }} · {{ formatStageDate(stage.stage_date) }}
            </option>
          </select>
        </label>
      </div>
      <p v-if="openStages.length === 0" class="text-ink-muted">Нет этапов с открытой регистрацией.</p>

      <fieldset :disabled="busy || !teamID || !openStages.some(s => s.id === stageID)" class="space-y-4 min-w-0">
      <div class="flex flex-wrap gap-2 text-sm">
        <span :class="summary.sizeOk ? 'badge-ok' : 'badge-bad'">{{ summary.filled }}/5 чел.</span>
        <span :class="summary.femalesOk ? 'badge-ok' : 'badge-bad'">девушек {{ summary.females }} / минимум 2</span>
        <span :class="summary.qualifiedOk ? 'badge-ok' : 'badge-bad'">
          {{ summary.duplicate ? "атлет повторяется" : "квалификация" }}
        </span>
      </div>

      <ol class="space-y-3">
        <li v-for="(slot, index) in slots" :key="index" class="card">
          <div class="mb-2 flex items-center justify-between">
            <span class="text-ink-muted">Слот {{ index + 1 }}</span>
            <button v-if="slot.athlete || slot.query" type="button" class="text-sm text-link" @click="clearSlot(index)">Очистить</button>
          </div>
          <input v-model="slot.query" class="field" placeholder="Имя участника" @input="scheduleSearch(index)" />
          <ul v-if="slot.hits.length" class="mt-2 divide-y divide-line rounded-md border border-line">
            <li v-for="hit in slot.hits" :key="hit.id">
              <button type="button" class="w-full px-3 py-2 text-left text-sm hover:bg-surface-elevated" @click="pick(index, hit)">
                {{ formatAthleteLabel(hit) }}
                <span class="text-ink-muted">
                  · {{ hit.gender === "female" ? "ж" : "м" }} · забеги {{ hit.runs_count }} · волонтёрства {{ hit.volunteering_count }}
                </span>
              </button>
            </li>
          </ul>
          <p v-if="slot.athlete" class="mt-2 text-sm">
            <span :class="isQualified(slot.athlete.runs_count, slot.athlete.volunteering_count) ? 'badge-ok' : 'badge-bad'">
              {{ isQualified(slot.athlete.runs_count, slot.athlete.volunteering_count) ? "допущен" : "нет квалификации" }}
            </span>
            <span class="ml-2 text-ink-muted">{{ slot.athlete.gender === "female" ? "девушка" : "мужчина" }}</span>
          </p>
        </li>
      </ol>
      <div class="flex gap-2">
        <button class="btn btn-accent" type="button" :disabled="!summary.ready || !stageID" @click="saveRoster">Сохранить заявку</button>
        <button v-if="registrationID" class="btn btn-ghost" type="button" @click="withdraw">Снять заявку</button>
      </div>
      </fieldset>
    </section>
  </div>
</template>
