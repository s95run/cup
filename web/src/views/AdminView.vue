<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { ApiError, api } from "../api";
import LoginPanel from "../components/LoginPanel.vue";
import { formatAthleteLabel, formatStageDate } from "../domain/format";
import { useSession } from "../stores/session";
import type { AdminTeam, AthleteHit, Location, Season, StageDetail, StageSummary } from "../types";

const PRESET = "Единая форма команды";
const session = useSession();
const locations = ref<Location[]>([]);
const seasons = ref<Season[]>([]);
const stages = ref<StageSummary[]>([]);
const stage = ref<StageDetail | null>(null);
const seasonID = ref(0);
const stageID = ref(0);
const year = ref(new Date().getFullYear());
const title = ref("Кубок С95");
const stageNumber = ref(1);
const eventCode = ref("");
const stageDate = ref("");
const points = ref(1);
const reason = ref(PRESET);
const customReason = ref("");
const targetRegistration = ref(0);
const error = ref("");
const notice = ref("");

const teams = ref<AdminTeam[]>([]);
const teamFormOpen = ref(false);
const editingTeamID = ref(0);
const teamName = ref("");
const teamHome = ref("");
const teamClub = ref("");
const captainQuery = ref("");
const captainHits = ref<AthleteHit[]>([]);
const captainPick = ref<AthleteHit | null>(null);
let captainSearchTimer = 0;

const reasonText = computed(() => (reason.value === "custom" ? customReason.value.trim() : reason.value));
const teamFormTitle = computed(() => (editingTeamID.value ? "Править команду" : "Новая команда"));

onMounted(async () => {
  if (!session.loaded) await session.load();
  locations.value = await api<Location[]>("/api/v1/locations");
  if (locations.value[0]) {
    eventCode.value = locations.value[0].code_name;
    teamHome.value = locations.value[0].code_name;
  }
  if (session.user?.role === "admin") await loadAdmin();
});

watch(() => session.user?.role, async (role) => {
  if (role === "admin") await loadAdmin();
});

async function loadAdmin() {
  seasons.value = await api<Season[]>("/api/v1/seasons?all=1");
  if (!seasonID.value && seasons.value[0]) seasonID.value = seasons.value[0].id;
  await Promise.all([loadStages(), loadTeams()]);
}

async function loadTeams() {
  teams.value = await api<AdminTeam[]>("/api/v1/admin/teams");
}

async function loadStages() {
  const season = seasons.value.find((item) => item.id === seasonID.value);
  if (!season) {
    stages.value = [];
    return;
  }
  const payload = await api<{ stages: StageSummary[] }>(`/api/v1/seasons/${season.year}`);
  stages.value = payload.stages ?? [];
  if (!stages.value.some((item) => item.id === stageID.value)) stageID.value = stages.value[0]?.id ?? 0;
  await loadStage();
}

async function loadStage() {
  stage.value = stageID.value ? await api<StageDetail>(`/api/v1/stages/${stageID.value}`) : null;
  targetRegistration.value = stage.value?.teams?.[0]?.registration_id ?? 0;
}

async function createSeason() {
  error.value = "";
  const created = await api<Season>("/api/v1/admin/seasons", {
    method: "POST",
    body: JSON.stringify({
      year: year.value,
      slug: `cup-${year.value}-${Date.now()}`,
      title: title.value,
      scoring_mode: "dynamic_n",
      min_stages: 2,
      published: true,
    }),
  });
  seasons.value.unshift(created);
  seasonID.value = created.id;
  notice.value = "Сезон создан";
}

async function createStage() {
  error.value = "";
  await api("/api/v1/admin/stages", {
    method: "POST",
    body: JSON.stringify({
      season_id: seasonID.value,
      stage_number: stageNumber.value,
      event_code: eventCode.value,
      stage_date: stageDate.value,
    }),
  });
  notice.value = "Этап добавлен";
  await loadStages();
}

async function syncStage() {
  error.value = "";
  stage.value = await api<StageDetail>(`/api/v1/admin/stages/${stageID.value}/sync`, { method: "POST" });
  notice.value = "Протокол синхронизирован";
}

async function addBonus() {
  error.value = "";
  if (!targetRegistration.value || reasonText.value.length < 3) {
    error.value = "Выберите команду и обоснование от 3 символов";
    return;
  }
  await api(`/api/v1/admin/registrations/${targetRegistration.value}/bonuses`, {
    method: "POST",
    body: JSON.stringify({ points: points.value, reason: reasonText.value }),
  });
  notice.value = "Баллы начислены";
  await loadStage();
}

async function removeBonus(id: number) {
  await api(`/api/v1/admin/bonuses/${id}`, { method: "DELETE" });
  notice.value = "Баллы удалены";
  await loadStage();
}

function resetTeamForm() {
  editingTeamID.value = 0;
  teamName.value = "";
  teamHome.value = locations.value[0]?.code_name ?? "";
  teamClub.value = "";
  captainQuery.value = "";
  captainHits.value = [];
  captainPick.value = null;
}

function openCreateTeam() {
  resetTeamForm();
  teamFormOpen.value = true;
}

function openEditTeam(team: AdminTeam) {
  editingTeamID.value = team.id;
  teamName.value = team.name;
  teamHome.value = team.home_event_code;
  teamClub.value = team.club_name;
  captainQuery.value = team.captain_name || "";
  captainPick.value = {
    id: team.captain_athlete_id,
    code: 0,
    name: team.captain_name,
    gender: "",
    home_event_code: "",
    home_event_name: "",
    club_name: "",
    runs_count: 0,
    volunteering_count: 0,
    exp: 0,
    sig: "",
  };
  captainHits.value = [];
  teamFormOpen.value = true;
}

function scheduleCaptainSearch() {
  window.clearTimeout(captainSearchTimer);
  captainSearchTimer = window.setTimeout(searchCaptain, 250);
}

async function searchCaptain() {
  if (captainQuery.value.trim().length < 2) {
    captainHits.value = [];
    return;
  }
  const payload = await api<{ athletes: AthleteHit[] }>(
    `/api/v1/athletes/search?q=${encodeURIComponent(captainQuery.value.trim())}`,
  );
  captainHits.value = payload.athletes ?? [];
}

function pickCaptain(hit: AthleteHit) {
  captainPick.value = hit;
  captainQuery.value = formatAthleteLabel(hit);
  captainHits.value = [];
}

async function saveTeam() {
  error.value = "";
  notice.value = "";
  if (!teamName.value.trim() || !teamHome.value || !captainPick.value) {
    error.value = "Укажите название, дом и капитана";
    return;
  }
  const body = {
    name: teamName.value.trim(),
    home_event_code: teamHome.value,
    club_name: teamClub.value.trim(),
    captain_athlete_id: captainPick.value.id,
    captain_name: captainPick.value.name,
  };
  try {
    if (editingTeamID.value) {
      await api(`/api/v1/admin/teams/${editingTeamID.value}`, {
        method: "PATCH",
        body: JSON.stringify(body),
      });
      notice.value = "Команда обновлена";
    } else {
      await api("/api/v1/admin/teams", {
        method: "POST",
        body: JSON.stringify(body),
      });
      notice.value = "Команда создана";
    }
    teamFormOpen.value = false;
    resetTeamForm();
    await loadTeams();
  } catch (err) {
    error.value = err instanceof Error ? err.message : "не удалось сохранить команду";
  }
}

async function deleteTeam(team: AdminTeam) {
  error.value = "";
  notice.value = "";
  if (!window.confirm(`Удалить команду «${team.name}»?`)) return;
  try {
    await api(`/api/v1/admin/teams/${team.id}`, { method: "DELETE" });
    notice.value = "Команда удалена";
    await loadTeams();
  } catch (err) {
    if (err instanceof ApiError && err.status === 409) {
      error.value = err.message || "Нельзя удалить команду с заявками на этапы";
      return;
    }
    error.value = err instanceof Error ? err.message : "не удалось удалить команду";
  }
}

function locationName(code: string) {
  return locations.value.find((item) => item.code_name === code)?.name ?? code;
}
</script>

<template>
  <h1 class="mb-4 text-3xl">Админ-панель</h1>
  <LoginPanel v-if="!session.user" />
  <p v-else-if="session.user.role !== 'admin'" class="text-danger">Нужна роль администратора.</p>
  <div v-else class="space-y-6">
    <p v-if="error" class="text-danger">{{ error }}</p>
    <p v-if="notice" class="text-success">{{ notice }}</p>

    <section class="card space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-lg">Команды</h2>
        <button class="btn btn-accent" type="button" @click="openCreateTeam">Добавить команду</button>
      </div>

      <form v-if="teamFormOpen" class="space-y-2 rounded border border-line p-3" @submit.prevent="saveTeam">
        <h3 class="font-medium">{{ teamFormTitle }}</h3>
        <div class="grid gap-2 sm:grid-cols-2">
          <input v-model="teamName" class="field" placeholder="Название" required />
          <select v-model="teamHome" class="field" required>
            <option v-for="location in locations" :key="location.code_name" :value="location.code_name">
              {{ location.name }}
            </option>
          </select>
          <input v-model="teamClub" class="field" placeholder="Клуб" />
          <div class="relative">
            <input
              v-model="captainQuery"
              class="field w-full"
              placeholder="Капитан — поиск атлета"
              autocomplete="off"
              @input="scheduleCaptainSearch"
            />
            <ul
              v-if="captainHits.length"
              class="absolute z-10 mt-1 max-h-48 w-full overflow-auto rounded border border-line bg-surface text-sm shadow"
            >
              <li v-for="hit in captainHits" :key="hit.id">
                <button type="button" class="block w-full px-3 py-2 text-left hover:bg-surface-elevated" @click="pickCaptain(hit)">
                  {{ formatAthleteLabel(hit) }}
                </button>
              </li>
            </ul>
          </div>
        </div>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-brand" type="submit">Сохранить</button>
          <button class="btn" type="button" @click="teamFormOpen = false; resetTeamForm()">Отмена</button>
        </div>
      </form>

      <div class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead>
            <tr class="border-b border-line text-ink-muted">
              <th class="py-2 pr-3 font-medium">Название</th>
              <th class="py-2 pr-3 font-medium">Дом</th>
              <th class="py-2 pr-3 font-medium">Клуб</th>
              <th class="py-2 pr-3 font-medium">Капитан</th>
              <th class="py-2 font-medium"></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="team in teams" :key="team.id" class="border-b border-line/60">
              <td class="py-2 pr-3 font-medium">{{ team.name }}</td>
              <td class="py-2 pr-3">{{ locationName(team.home_event_code) }}</td>
              <td class="py-2 pr-3">{{ team.club_name || "—" }}</td>
              <td class="py-2 pr-3">{{ team.captain_name || "—" }}</td>
              <td class="py-2 whitespace-nowrap text-right">
                <button type="button" class="text-link mr-3" @click="openEditTeam(team)">Править</button>
                <button type="button" class="text-danger" @click="deleteTeam(team)">Удалить</button>
              </td>
            </tr>
            <tr v-if="!teams.length">
              <td colspan="5" class="py-3 text-ink-muted">Команд пока нет.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="card space-y-3">
      <h2 class="text-lg">Сезон</h2>
      <form class="flex flex-wrap gap-2" @submit.prevent="createSeason">
        <input v-model.number="year" class="field w-28" type="number" required />
        <input v-model="title" class="field min-w-48 flex-1" required />
        <button class="btn btn-accent" type="submit">Создать сезон</button>
      </form>
      <select v-if="seasons.length" v-model.number="seasonID" class="field" @change="loadStages">
        <option v-for="season in seasons" :key="season.id" :value="season.id">{{ season.title }} · {{ season.year }}</option>
      </select>
    </section>

    <section class="card space-y-3">
      <h2 class="text-lg">Сетка: локация — дата</h2>
      <form class="grid gap-2 sm:grid-cols-4" @submit.prevent="createStage">
        <input v-model.number="stageNumber" class="field" type="number" min="1" required />
        <select v-model="eventCode" class="field" required>
          <option v-for="location in locations" :key="location.code_name" :value="location.code_name">{{ location.name }}</option>
        </select>
        <input v-model="stageDate" class="field" type="date" required />
        <button class="btn btn-brand" type="submit" :disabled="!seasonID">Добавить этап</button>
      </form>
      <ul class="text-sm">
        <li v-for="item in stages" :key="item.id">
          <button type="button" class="text-link" @click="stageID = item.id; loadStage()">
            {{ item.stage_number }}. {{ item.event_name || item.event_code }} — {{ formatStageDate(item.stage_date) }}
          </button>
        </li>
      </ul>
    </section>

    <section v-if="stage" class="card space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-lg">Этап {{ stage.stage_number }}</h2>
        <button class="btn btn-brand" type="button" @click="syncStage">Синхронизировать протокол</button>
      </div>
      <form class="grid gap-2 sm:grid-cols-4" @submit.prevent="addBonus">
        <select v-model.number="targetRegistration" class="field sm:col-span-2">
          <option v-for="team in stage.teams ?? []" :key="team.registration_id" :value="team.registration_id">{{ team.name }}</option>
        </select>
        <input v-model.number="points" class="field" type="number" min="1" max="20" required />
        <select v-model="reason" class="field">
          <option :value="PRESET">{{ PRESET }}</option>
          <option value="custom">Своё обоснование</option>
        </select>
        <input v-if="reason === 'custom'" v-model="customReason" class="field sm:col-span-3" placeholder="За что начислены баллы" />
        <button class="btn btn-accent" type="submit">Начислить</button>
      </form>
      <ul class="space-y-2 text-sm">
        <li v-for="team in stage.teams ?? []" :key="team.registration_id">
          <span class="font-medium">{{ team.name }}</span>
          <span class="text-ink-muted"> · база {{ team.base_points }} · итого {{ team.total_points }}</span>
          <span v-for="bonus in team.bonuses ?? []" :key="bonus.id" class="ml-2">
            +{{ bonus.points }} {{ bonus.reason }}
            <button type="button" class="text-danger" @click="removeBonus(bonus.id)">удалить</button>
          </span>
        </li>
        <li v-if="!(stage.teams ?? []).length" class="text-ink-muted">На этап ещё никто не заявился.</li>
      </ul>
    </section>
  </div>
</template>
